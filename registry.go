package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// Value is a DWORD read from the registry. Exists is false when the value is absent.
type Value struct {
	Exists bool   `json:"exists"`
	Data   uint32 `json:"data,omitempty"`
}

// Registry is the small surface the tool needs. Tests and demo mode use a fake.
type Registry interface {
	Get(key, name string) (Value, error)
	Set(key, name string, data uint32) error
	Delete(key, name string) error
}

// ---- Windows backend through reg.exe (no dependencies) ----

type RegExe struct{}

var dwordLine = regexp.MustCompile(`(?i)REG_DWORD\s+0x([0-9a-f]+)`)

func (RegExe) Get(key, name string) (Value, error) {
	out, err := exec.Command("reg", "query", key, "/v", name).CombinedOutput()
	if err != nil {
		s := string(out)
		if strings.Contains(strings.ToLower(s), "unable to find") {
			return Value{}, nil
		}
		return Value{}, fmt.Errorf("reg query %s: %v: %s", key, err, strings.TrimSpace(s))
	}
	m := dwordLine.FindStringSubmatch(string(out))
	if m == nil {
		return Value{}, errors.New("value is not a DWORD: " + key + "\\" + name)
	}
	n, _ := strconv.ParseUint(m[1], 16, 32)
	return Value{Exists: true, Data: uint32(n)}, nil
}

func (RegExe) Set(key, name string, data uint32) error {
	out, err := exec.Command("reg", "add", key, "/v", name, "/t", "REG_DWORD", "/d", strconv.FormatUint(uint64(data), 10), "/f").CombinedOutput()
	if err != nil {
		return fmt.Errorf("reg add failed (admin rights needed for HKLM): %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (RegExe) Delete(key, name string) error {
	out, err := exec.Command("reg", "delete", key, "/v", name, "/f").CombinedOutput()
	if err != nil && !strings.Contains(strings.ToLower(string(out)), "unable to find") {
		return fmt.Errorf("reg delete failed: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// ---- File backed fake, for tests and --demo ----

type FakeReg struct {
	Path string
	M    map[string]Value
}

func NewFake(path string) (*FakeReg, error) {
	f := &FakeReg{Path: path, M: map[string]Value{}}
	b, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(b, &f.M); err != nil {
			return nil, err
		}
	}
	return f, nil
}

func (f *FakeReg) save() error {
	b, _ := json.MarshalIndent(f.M, "", "  ")
	return os.WriteFile(f.Path, b, 0o644)
}
func fk(key, name string) string                       { return strings.ToLower(key) + "|" + strings.ToLower(name) }
func (f *FakeReg) Get(key, name string) (Value, error) { return f.M[fk(key, name)], nil }
func (f *FakeReg) Set(key, name string, d uint32) error {
	f.M[fk(key, name)] = Value{Exists: true, Data: d}
	return f.save()
}
func (f *FakeReg) Delete(key, name string) error {
	delete(f.M, fk(key, name))
	return f.save()
}
