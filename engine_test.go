package main

import (
	"path/filepath"
	"testing"
)

func fake(t *testing.T) *FakeReg {
	f, err := NewFake(filepath.Join(t.TempDir(), "reg.json"))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestCatalogUniqueIDs(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range Catalog {
		if seen[s.ID] {
			t.Fatalf("duplicate id %s", s.ID)
		}
		seen[s.ID] = true
		if s.Key == "" || s.Name == "" || s.Why == "" {
			t.Fatalf("incomplete %s", s.ID)
		}
	}
}

func TestDriftFixUndoRoundTrip(t *testing.T) {
	f := fake(t)
	// Windows Update flipped advertising ID back on and Recall policy is absent.
	f.Set(`HKCU\Software\Microsoft\Windows\CurrentVersion\AdvertisingInfo`, "Enabled", 1)
	rows, err := Compare(f, Recommended())
	if err != nil {
		t.Fatal(err)
	}
	d := 0
	for _, r := range rows {
		if r.Drift {
			d++
		}
	}
	if d != len(Catalog) {
		t.Fatalf("expected every setting to drift on a blank machine, got %d of %d", d, len(Catalog))
	}
	undo, n, err := Apply(f, rows)
	if err != nil || n != len(Catalog) {
		t.Fatalf("apply n=%d err=%v", n, err)
	}
	rows, _ = Compare(f, Recommended())
	for _, r := range rows {
		if r.Drift {
			t.Fatalf("still drifting: %s", r.S.ID)
		}
	}
	// undo restores: adid back to 1, everything else removed
	urows, _ := Compare(f, undo)
	if _, _, err := Apply(f, urows); err != nil {
		t.Fatal(err)
	}
	v, _ := f.Get(`HKCU\Software\Microsoft\Windows\CurrentVersion\AdvertisingInfo`, "Enabled")
	if !v.Exists || v.Data != 1 {
		t.Fatalf("adid not restored: %+v", v)
	}
	v, _ = f.Get(`HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis")
	if v.Exists {
		t.Fatalf("recall policy should be removed again")
	}
}

func TestSnapshotThenNoDrift(t *testing.T) {
	f := fake(t)
	f.Set(`HKCU\System\GameConfigStore`, "GameDVR_Enabled", 1)
	p, err := Snapshot(f)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := Compare(f, p)
	for _, r := range rows {
		if r.Drift {
			t.Fatalf("snapshot should match itself: %s", r.S.ID)
		}
	}
	f.Set(`HKCU\System\GameConfigStore`, "GameDVR_Enabled", 0)
	rows, _ = Compare(f, p)
	found := false
	for _, r := range rows {
		if r.S.ID == "gamedvr" && r.Drift {
			found = true
		}
	}
	if !found {
		t.Fatal("expected gamedvr drift after change")
	}
}

func TestProfileSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.json")
	if err := SaveProfile(path, Recommended()); err != nil {
		t.Fatal(err)
	}
	p, err := LoadProfile(path)
	if err != nil || len(p.Settings) != len(Catalog) {
		t.Fatalf("load: %v %d", err, len(p.Settings))
	}
}
