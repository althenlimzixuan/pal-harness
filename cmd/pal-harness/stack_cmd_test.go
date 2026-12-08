package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeDocker answers the docker commands stack up runs and records each call.
type fakeDocker struct {
	config  string            // docker compose config --format json
	ps      string            // docker compose ps --format json
	others  string            // docker ps --format "{{.Names}}\t{{.Ports}}"
	images  map[string]string // docker image inspect: image -> its .Config.Volumes JSON ("null" when absent)
	imgErr  error             // docker image inspect fails (an image not pulled yet)
	upErr   error
	calls   [][]string
	calledD []string
}

func (f *fakeDocker) run(dir string, args ...string) (string, error) {
	f.calls = append(f.calls, args)
	f.calledD = append(f.calledD, dir)
	last := args[len(args)-1]
	switch {
	case args[0] == "ps":
		return f.others, nil
	case args[0] == "image" && len(args) == 5 && args[1] == "inspect" && args[2] == "--format" && args[3] == "{{json .Config.Volumes}}":
		if f.imgErr != nil {
			return "Error response from daemon: No such image: " + last, f.imgErr
		}
		if v, ok := f.images[last]; ok {
			return v + "\n", nil
		}
		return "null\n", nil
	case strings.Contains(strings.Join(args, " "), "config --format json"):
		return f.config, nil
	case strings.Contains(strings.Join(args, " "), "ps --format json"):
		return f.ps, nil
	case last == "-d":
		if f.upErr != nil {
			return "Error response from daemon: port is already allocated", f.upErr
		}
		return "", nil
	}
	return "", errors.New("unexpected docker call: " + strings.Join(args, " "))
}

// inspected says whether stack up ran `docker image inspect` for image.
func (f *fakeDocker) inspected(image string) bool {
	for _, c := range f.calls {
		if c[0] == "image" && c[len(c)-1] == image {
			return true
		}
	}
	return false
}

// upCall is the `up -d` call, or nil when stack up started nothing.
func (f *fakeDocker) upCall() []string {
	for _, c := range f.calls {
		if c[len(c)-1] == "-d" {
			return c
		}
	}
	return nil
}

const twoServices = `{"name":"lfpv-api","services":{
 "redis":{"image":"redis","ports":[{"mode":"ingress","target":6379,"published":"6379","protocol":"tcp"}]},
 "api":{"image":"api","ports":[{"mode":"ingress","target":8080,"published":"8080","protocol":"tcp"}]}}}`

// stackFixture installs the fake docker, a port probe holding the given
// ports and a temp folder for the override; it returns the stack's folder.
func stackFixture(t *testing.T, f *fakeDocker, held ...int) string {
	t.Helper()
	oldRunner, oldHeld, oldTemp := dockerRunner, portHeld, stackTempDir
	t.Cleanup(func() { dockerRunner, portHeld, stackTempDir = oldRunner, oldHeld, oldTemp })
	dockerRunner = func() (dockerRun, error) { return f.run, nil }
	portHeld = func(_ string, port int) bool {
		for _, h := range held {
			if h == port {
				return true
			}
		}
		return false
	}
	tmp := t.TempDir()
	stackTempDir = func() string { return tmp }
	t.Setenv("COMPOSE_FILE", "")
	dir := filepath.Join(t.TempDir(), "api")
	write(t, dir, "compose.yaml", "services: {}\n")
	return dir
}

func TestStackUpDropsHeldPort(t *testing.T) {
	f := &fakeDocker{config: twoServices, others: "my-redis\t0.0.0.0:6379->6379/tcp, [::]:6379->6379/tcp\nweb\t\n"}
	dir := stackFixture(t, f, 6379)
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if !strings.Contains(out, "stack: dropped host port 6379 of redis (held by my-redis)\n") {
		t.Fatalf("no drop line: %q", out)
	}
	if !strings.Contains(out, "stack: up (2 services)\n") {
		t.Fatalf("no up line: %q", out)
	}
	up := f.upCall()
	if up == nil {
		t.Fatal("docker compose up was not run")
	}
	joined := strings.Join(up, " ")
	override := filepath.Join(stackTempDir(), "pal-stack-lfpv-api.override.yaml")
	if !strings.Contains(joined, "-f compose.yaml -f "+override+" up -d") {
		t.Fatalf("up call %q", joined)
	}
	b, err := os.ReadFile(override)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "redis:\n    ports: !reset []\n") || strings.Contains(string(b), "api:") {
		t.Fatalf("override:\n%s", b)
	}
}

func TestStackUpKeepsTheOtherPortsOfAService(t *testing.T) {
	cfg := `{"name":"s","services":{"redis":{"ports":[
 {"mode":"ingress","target":6379,"published":"6379","protocol":"tcp"},
 {"mode":"ingress","host_ip":"127.0.0.1","target":6380,"published":"6398","protocol":"tcp"}]}}}`
	f := &fakeDocker{config: cfg}
	dir := stackFixture(t, f, 6379)
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if !strings.Contains(out, "(held by another process)") {
		t.Fatalf("holder not named: %q", out)
	}
	b, err := os.ReadFile(filepath.Join(stackTempDir(), "pal-stack-s.override.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want := "    ports: !override\n      - target: 6380\n        published: \"6398\"\n        host_ip: \"127.0.0.1\"\n        protocol: tcp\n        mode: ingress\n"
	if !strings.Contains(string(b), want) || strings.Contains(string(b), "target: 6379") {
		t.Fatalf("override:\n%s", b)
	}
}

func TestStackUpRefusesAPortThePhoneNeeds(t *testing.T) {
	f := &fakeDocker{config: twoServices, others: "my-api\t0.0.0.0:8080->8080/tcp\n"}
	dir := stackFixture(t, f, 8080)
	write(t, filepath.Dir(dir), "doc/devices.yaml", "ports: [8081, 8080]\ndevices:\n  - name: Pixel\n    serial: R5\n")
	code, out, errs := do(t, "stack", "up", dir)
	if code != 1 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if !strings.Contains(out, "stack: port 8080 of api is held by my-api, and the phone needs it: free it or set its port variable") {
		t.Fatalf("out %q", out)
	}
	if f.upCall() != nil {
		t.Fatal("started the stack after a refusal")
	}
}

func TestStackUpKeepFlagRefuses(t *testing.T) {
	f := &fakeDocker{config: twoServices}
	dir := stackFixture(t, f, 6379)
	code, out, _ := do(t, "stack", "up", "--keep", "6379", dir)
	if code != 1 || !strings.Contains(out, "port 6379 of redis is held by another process") {
		t.Fatalf("code %d out %q", code, out)
	}
	if f.upCall() != nil {
		t.Fatal("started the stack after a refusal")
	}
}

func TestStackUpOwnPortIsNotHeld(t *testing.T) {
	f := &fakeDocker{config: twoServices,
		ps: `{"Service":"redis","Publishers":[{"URL":"0.0.0.0","TargetPort":6379,"PublishedPort":6379,"Protocol":"tcp"}]}` + "\n"}
	dir := stackFixture(t, f, 6379)
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 || strings.Contains(out, "dropped") {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if strings.Contains(strings.Join(f.upCall(), " "), "override") {
		t.Fatalf("override passed: %v", f.upCall())
	}
}

func TestStackUpOwnPortsAsAnArray(t *testing.T) {
	f := &fakeDocker{config: twoServices,
		ps: `[{"Service":"redis","Publishers":[{"URL":"0.0.0.0","TargetPort":6379,"PublishedPort":6379,"Protocol":"tcp"}]}]`}
	dir := stackFixture(t, f, 6379)
	if code, out, errs := do(t, "stack", "up", dir); code != 0 || strings.Contains(out, "dropped") {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
}

func TestStackUpFindsTheOverrideFile(t *testing.T) {
	f := &fakeDocker{config: twoServices}
	dir := stackFixture(t, f)
	os.Remove(filepath.Join(dir, "compose.yaml"))
	write(t, dir, "docker-compose.yml", "services: {}\n")
	write(t, dir, "docker-compose.override.yml", "services: {}\n")
	if code, out, errs := do(t, "stack", "up", dir); code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if got := strings.Join(f.upCall(), " "); !strings.HasPrefix(got, "compose -f docker-compose.yml -f docker-compose.override.yml up -d") {
		t.Fatalf("up call %q", got)
	}
	for _, d := range f.calledD {
		if d != dir {
			t.Fatalf("docker ran in %q, want %q", d, dir)
		}
	}
}

func TestStackUpComposeFileEnv(t *testing.T) {
	f := &fakeDocker{config: twoServices}
	dir := stackFixture(t, f)
	t.Setenv("COMPOSE_FILE", "base.yaml"+string(os.PathListSeparator)+"dev.yaml")
	if code, out, errs := do(t, "stack", "up", dir); code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if got := strings.Join(f.upCall(), " "); !strings.HasPrefix(got, "compose -f base.yaml -f dev.yaml up -d") {
		t.Fatalf("up call %q", got)
	}
}

func TestStackUpFileFlag(t *testing.T) {
	f := &fakeDocker{config: twoServices}
	dir := stackFixture(t, f)
	if code, out, errs := do(t, "stack", "up", "--file", "stack/local.yaml", dir); code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if got := strings.Join(f.upCall(), " "); !strings.HasPrefix(got, "compose -f stack/local.yaml up -d") {
		t.Fatalf("up call %q", got)
	}
}

func TestStackUpNoComposeFile(t *testing.T) {
	f := &fakeDocker{config: twoServices}
	dir := stackFixture(t, f)
	os.Remove(filepath.Join(dir, "compose.yaml"))
	code, _, errs := do(t, "stack", "up", dir)
	if code != 2 || !strings.Contains(errs, "no compose file") {
		t.Fatalf("code %d err %q", code, errs)
	}
}

func TestStackUpNoDocker(t *testing.T) {
	dir := stackFixture(t, &fakeDocker{})
	dockerRunner = func() (dockerRun, error) { return nil, errors.New("docker is not on PATH") }
	code, _, errs := do(t, "stack", "up", dir)
	if code != 2 || !strings.Contains(errs, "docker is not on PATH") {
		t.Fatalf("code %d err %q", code, errs)
	}
}

func TestStackUpFails(t *testing.T) {
	f := &fakeDocker{config: twoServices, upErr: errors.New("exit status 1")}
	dir := stackFixture(t, f)
	code, _, errs := do(t, "stack", "up", dir)
	if code != 1 || !strings.Contains(errs, "port is already allocated") {
		t.Fatalf("code %d err %q", code, errs)
	}
}

func TestStackUsage(t *testing.T) {
	for _, args := range [][]string{{"stack"}, {"stack", "down"}, {"stack", "up", "--keep", "x"}, {"stack", "up", "a", "b"}} {
		if code, _, _ := do(t, args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
}

const postgresStack = `{"name":"lfpv-api","services":{
 "postgres":{"image":"postgres:17","volumes":%s},
 "redis":{"image":"redis"}}}`

const postgresVolumes = `{"/var/lib/postgresql/data":{}}`

func TestStackUpPrintsProject(t *testing.T) {
	f := &fakeDocker{config: twoServices}
	dir := stackFixture(t, f)
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	i, j := strings.Index(out, "stack: project lfpv-api\n"), strings.Index(out, "stack: up (2 services)\n")
	if i < 0 || j < 0 || i > j {
		t.Fatalf("project line missing or after up: %q", out)
	}
}

func TestStackUpWarnsAnonymousDBVolume(t *testing.T) {
	f := &fakeDocker{config: strings.Replace(postgresStack, "%s", "[]", 1),
		images: map[string]string{"postgres:17": postgresVolumes}}
	dir := stackFixture(t, f)
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	want := "stack: postgres keeps /var/lib/postgresql/data in an anonymous volume, so down then up loses its data: " +
		"give it a named volume (devops_cicd.md, One stack per folder)\n"
	if !strings.Contains(out, want) {
		t.Fatalf("no anonymous volume warning: %q", out)
	}
	if strings.Contains(out, "stack: redis keeps") {
		t.Fatalf("warned for an image with no VOLUME: %q", out)
	}
	if f.upCall() == nil {
		t.Fatal("docker compose up was not run")
	}
}

func TestStackUpNamedVolumeNoWarning(t *testing.T) {
	vols := `[{"type":"volume","source":"pgdata","target":"/var/lib/postgresql/data"}]`
	f := &fakeDocker{config: strings.Replace(postgresStack, "%s", vols, 1),
		images: map[string]string{"postgres:17": postgresVolumes}}
	dir := stackFixture(t, f)
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 || strings.Contains(out, "anonymous volume") {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if !f.inspected("postgres:17") {
		t.Fatalf("image postgres:17 was not inspected: %v", f.calls)
	}
}

func TestStackUpImageNotPulledSkips(t *testing.T) {
	f := &fakeDocker{config: strings.Replace(postgresStack, "%s", "[]", 1), imgErr: errors.New("exit status 1")}
	dir := stackFixture(t, f)
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 || strings.Contains(out, "anonymous volume") || errs != "" {
		t.Fatalf("code %d out %q err %q", code, out, errs)
	}
	if !f.inspected("postgres:17") {
		t.Fatalf("image postgres:17 was not inspected: %v", f.calls)
	}
	if !strings.Contains(out, "stack: up (2 services)\n") {
		t.Fatalf("no up line: %q", out)
	}
}

func TestStackUpVolumeKinds(t *testing.T) {
	cases := []struct {
		name, vols string
		warn       bool
	}{
		{"bind mount covers it", `[{"type":"bind","source":"./pg","target":"/var/lib/postgresql/data"}]`, false},
		{"target with a trailing slash", `[{"type":"volume","source":"pgdata","target":"/var/lib/postgresql/data/"}]`, false},
		{"anonymous volume with no source", `[{"type":"volume","target":"/var/lib/postgresql/data"}]`, true},
		{"named volume elsewhere", `[{"type":"volume","source":"pgdata","target":"/backup"}]`, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeDocker{config: strings.Replace(postgresStack, "%s", c.vols, 1),
				images: map[string]string{"postgres:17": postgresVolumes}}
			dir := stackFixture(t, f)
			code, out, errs := do(t, "stack", "up", dir)
			if code != 0 {
				t.Fatalf("code %d out %q err %s", code, out, errs)
			}
			if got := strings.Contains(out, "stack: postgres keeps /var/lib/postgresql/data in an anonymous volume"); got != c.warn {
				t.Fatalf("warned %v, want %v: %q", got, c.warn, out)
			}
		})
	}
}

// buildStack is a compose config whose services s0, s1, ... build from the
// given contexts.
func buildStack(t *testing.T, contexts ...string) string {
	t.Helper()
	services := map[string]any{}
	for i, c := range contexts {
		services[fmt.Sprintf("s%d", i)] = map[string]any{"build": map[string]string{"context": c}}
	}
	b, err := json.Marshal(map[string]any{"name": "web", "services": services})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// envLine is the line stack up prints for a folder with .env.example and no .env.
func envLine(folder string) string {
	return "stack: " + filepath.Clean(folder) + " has .env.example but no .env: copy it to .env and fill it in\n"
}

func TestStackUpEnvExampleWithoutEnv(t *testing.T) {
	f := &fakeDocker{config: twoServices}
	dir := stackFixture(t, f)
	write(t, dir, ".env.example", "API_KEY=\n")
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	i, j := strings.Index(out, envLine(dir)), strings.Index(out, "stack: up (2 services)\n")
	if i < 0 || j < 0 || i > j {
		t.Fatalf("no env line before the up line: %q", out)
	}
	if f.upCall() == nil {
		t.Fatal("docker compose up was not run")
	}
}

func TestStackUpEnvExampleBuildContext(t *testing.T) {
	base := t.TempDir()
	a, b := filepath.Join(base, "a"), filepath.Join(base, "b")
	write(t, a, ".env.example", "X=\n")
	write(t, b, ".env.example", "Y=\n")
	f := &fakeDocker{config: buildStack(t, b, a)}
	dir := stackFixture(t, f)
	write(t, dir, ".env.example", "Z=\n")
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	i, j, k := strings.Index(out, envLine(dir)), strings.Index(out, envLine(a)), strings.Index(out, envLine(b))
	if i < 0 || j < 0 || k < 0 || i > j || j > k {
		t.Fatalf("want the stack folder, then a, then b: %q", out)
	}
	if f.upCall() == nil {
		t.Fatal("docker compose up was not run")
	}
}

func TestStackUpEnvPresentSaysNothing(t *testing.T) {
	ctx := filepath.Join(t.TempDir(), "web")
	write(t, ctx, ".env.example", "X=\n")
	write(t, ctx, ".env", "X=1\n")
	f := &fakeDocker{config: buildStack(t, ctx)}
	dir := stackFixture(t, f)
	write(t, dir, ".env.example", "Z=\n")
	write(t, dir, ".env", "Z=1\n")
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 || strings.Contains(out, ".env.example") {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
}

func TestStackUpEnvExampleRemoteContextSkipped(t *testing.T) {
	f := &fakeDocker{config: buildStack(t, "https://github.com/acme/web.git#main", "git@github.com:acme/web.git")}
	dir := stackFixture(t, f)
	write(t, dir, ".env.example", "Z=\n")
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 || errs != "" {
		t.Fatalf("code %d out %q err %q", code, out, errs)
	}
	if n := strings.Count(out, ".env.example"); n != 1 || !strings.Contains(out, envLine(dir)) {
		t.Fatalf("want only the stack folder's line: %q", out)
	}
	if f.upCall() == nil {
		t.Fatal("docker compose up was not run")
	}
}

func TestStackUpEnvExampleOnce(t *testing.T) {
	f := &fakeDocker{}
	dir := stackFixture(t, f)
	f.config = buildStack(t, dir, dir+string(filepath.Separator))
	write(t, dir, ".env.example", "Z=\n")
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if n := strings.Count(out, envLine(dir)); n != 1 {
		t.Fatalf("env line %d times, want 1: %q", n, out)
	}
}

func TestStackUpEnvExampleRelativeContext(t *testing.T) {
	f := &fakeDocker{config: buildStack(t, "web", "./web/", "missing")}
	dir := stackFixture(t, f)
	write(t, dir, "web/.env.example", "X=\n")
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if n := strings.Count(out, envLine(filepath.Join(dir, "web"))); n != 1 {
		t.Fatalf("env line for web %d times, want 1: %q", n, out)
	}
	if strings.Count(out, ".env.example") != 1 {
		t.Fatalf("extra env lines: %q", out)
	}
}

func TestStackUpEnvExampleContextCase(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("folder names ignore case only on Windows")
	}
	f := &fakeDocker{}
	dir := stackFixture(t, f)
	f.config = buildStack(t, strings.ToUpper(dir), strings.ToLower(dir))
	write(t, dir, ".env.example", "Z=\n")
	code, out, errs := do(t, "stack", "up", dir)
	if code != 0 {
		t.Fatalf("code %d out %q err %s", code, out, errs)
	}
	if n := strings.Count(out, ".env.example"); n != 1 {
		t.Fatalf("env line %d times, want 1: %q", n, out)
	}
}
