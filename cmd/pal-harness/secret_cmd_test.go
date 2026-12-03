package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// secretFile writes value to a file in a temp folder, as the owner saves it from Notepad.
func secretFile(t *testing.T, value string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(p, []byte(value), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// noLeak fails when any piece of the secret shows in the command's output.
func noLeak(t *testing.T, out, errOut string, pieces ...string) {
	t.Helper()
	for _, p := range pieces {
		if strings.Contains(out, p) || strings.Contains(errOut, p) {
			t.Errorf("output shows %q: stdout %q stderr %q", p, out, errOut)
		}
	}
}

func TestSecretCheckPasses(t *testing.T) {
	for _, c := range []struct {
		name  string
		value string
		flags []string
		want  string
	}{
		{"token", "ghp_S3cretToken42", nil, "secret: ok (17 chars)"},
		{"url with scheme and port", "rediss://default:S3cretPw@10.0.0.5:6380/0",
			[]string{"--url", "--scheme", "rediss,redis", "--port"}, "secret: ok (41 chars, rediss://10.0.0.5:6380)"},
		{"repeated scheme flag", "redis://h.example:6379", []string{"--url", "--scheme", "rediss", "--scheme", "redis", "--port"},
			"secret: ok (22 chars, redis://h.example:6379)"},
		{"ipv6 host", "rediss://default:S3cretPw@[fd00::5]:6380", []string{"--url", "--port"},
			"secret: ok (40 chars, rediss://[fd00::5]:6380)"},
		{"url without port", "https://api.example.com/S3cretPath?k=S3cretQuery", []string{"--url"},
			"secret: ok (48 chars, https://api.example.com)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			args := append([]string{"secret", "check", "--file", secretFile(t, c.value)}, c.flags...)
			code, out, errOut := do(t, args...)
			if code != 0 || strings.TrimSpace(out) != c.want || errOut != "" {
				t.Fatalf("got %d %q %q, want 0 %q", code, out, errOut, c.want)
			}
			noLeak(t, out, errOut, "S3cret")
		})
	}
}

func TestSecretCheckRefuses(t *testing.T) {
	url := []string{"--url", "--scheme", "rediss", "--port"}
	for _, c := range []struct {
		name  string
		value string
		flags []string
		want  string
	}{
		{"empty", "", nil, "secret: the file is empty"},
		{"byte-order mark", string(rune(0xFEFF)) + "S3cretToken", nil, "secret: a byte-order mark at the start: save the file as UTF-8, not UTF-8 with BOM"},
		{"space", "S3cret Token", nil, "secret: a space at character 7"},
		{"trailing line break", "S3cretToken\n", nil, "secret: a line break at character 12 (the end)"},
		{"windows line break", "S3cretToken\r\n", nil, "secret: a line break at character 12 (the end)"},
		{"line break inside", "S3cret\nToken", nil, "secret: a line break at character 7"},
		{"tab", "S3cret\tToken", nil, "secret: a tab at character 7"},
		{"control character", "S3cret\x07Token", nil, "secret: a control character at character 7"},
		{"non-ASCII", "S3cret" + string(rune(0xE9)) + "Token", nil, "secret: a non-ASCII character at character 7"},
		{"not UTF-8", "S3cret\xffToken", nil, "secret: not UTF-8 at character 7"},
		{"no scheme", "S3cretHost:6380", url, "secret: not a URL with a scheme and a host (scheme://host)"},
		{"no host", "rediss://:6380", url, "secret: not a URL with a scheme and a host (scheme://host)"},
		{"scheme not allowed", "redis://S3cretHost:6379", url, `secret: scheme "redis" is not one of rediss`},
		{"no port", "rediss://S3cretHost", url, "secret: no port (scheme://host:port)"},
		{"port out of range", "rediss://S3cretHost:70000", url, "secret: port out of range (1 to 65535)"},
		{"stray text after the url", "rediss://S3cretHost:6380rediss://S3cretOther:6380", url,
			"secret: not a valid URL (look for stray text)"},
		// Go 1.26 patch releases differ on rejecting these hosts; the command decides itself.
		{"stray text after the port", "rediss://S3cretHost:6380rediss:", url,
			"secret: not a valid URL (look for stray text)"},
		{"stray character in the host", "rediss://S3cret,Host:6380", url,
			"secret: not a valid URL (look for stray text)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			args := append([]string{"secret", "check", "--file", secretFile(t, c.value)}, c.flags...)
			code, out, errOut := do(t, args...)
			if code != 1 || strings.TrimSpace(out) != c.want || errOut != "" {
				t.Fatalf("got %d %q %q, want 1 %q", code, out, errOut, c.want)
			}
			noLeak(t, out, errOut, "S3cret")
		})
	}
}

func TestSecretCheckUsage(t *testing.T) {
	good := secretFile(t, "S3cretToken")
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"no subcommand", []string{"secret"}, "expected: secret check"},
		{"no file", []string{"secret", "check"}, "--file is required"},
		{"scheme without url", []string{"secret", "check", "--file", good, "--scheme", "redis"}, "--scheme and --port need --url"},
		{"port without url", []string{"secret", "check", "--file", good, "--port"}, "--scheme and --port need --url"},
		{"extra argument", []string{"secret", "check", "--file", good, "S3cretToken"}, "takes no arguments"},
		{"missing file", []string{"secret", "check", "--file", filepath.Join(t.TempDir(), "none.txt")}, "cannot read"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out, errOut := do(t, c.args...)
			if code != 2 || !strings.Contains(errOut, c.want) {
				t.Fatalf("got %d %q %q, want 2 and %q", code, out, errOut, c.want)
			}
		})
	}
}
