package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/althenlimzixuan/pal-harness/adb"
)

// dockerRun runs `docker <args>` in dir and returns its combined output.
type dockerRun func(dir string, args ...string) (string, error)

// dockerRunner gives the docker runner; portHeld says whether something holds
// a host port; stackTempDir is where the override file goes. Tests replace them.
var (
	dockerRunner = execDocker
	portHeld     = probePort
	stackTempDir = os.TempDir
)

// execDocker runs the docker on PATH.
func execDocker() (dockerRun, error) {
	bin, err := lookPath("docker")
	if err != nil {
		return nil, errors.New("docker is not on PATH: install Docker or add it to PATH")
	}
	return func(dir string, args ...string) (string, error) {
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}, nil
}

// probePort reports a host port as held when it cannot be bound or already
// answers on 127.0.0.1.
func probePort(hostIP string, port int) bool {
	p := strconv.Itoa(port)
	if hostIP == "" || hostIP == "0.0.0.0" || hostIP == "127.0.0.1" {
		bind := hostIP
		if bind == "" {
			bind = "0.0.0.0"
		}
		l, err := net.Listen("tcp", net.JoinHostPort(bind, p))
		if err != nil {
			return true
		}
		l.Close()
	}
	c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", p), 300*time.Millisecond)
	if err == nil {
		c.Close()
		return true
	}
	return false
}

// composePort is one published port in `docker compose config --format json`.
type composePort struct {
	Mode      string `json:"mode,omitempty"`
	HostIP    string `json:"host_ip,omitempty"`
	Target    int    `json:"target"`
	Published string `json:"published,omitempty"`
	Protocol  string `json:"protocol,omitempty"`
}

// composeVolume is one service volume in `docker compose config --format json`.
type composeVolume struct {
	Type   string `json:"type"`
	Source string `json:"source,omitempty"`
	Target string `json:"target"`
}

// composeBuild is a service's build section in `docker compose config --format json`.
type composeBuild struct {
	Context string `json:"context,omitempty"`
}

// composeService is one service in `docker compose config --format json`.
type composeService struct {
	Image   string          `json:"image,omitempty"`
	Build   *composeBuild   `json:"build,omitempty"`
	Ports   []composePort   `json:"ports"`
	Volumes []composeVolume `json:"volumes,omitempty"`
}

type composeConfig struct {
	Name     string                    `json:"name"`
	Services map[string]composeService `json:"services"`
}

// stackDrop is a held host port dropped from a service.
type stackDrop struct {
	service string
	port    int
	holder  string
}

// runStack parses `stack up [--file <compose>]... [--keep <port>]... [--devices <path>] [dir]`.
func runStack(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "up" {
		return usageErr(stderr, "expected: stack up [--file <compose>]... [--keep <port>]... [--devices <path>] [dir]")
	}
	fs := flag.NewFlagSet("stack up", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var files, keeps stringList
	fs.Var(&files, "file", "")
	fs.Var(&keeps, "keep", "")
	devices := fs.String("devices", "", "")
	if err := fs.Parse(args[1:]); err != nil {
		return usageErr(stderr, "stack up: "+err.Error())
	}
	if fs.NArg() > 1 {
		return usageErr(stderr, "stack up takes at most one directory")
	}
	needed := map[int]string{}
	for _, k := range keeps {
		p, err := strconv.Atoi(k)
		if err != nil || p < 1 || p > 65535 {
			return usageErr(stderr, "stack up: --keep needs a port from 1 to 65535: "+k)
		}
		needed[p] = "--keep"
	}
	dir := dirArg(fs.Args())
	if len(files) == 0 {
		files = composeFiles(dir)
		if len(files) == 0 {
			return fail(stderr, "stack up: no compose file in %s (compose.yaml or docker-compose.yml); pass --file", dir)
		}
	}
	if err := phonePorts(dir, *devices, needed); err != nil {
		return fail(stderr, "stack up: %v", err)
	}
	docker, err := dockerRunner()
	if err != nil {
		return fail(stderr, "stack up: %v", err)
	}
	var fileArgs []string
	for _, f := range files {
		fileArgs = append(fileArgs, "-f", f)
	}
	compose := func(args ...string) (string, error) {
		return docker(dir, append(append([]string{"compose"}, fileArgs...), args...)...)
	}

	out, err := compose("config", "--format", "json")
	if err != nil {
		return fail(stderr, "stack up: docker compose config failed: %v: %s", err, strings.TrimSpace(out))
	}
	var cfg composeConfig
	if err := json.Unmarshal([]byte(out), &cfg); err != nil {
		return fail(stderr, "stack up: cannot read docker compose config: %v", err)
	}
	fmt.Fprintf(stdout, "stack: project %s\n", cfg.Name)
	services := make([]string, 0, len(cfg.Services))
	for name := range cfg.Services {
		services = append(services, name)
	}
	slices.Sort(services)
	warnAnonymousVolumes(stdout, docker, dir, services, cfg.Services)
	warnEnvExample(stdout, dir, services, cfg.Services)

	out, err = compose("ps", "--format", "json")
	if err != nil {
		return fail(stderr, "stack up: docker compose ps failed: %v: %s", err, strings.TrimSpace(out))
	}
	own, err := ownPorts(out)
	if err != nil {
		return fail(stderr, "stack up: cannot read docker compose ps: %v", err)
	}

	var drops, refusals []stackDrop
	kept := map[string][]composePort{}
	var holders map[int]string
	for _, svc := range services {
		for _, p := range cfg.Services[svc].Ports {
			port, err := strconv.Atoi(p.Published)
			held := err == nil && p.Protocol != "udp" && !own[port] && portHeld(p.HostIP, port)
			if !held {
				kept[svc] = append(kept[svc], p)
				continue
			}
			if holders == nil {
				holders = portHolders(docker, dir)
			}
			d := stackDrop{service: svc, port: port, holder: holders[port]}
			if d.holder == "" {
				d.holder = "another process"
			}
			if _, ok := needed[port]; ok {
				refusals = append(refusals, d)
			} else {
				drops = append(drops, d)
			}
		}
	}
	if len(refusals) > 0 {
		for _, r := range refusals {
			fmt.Fprintf(stdout, "stack: port %d of %s is held by %s, and the phone needs it: free it or set its port variable (%s)\n",
				r.port, r.service, r.holder, needed[r.port])
		}
		return 1
	}

	upArgs := []string{"up", "-d"}
	if len(drops) > 0 {
		path := filepath.Join(stackTempDir(), "pal-stack-"+safeName(cfg.Name, dir)+".override.yaml")
		if err := os.WriteFile(path, overrideYAML(drops, kept), 0o644); err != nil {
			return fail(stderr, "stack up: cannot write %s: %v", path, err)
		}
		for _, d := range drops {
			fmt.Fprintf(stdout, "stack: dropped host port %d of %s (held by %s)\n", d.port, d.service, d.holder)
		}
		fmt.Fprintf(stdout, "stack: override %s\n", path)
		upArgs = []string{"-f", path, "up", "-d"}
	}
	if out, err := compose(upArgs...); err != nil {
		fmt.Fprintf(stderr, "stack up: docker compose up failed: %v\n%s\n", err, strings.TrimSpace(out))
		return 1
	}
	fmt.Fprintf(stdout, "stack: up (%d services)\n", len(services))
	return 0
}

// warnAnonymousVolumes prints a warning for each VOLUME path of a service's
// image that no named volume or bind of the service targets: Compose gives it
// a fresh anonymous volume, so down then up loses its data. An image not
// pulled yet, or any inspect error, is skipped.
func warnAnonymousVolumes(stdout io.Writer, docker dockerRun, dir string, services []string, all map[string]composeService) {
	for _, name := range services {
		svc := all[name]
		if svc.Image == "" {
			continue
		}
		for _, p := range imageVolumes(docker, dir, svc.Image) {
			if !mounted(svc.Volumes, p) {
				fmt.Fprintf(stdout, "stack: %s keeps %s in an anonymous volume, so down then up loses its data: "+
					"give it a named volume (devops_cicd.md, One stack per folder)\n", name, p)
			}
		}
	}
}

// warnEnvExample prints a line for the stack folder and each service's build
// context folder that has a .env.example file and no .env: the stack folder
// first, then the contexts sorted, each folder once.
func warnEnvExample(stdout io.Writer, dir string, services []string, all map[string]composeService) {
	stack, err := filepath.Abs(dir)
	if err != nil {
		return
	}
	stack = filepath.Clean(stack)
	var contexts []string
	for _, name := range services {
		c := contextDir(stack, all[name].Build)
		if c == "" || sameFolder(c, stack) || slices.ContainsFunc(contexts, func(o string) bool { return sameFolder(o, c) }) {
			continue
		}
		contexts = append(contexts, c)
	}
	slices.Sort(contexts)
	for _, d := range append([]string{stack}, contexts...) {
		if missingEnv(d) {
			fmt.Fprintf(stdout, "stack: %s has .env.example but no .env: copy it to .env and fill it in\n", d)
		}
	}
}

// sameFolder compares two cleaned folder paths, ignoring case on Windows.
func sameFolder(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// contextDir is a build context's folder, cleaned and joined to the stack
// folder when relative; empty for no build, a remote context or a context
// that is not an existing folder.
func contextDir(stack string, b *composeBuild) string {
	if b == nil || b.Context == "" || strings.Contains(b.Context, "://") || strings.HasPrefix(b.Context, "git@") {
		return ""
	}
	c := b.Context
	if !filepath.IsAbs(c) {
		c = filepath.Join(stack, c)
	}
	c = filepath.Clean(c)
	if info, err := os.Stat(c); err != nil || !info.IsDir() {
		return ""
	}
	return c
}

// missingEnv says whether folder d has a .env.example file and no .env.
func missingEnv(d string) bool {
	info, err := os.Stat(filepath.Join(d, ".env.example"))
	if err != nil || info.IsDir() {
		return false
	}
	return !exists(filepath.Join(d, ".env"))
}

// imageVolumes are the image's VOLUME paths, sorted; none when the image
// cannot be inspected.
func imageVolumes(docker dockerRun, dir, image string) []string {
	out, err := docker(dir, "image", "inspect", "--format", "{{json .Config.Volumes}}", image)
	if err != nil {
		return nil
	}
	var vols map[string]json.RawMessage
	if json.Unmarshal([]byte(strings.TrimSpace(out)), &vols) != nil {
		return nil
	}
	paths := make([]string, 0, len(vols))
	for p := range vols {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	return paths
}

// mounted says whether a named volume or a bind of the service targets p.
func mounted(vols []composeVolume, p string) bool {
	for _, v := range vols {
		named := v.Type == "volume" && v.Source != ""
		if (named || v.Type == "bind") && path.Clean(v.Target) == path.Clean(p) {
			return true
		}
	}
	return false
}

// composeFiles are the files Compose would use in dir: COMPOSE_FILE, else the
// first default name there, plus its override file.
func composeFiles(dir string) []string {
	if env := os.Getenv("COMPOSE_FILE"); env != "" {
		return filepath.SplitList(env)
	}
	for _, base := range []string{"compose", "docker-compose"} {
		for _, ext := range []string{".yaml", ".yml"} {
			if !exists(filepath.Join(dir, base+ext)) {
				continue
			}
			files := []string{base + ext}
			for _, oext := range []string{".yaml", ".yml"} {
				if o := base + ".override" + oext; exists(filepath.Join(dir, o)) {
					files = append(files, o)
					break
				}
			}
			return files
		}
	}
	return nil
}

// phonePorts adds the ports of doc/devices.yaml (given, or found in dir or a
// parent) to needed. No file found is fine.
func phonePorts(dir, given string, needed map[int]string) error {
	path := given
	if path == "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		for d := abs; ; d = filepath.Dir(d) {
			if p := filepath.Join(d, "doc", "devices.yaml"); exists(p) {
				path = p
				break
			}
			if filepath.Dir(d) == d {
				return nil
			}
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot read %s: %v", path, err)
	}
	cfg, err := adb.ParseDevices(b)
	if err != nil {
		return err
	}
	for _, p := range cfg.Ports {
		if _, ok := needed[p]; !ok {
			needed[p] = "doc/devices.yaml ports"
		}
	}
	return nil
}

// ownPorts reads `docker compose ps --format json` (one object per line, or
// an array in older Compose) into the host ports this stack already publishes.
func ownPorts(out string) (map[int]bool, error) {
	type publisher struct {
		PublishedPort int
	}
	type container struct {
		Publishers []publisher
	}
	var all []container
	out = strings.TrimSpace(out)
	if strings.HasPrefix(out, "[") {
		if err := json.Unmarshal([]byte(out), &all); err != nil {
			return nil, err
		}
	} else {
		dec := json.NewDecoder(strings.NewReader(out))
		for dec.More() {
			var c container
			if err := dec.Decode(&c); err != nil {
				return nil, err
			}
			all = append(all, c)
		}
	}
	own := map[int]bool{}
	for _, c := range all {
		for _, p := range c.Publishers {
			if p.PublishedPort > 0 {
				own[p.PublishedPort] = true
			}
		}
	}
	return own, nil
}

var hostPortRe = regexp.MustCompile(`:(\d+)->`)

// portHolders maps each host port another container publishes to its name.
func portHolders(docker dockerRun, dir string) map[int]string {
	holders := map[int]string{}
	out, err := docker(dir, "ps", "--format", "{{.Names}}\t{{.Ports}}")
	if err != nil {
		return holders
	}
	for line := range strings.SplitSeq(out, "\n") {
		name, ports, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if !ok {
			continue
		}
		for _, m := range hostPortRe.FindAllStringSubmatch(ports, -1) {
			if p, err := strconv.Atoi(m[1]); err == nil {
				if _, seen := holders[p]; !seen {
					holders[p] = name
				}
			}
		}
	}
	return holders
}

var unsafeName = regexp.MustCompile(`[^a-zA-Z0-9_.-]+`)

// safeName is the stack's name for the override file: the project name, else
// the folder's.
func safeName(name, dir string) string {
	if name == "" {
		if abs, err := filepath.Abs(dir); err == nil {
			name = filepath.Base(abs)
		}
	}
	return unsafeName.ReplaceAllString(name, "-")
}

// overrideYAML drops each held host port: a service left with no published
// port gets `ports: !reset []`, one with others keeps them with `!override`.
// Only port lists are written, never a resolved value.
func overrideYAML(drops []stackDrop, kept map[string][]composePort) []byte {
	var b bytes.Buffer
	b.WriteString("# Written by pal-harness stack up: host ports held outside this stack, dropped for this run.\nservices:\n")
	done := map[string]bool{}
	for _, d := range drops {
		if done[d.service] {
			continue
		}
		done[d.service] = true
		fmt.Fprintf(&b, "  %s:\n", d.service)
		ports := kept[d.service]
		if len(ports) == 0 {
			b.WriteString("    ports: !reset []\n")
			continue
		}
		b.WriteString("    ports: !override\n")
		for _, p := range ports {
			fmt.Fprintf(&b, "      - target: %d\n", p.Target)
			if p.Published != "" {
				fmt.Fprintf(&b, "        published: %q\n", p.Published)
			}
			if p.HostIP != "" {
				fmt.Fprintf(&b, "        host_ip: %q\n", p.HostIP)
			}
			if p.Protocol != "" {
				fmt.Fprintf(&b, "        protocol: %s\n", p.Protocol)
			}
			if p.Mode != "" {
				fmt.Fprintf(&b, "        mode: %s\n", p.Mode)
			}
		}
	}
	return b.Bytes()
}
