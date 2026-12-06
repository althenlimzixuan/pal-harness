// Package adb brings a mobile project's test phones back after a gap: it
// reconnects each device listed in doc/devices.yaml (at its saved wireless
// address, else at the address mDNS finds now) and sets the reverse ports; a
// wireless device no mDNS service advertises is reported as off. It never disconnects a device or restarts the adb server.
package adb

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"strings"

	"gopkg.in/yaml.v3"
)

// Device is one phone or emulator in doc/devices.yaml.
type Device struct {
	Name     string `yaml:"name"`
	Role     string `yaml:"role"`     // primary or second-user
	Serial   string `yaml:"serial"`   // adb's USB serial; also inside the wireless mDNS name
	Wireless string `yaml:"wireless"` // last known ip:port for `adb connect`
}

// Config is doc/devices.yaml.
type Config struct {
	Ports   []int    `yaml:"ports"`
	Devices []Device `yaml:"devices"`
}

// ParseDevices reads and validates doc/devices.yaml.
func ParseDevices(b []byte) (*Config, error) {
	var c Config
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("doc/devices.yaml: %v", err)
	}
	if len(c.Devices) == 0 {
		return nil, errors.New("doc/devices.yaml lists no devices")
	}
	for _, p := range c.Ports {
		if p < 1 || p > 65535 {
			return nil, fmt.Errorf("doc/devices.yaml: port %d is not 1 to 65535", p)
		}
	}
	seen := map[string]bool{}
	for i := range c.Devices {
		d := &c.Devices[i]
		switch {
		case d.Name == "":
			return nil, fmt.Errorf("doc/devices.yaml: device %d has no name", i+1)
		case seen[d.Name]:
			return nil, fmt.Errorf("doc/devices.yaml: two devices are named %q", d.Name)
		case d.Serial == "" && d.Wireless == "":
			return nil, fmt.Errorf("doc/devices.yaml: %s needs a serial or a wireless address", d.Name)
		}
		seen[d.Name] = true
		if d.Role == "" {
			d.Role = "primary"
		}
		if d.Role != "primary" && d.Role != "second-user" {
			return nil, fmt.Errorf("doc/devices.yaml: %s has role %q; want primary or second-user", d.Name, d.Role)
		}
		if d.Wireless != "" {
			if _, _, err := net.SplitHostPort(d.Wireless); err != nil {
				return nil, fmt.Errorf("doc/devices.yaml: %s wireless %q is not ip:port", d.Name, d.Wireless)
			}
		}
	}
	return &c, nil
}

// Runner runs adb with args and returns its combined output.
type Runner func(args ...string) (string, error)

// Result is one device's outcome.
type Result struct {
	Device     Device
	ID         string // the adb id used for -s
	Ready      bool
	NewAddress string // set when the wireless address differs from the saved one
	Problem    string
	Off        bool // a wireless device no mDNS service advertises: Wireless debugging is off
}

// notAdvertising is the problem of a wireless device that refuses and no mDNS service advertises.
const notAdvertising = "not advertising wireless debugging (it is off, or the phone is asleep or off this Wi-Fi)"

// Up connects every device and sets its reverse ports.
func Up(c *Config, run Runner) []Result {
	res := make([]Result, 0, len(c.Devices))
	for _, d := range c.Devices {
		r := up(d, c.Ports, run)
		if r.Ready && d.Wireless != "" {
			r.NewAddress = newAddress(d, r.ID, run)
		}
		res = append(res, r)
	}
	return res
}

// newAddress is the wireless address of d, ready as id, when it differs from
// the saved one: id itself, or for an mDNS name the ip:port mDNS advertises.
func newAddress(d Device, id string, run Runner) string {
	addr := id
	if isMDNSName(id) {
		addr, _ = lookup(d, run)
	}
	if !isAddr(addr) || addr == d.Wireless {
		return ""
	}
	return addr
}

func isMDNSName(id string) bool {
	return strings.HasSuffix(id, "._adb-tls-connect._tcp")
}

func up(d Device, ports []int, run Runner) Result {
	r := Result{Device: d}
	id, err := listed(d, run)
	if err != nil {
		r.Problem = "adb devices failed: " + err.Error()
		return r
	}
	if id == "" && d.Wireless == "" {
		r.Problem = "not connected: plug it in by USB (serial " + d.Serial + ")"
		return r
	}
	if id == "" {
		id, r.Problem, r.Off = reconnect(d, run)
		if id == "" {
			return r
		}
	}
	r.ID = id
	for _, p := range ports {
		port := fmt.Sprintf("tcp:%d", p)
		if out, err := run("-s", id, "reverse", port, port); err != nil {
			r.Problem = fmt.Sprintf("reverse %s failed: %v %s", port, err, strings.TrimSpace(out))
			return r
		}
	}
	r.Ready = true
	return r
}

// reconnect connects a wireless device at its saved address, else at the one
// mDNS advertises; when neither connects it gives the problem, and off when no
// mDNS service advertises the device at all.
func reconnect(d Device, run Runner) (id, problem string, off bool) {
	if connect(d.Wireless, run) {
		return d.Wireless, "", false
	}
	addr, ok := lookup(d, run)
	switch {
	case !ok:
		return "", "not connected at " + d.Wireless + " or any address mDNS found", false
	case addr == "":
		return "", notAdvertising, true
	case addr != d.Wireless && connect(addr, run):
		return addr, "", false
	case addr != d.Wireless:
		return "", "not connected at " + d.Wireless + " or " + addr + ", which mDNS advertises", false
	}
	return "", "not connected at " + d.Wireless + ", which mDNS advertises", false
}

// listed returns the adb id under which d is already attached and ready, or "".
func listed(d Device, run Runner) (string, error) {
	out, err := run("devices")
	if err != nil {
		return "", err
	}
	ip := host(d.Wireless)
	for line := range strings.SplitSeq(out, "\n") {
		f := strings.Fields(line)
		if len(f) != 2 || f[1] != "device" {
			continue
		}
		id := f[0]
		switch {
		case d.Serial != "" && (id == d.Serial || strings.HasPrefix(id, "adb-"+d.Serial+"-")):
			return id, nil
		case d.Wireless != "" && (id == d.Wireless || (isAddr(id) && host(id) == ip)):
			return id, nil
		}
	}
	return "", nil
}

// connect runs `adb connect` and reads success from its text (adb exits 0 on failure too).
func connect(addr string, run Runner) bool {
	out, err := run("connect", addr)
	out = strings.ToLower(strings.TrimSpace(out))
	return err == nil && strings.Contains(out, "connected to") &&
		!strings.Contains(out, "failed") && !strings.Contains(out, "cannot")
}

// lookup finds d's current wireless connect address in `adb mdns services`,
// matched by its serial, else by the saved address's IP; "" when no service
// advertises d. ok is false when adb could not list the services.
func lookup(d Device, run Runner) (addr string, ok bool) {
	out, err := run("mdns", "services")
	if err != nil {
		return "", false
	}
	byIP := ""
	for line := range strings.SplitSeq(out, "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || f[1] != "_adb-tls-connect._tcp" || !isAddr(f[2]) {
			continue
		}
		if d.Serial != "" && strings.HasPrefix(f[0], "adb-"+d.Serial+"-") {
			return f[2], true
		}
		if byIP == "" && host(f[2]) == host(d.Wireless) {
			byIP = f[2]
		}
	}
	return byIP, true
}

func isAddr(s string) bool {
	_, _, err := net.SplitHostPort(s)
	return err == nil
}

func host(addr string) string {
	h, _, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	return h
}

// PairingMessage is what the session asks the owner when a phone needs pairing again.
func PairingMessage(name string) string {
	return "on " + name + ", open Settings → Developer options → Wireless debugging → Pair device with pairing code, and send me the code and the port"
}

// WirelessOnMessage is what the session asks the owner when a phone's Wireless
// debugging is off: one tap, no pairing code.
func WirelessOnMessage(name string) string {
	return "on " + name + ", turn on Settings → Developer options → Wireless debugging (same Wi-Fi as this PC); no code needed"
}

// AllowLines are the Claude Code permission entries that let a session reset and
// reach each phone in c without asking: pm clear and force-stop for each package,
// reverse for each port, per device with a serial; then adb connect and adb devices.
// Devices with no serial are returned by name in skipped.
func AllowLines(c *Config, packages []string) (lines, skipped []string) {
	for _, d := range c.Devices {
		if d.Serial == "" {
			skipped = append(skipped, d.Name)
			continue
		}
		for _, p := range packages {
			lines = append(lines,
				fmt.Sprintf("Bash(adb -s %s shell pm clear %s)", d.Serial, p),
				fmt.Sprintf("Bash(adb -s %s shell am force-stop %s)", d.Serial, p))
		}
		for _, port := range c.Ports {
			lines = append(lines, fmt.Sprintf("Bash(adb -s %s reverse tcp:%d tcp:%d)", d.Serial, port, port))
		}
	}
	return append(lines, "Bash(adb connect:*)", "Bash(adb devices)"), skipped
}

// Build is the installed build of a package, from `adb shell dumpsys package`.
type Build struct {
	Debuggable  bool
	VersionName string
	VersionCode string
	Installed   string // lastUpdateTime
}

func (b Build) String() string {
	kind := "release"
	if b.Debuggable {
		kind = "debuggable"
	}
	return fmt.Sprintf("%s %s (%s), installed %s", kind, b.VersionName, b.VersionCode, b.Installed)
}

// ParseBuild reads the first package block of `dumpsys package <id>`; false when
// the package is not installed.
func ParseBuild(out string) (Build, bool) {
	var b Build
	found := false
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "versionCode=") && !found:
			found = true
			b.VersionCode, _, _ = strings.Cut(strings.TrimPrefix(line, "versionCode="), " ")
		case strings.HasPrefix(line, "versionName=") && b.VersionName == "":
			b.VersionName = strings.TrimPrefix(line, "versionName=")
		case strings.HasPrefix(line, "lastUpdateTime=") && b.Installed == "":
			b.Installed = strings.TrimPrefix(line, "lastUpdateTime=")
		case strings.HasPrefix(line, "pkgFlags=") || strings.HasPrefix(line, "flags="):
			if strings.Contains(line, " DEBUGGABLE ") {
				b.Debuggable = true
			}
		}
	}
	return b, found
}
