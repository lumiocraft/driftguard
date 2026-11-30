package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Profile maps setting ID to the wanted state.
type Profile struct {
	Created  string           `json:"created"`
	Settings map[string]Value `json:"settings"`
	Note     string           `json:"note,omitempty"`
}

type Row struct {
	S       Setting
	Current Value
	Want    Value
	Drift   bool
}

func (r Row) CurrentText() string {
	if !r.Current.Exists {
		return "not set"
	}
	return fmt.Sprint(r.Current.Data)
}
func (r Row) WantText() string {
	if !r.Want.Exists {
		return "not set"
	}
	return fmt.Sprint(r.Want.Data)
}

// Recommended builds the built-in profile from the catalog.
func Recommended() Profile {
	p := Profile{Created: time.Now().UTC().Format(time.RFC3339), Settings: map[string]Value{}, Note: "built-in recommended profile"}
	for _, s := range Catalog {
		p.Settings[s.ID] = Value{Exists: true, Data: s.Want}
	}
	return p
}

// Snapshot records the current state of every catalog setting.
func Snapshot(r Registry) (Profile, error) {
	p := Profile{Created: time.Now().UTC().Format(time.RFC3339), Settings: map[string]Value{}, Note: "snapshot of this machine"}
	for _, s := range Catalog {
		v, err := r.Get(s.Key, s.Name)
		if err != nil {
			return p, err
		}
		p.Settings[s.ID] = v
	}
	return p, nil
}

// Compare returns one row per setting in the profile, in catalog order.
func Compare(r Registry, p Profile) ([]Row, error) {
	var rows []Row
	for _, s := range Catalog {
		want, ok := p.Settings[s.ID]
		if !ok {
			continue
		}
		cur, err := r.Get(s.Key, s.Name)
		if err != nil {
			return nil, err
		}
		rows = append(rows, Row{S: s, Current: cur, Want: want, Drift: cur != want})
	}
	return rows, nil
}

// Apply writes the wanted values for drifted rows. It returns the previous state
// of every row it touched so the change can be undone.
func Apply(r Registry, rows []Row) (Profile, int, error) {
	undo := Profile{Created: time.Now().UTC().Format(time.RFC3339), Settings: map[string]Value{}, Note: "undo file: state before fix"}
	n := 0
	for _, row := range rows {
		if !row.Drift {
			continue
		}
		undo.Settings[row.S.ID] = row.Current
		var err error
		if row.Want.Exists {
			err = r.Set(row.S.Key, row.S.Name, row.Want.Data)
		} else {
			err = r.Delete(row.S.Key, row.S.Name)
		}
		if err != nil {
			return undo, n, fmt.Errorf("%s: %w", row.S.ID, err)
		}
		n++
	}
	return undo, n, nil
}

func SaveProfile(path string, p Profile) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func LoadProfile(path string) (Profile, error) {
	var p Profile
	b, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	err = json.Unmarshal(b, &p)
	if err == nil && p.Settings == nil {
		err = fmt.Errorf("%s has no settings", path)
	}
	return p, err
}
