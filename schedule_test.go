package main

import (
	"strings"
	"testing"
)

func TestScheduleQuotingAndUser(t *testing.T) {
	got, err := scheduleCommand(`C:\Tools\lumio-driftguard.exe`, `C:\My Docs\p.json`, false)
	if err != nil {
		t.Fatal(err)
	}
	want := `/TR "\"C:\Tools\lumio-driftguard.exe\" check -p \"C:\My Docs\p.json\""`
	if !strings.Contains(got, want) {
		t.Fatalf("missing %s in\n%s", want, got)
	}
	if strings.Contains(got, "SYSTEM") && strings.Contains(got, "/RU") {
		t.Fatal("must not run as SYSTEM")
	}
}

func TestScheduleRelativeBecomesAbsolute(t *testing.T) {
	got, err := scheduleCommand(`C:\t\d.exe`, "x.json", true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, `-p \"x.json`) {
		t.Fatalf("profile left relative:\n%s", got)
	}
	if !strings.Contains(got, "fix --apply") {
		t.Fatal("apply missing")
	}
}

func TestScheduleRejectsQuote(t *testing.T) {
	if _, err := scheduleCommand("a", `b"c`, false); err == nil {
		t.Fatal("expected error")
	}
}
