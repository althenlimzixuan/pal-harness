package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// runSecret checks a secret value saved in a file before the owner stores it (devops_cicd.md,
// **Owner handovers**): 0 it may be stored, 1 refused, 2 usage or an unreadable file. Nothing it
// prints holds the value, its user, password, path or query.
func runSecret(args []string, stdout, stderr io.Writer) int {
	const want = "expected: secret check --file <path> [--url] [--scheme <s>[,<s>]]... [--port]"
	if len(args) == 0 || args[0] != "check" {
		return usageErr(stderr, want)
	}
	fs := flag.NewFlagSet("secret check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	file := fs.String("file", "", "")
	isURL := fs.Bool("url", false, "")
	needPort := fs.Bool("port", false, "")
	var schemes stringList
	fs.Var(&schemes, "scheme", "")
	if err := fs.Parse(args[1:]); err != nil {
		return usageErr(stderr, "secret check: "+err.Error())
	}
	switch {
	case fs.NArg() > 0:
		return usageErr(stderr, "secret check takes no arguments: the value is read from --file")
	case *file == "":
		return usageErr(stderr, "secret check: --file is required")
	case !*isURL && (len(schemes) > 0 || *needPort):
		return usageErr(stderr, "secret check: --scheme and --port need --url")
	}
	b, err := os.ReadFile(*file)
	if err != nil {
		return fail(stderr, "secret check: cannot read %s", *file)
	}
	var allowed []string
	for _, s := range schemes {
		for _, one := range strings.Split(s, ",") {
			if one = strings.ToLower(strings.TrimSpace(one)); one != "" {
				allowed = append(allowed, one)
			}
		}
	}
	verdict, ok := checkSecret(b, *isURL, allowed, *needPort)
	fmt.Fprintln(stdout, "secret: "+verdict)
	if !ok {
		return 1
	}
	return 0
}

// checkSecret returns "ok (...)" for a value that may be stored, else the fault, with
// 1-based character positions and never a piece of the value.
func checkSecret(b []byte, isURL bool, schemes []string, needPort bool) (string, bool) {
	if len(b) == 0 {
		return "the file is empty", false
	}
	if bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}) {
		return "a byte-order mark at the start: save the file as UTF-8, not UTF-8 with BOM", false
	}
	n := 0
	for i := 0; i < len(b); {
		r, size := utf8.DecodeRune(b[i:])
		n++
		at := strconv.Itoa(n)
		switch {
		case r == utf8.RuneError && size <= 1:
			return "not UTF-8 at character " + at, false
		case r == '\r' || r == '\n':
			if len(bytes.Trim(b[i:], "\r\n")) == 0 {
				return "a line break at character " + at + " (the end)", false
			}
			return "a line break at character " + at, false
		case r == ' ':
			return "a space at character " + at, false
		case r == '\t':
			return "a tab at character " + at, false
		case r < 0x20 || r == 0x7F:
			return "a control character at character " + at, false
		case r > 0x7F:
			return "a non-ASCII character at character " + at, false
		}
		i += size
	}
	if !isURL {
		return fmt.Sprintf("ok (%d chars)", n), true
	}
	u, err := url.Parse(string(b))
	if err != nil {
		// url's error repeats the value, so it is never printed.
		return "not a valid URL (look for stray text)", false
	}
	if u.Scheme == "" || u.Hostname() == "" {
		return "not a URL with a scheme and a host (scheme://host)", false
	}
	// Go versions differ on how much of a host they reject, so the host's characters are
	// checked here: stray text after a port leaves a colon or a slash in the host.
	if !validHost(u.Hostname(), strings.HasPrefix(u.Host, "[")) {
		return "not a valid URL (look for stray text)", false
	}
	if len(schemes) > 0 && !slices.Contains(schemes, u.Scheme) {
		return fmt.Sprintf("scheme %q is not one of %s", u.Scheme, strings.Join(schemes, ", ")), false
	}
	host := u.Hostname()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	shown := u.Scheme + "://" + host
	if p := u.Port(); p != "" {
		if v, err := strconv.Atoi(p); err != nil || v < 1 || v > 65535 {
			return "port out of range (1 to 65535)", false
		}
		shown += ":" + p
	} else if needPort {
		return "no port (scheme://host:port)", false
	}
	return fmt.Sprintf("ok (%d chars, %s)", n, shown), true
}

// validHost reports whether host is a DNS name or an IPv4 address (letters, digits, dots,
// hyphens, underscores), or, written in brackets, an IPv6 address.
func validHost(host string, bracketed bool) bool {
	for _, r := range host {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
		case bracketed && (r == ':' || r == '%'):
		default:
			return false
		}
	}
	return true
}
