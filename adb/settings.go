package adb

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// field is one key of a JSON object, kept in file order.
type field struct {
	key string
	val json.RawMessage
}

// parseObject reads a JSON object's keys in order.
func parseObject(b []byte) ([]field, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New("not a JSON object")
	}
	var fs []field
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		fs = append(fs, field{key: t.(string), val: raw})
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return fs, nil
}

func writeObject(fs []field) ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, f := range fs {
		if i > 0 {
			b.WriteByte(',')
		}
		k, err := json.Marshal(f.key)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(f.val)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func set(fs []field, key string, val json.RawMessage) []field {
	for i := range fs {
		if fs[i].key == key {
			fs[i].val = val
			return fs
		}
	}
	return append(fs, field{key, val})
}

func get(fs []field, key string) json.RawMessage {
	for _, f := range fs {
		if f.key == key {
			return f.val
		}
	}
	return nil
}

// MergeAllow adds each of lines missing from permissions.allow in a Claude Code
// settings file, keeping every other key and the key order, and returns the
// file indented with two spaces and the number of lines added. Empty src
// starts a new file.
func MergeAllow(src []byte, lines []string) ([]byte, int, error) {
	if len(bytes.TrimSpace(src)) == 0 {
		src = []byte("{}")
	}
	top, err := parseObject(src)
	if err != nil {
		return nil, 0, fmt.Errorf("settings: %v", err)
	}
	perms := []field{}
	if raw := get(top, "permissions"); raw != nil {
		if perms, err = parseObject(raw); err != nil {
			return nil, 0, fmt.Errorf("settings: permissions: %v", err)
		}
	}
	allow := []string{}
	if raw := get(perms, "allow"); raw != nil {
		if err := json.Unmarshal(raw, &allow); err != nil {
			return nil, 0, fmt.Errorf("settings: permissions.allow must be a list of strings: %v", err)
		}
	}
	added := 0
	for _, l := range lines {
		if !slices.Contains(allow, l) {
			allow = append(allow, l)
			added++
		}
	}
	// No HTML escaping, so an entry such as "Bash(cd x && npm test)" stays as written.
	var enc bytes.Buffer
	e := json.NewEncoder(&enc)
	e.SetEscapeHTML(false)
	err = e.Encode(allow)
	a := bytes.TrimSpace(enc.Bytes())
	if err != nil {
		return nil, 0, err
	}
	p, err := writeObject(set(perms, "allow", a))
	if err != nil {
		return nil, 0, err
	}
	raw, err := writeObject(set(top, "permissions", p))
	if err != nil {
		return nil, 0, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, raw, "", "  "); err != nil { // Indent keeps string bytes as they are
		return nil, 0, err
	}
	out.WriteByte('\n')
	return out.Bytes(), added, nil
}
