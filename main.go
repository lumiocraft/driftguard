package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const version = "0.1.1"

const usage = `driftguard %s
Notice when Windows Update, an installer or an app flips your privacy and
performance settings back, and put them right. Safe by default: nothing is
written unless you pass --apply, and every fix saves an undo file first.

Commands
  scan                       show every catalog setting against the recommended value
  snapshot -o FILE           save the current state of this PC as a profile
  check    [-p FILE]         report drift against a profile (default: recommended). Exit 1 if drift
  fix      [-p FILE] --apply put drifted settings right, saving an undo file
  undo     -f UNDOFILE       restore the values saved by a fix
  schedule [-p FILE]         print the scheduled task command that runs check or fix weekly
  list                       list the catalog ids

Flags
  --apply     really write (fix and undo are dry runs without it)
  --only a,b  limit to these ids (see list)
  --demo FILE use a JSON file as a fake registry (try the tool anywhere, even off Windows)
`

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" || os.Args[1] == "help" {
		fmt.Printf(usage, version)
		return
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	profile := fs.String("p", "", "profile file (default recommended)")
	out := fs.String("o", "", "output file")
	file := fs.String("f", "", "undo file")
	apply := fs.Bool("apply", false, "really write (fix and undo are dry runs without it); also lets snapshot overwrite an existing profile")
	only := fs.String("only", "", "comma separated ids")
	demo := fs.String("demo", "", "fake registry json file")
	fs.Parse(os.Args[2:])

	var reg Registry = RegExe{}
	if *demo != "" {
		f, err := NewFake(*demo)
		die(err)
		reg = f
	} else if !isWindows() {
		if cmd != "list" && cmd != "schedule" {
			fmt.Fprintln(os.Stderr, "This is not Windows. Use --demo FILE to try it against a fake registry.")
			os.Exit(2)
		}
	}
	filter := parseOnly(*only)

	switch cmd {
	case "list":
		for _, s := range Catalog {
			fmt.Printf("%-16s %-12s %s\n", s.ID, s.Group, s.Title)
		}
	case "scan", "check", "fix":
		p := loadOrRecommended(*profile)
		rows, err := Compare(reg, filterProfile(p, filter))
		die(err)
		printRows(rows, cmd == "scan")
		drift := 0
		for _, r := range rows {
			if r.Drift {
				drift++
			}
		}
		if cmd == "scan" || cmd == "check" {
			fmt.Printf("\n%d of %d settings differ from the profile.\n", drift, len(rows))
			if cmd == "check" && drift > 0 {
				os.Exit(1)
			}
			return
		}
		if drift == 0 {
			fmt.Println("\nNothing to fix.")
			return
		}
		if !*apply {
			fmt.Printf("\nDry run: %d settings would change. Run again with --apply to write them.\n", drift)
			return
		}
		undo, n, err := Apply(reg, rows)
		path := undoPath()
		if n > 0 {
			if e := SaveProfile(path, undo); e != nil {
				fmt.Fprintln(os.Stderr, "could not save undo file:", e)
			} else {
				fmt.Println("\nUndo file:", path)
			}
		}
		die(err)
		fmt.Printf("Fixed %d settings. Undo with: driftguard undo -f %s --apply\n", n, path)
	case "snapshot":
		if *out == "" {
			die(fmt.Errorf("snapshot needs -o FILE"))
		}
		if _, err := os.Stat(*out); err == nil && !*apply {
			die(fmt.Errorf("%s already exists; pass --apply to overwrite your saved profile", *out))
		}
		p, err := Snapshot(reg)
		die(err)
		die(SaveProfile(*out, p))
		fmt.Printf("Saved %d settings to %s\n", len(p.Settings), *out)
	case "undo":
		if *file == "" {
			die(fmt.Errorf("undo needs -f UNDOFILE"))
		}
		p, err := LoadProfile(*file)
		die(err)
		rows, err := Compare(reg, p)
		die(err)
		printRows(rows, false)
		if !*apply {
			fmt.Println("\nDry run. Add --apply to restore these values.")
			return
		}
		_, n, err := Apply(reg, rows)
		die(err)
		fmt.Printf("Restored %d settings.\n", n)
	case "schedule":
		exe, _ := os.Executable()
		prof := *profile
		if prof != "" {
			if _, err := os.Stat(prof); err != nil {
				die(fmt.Errorf("profile %q not found: %v", prof, err))
			}
		}
		cmdline, err := scheduleCommand(exe, prof, *apply)
		die(err)
		fmt.Print(cmdline)
	default:
		fmt.Printf(usage, version)
		os.Exit(2)
	}
}

// absWin makes p absolute without mangling a Windows path when we are not on Windows.
func absWin(p string) (string, error) {
	if len(p) > 2 && p[1] == ':' && (p[2] == '\\' || p[2] == '/') || strings.HasPrefix(p, `\\\\`) {
		return p, nil
	}
	return filepath.Abs(p)
}

// scheduleCommand builds the schtasks line. The task runs as the user who creates it
// (no /RU), so HKCU settings are the user's own, not SYSTEM's. The inner program path
// and profile path are quoted with \" inside the /TR value.
func scheduleCommand(exe, profile string, apply bool) (string, error) {
	args := "check"
	if apply {
		args = "fix --apply"
	}
	if profile != "" {
		if strings.Contains(profile, `"`) {
			return "", fmt.Errorf("profile path must not contain a double quote")
		}
		p, err := absWin(profile)
		if err != nil {
			return "", err
		}
		args += ` -p \"` + p + `\"`
	}
	tr := `\"` + exe + `\" ` + args
	note := "It runs check (read only)."
	if apply {
		note = "It runs fix --apply, which writes to the registry and saves an undo file."
	}
	return "Run this in an elevated Command Prompt, as the user whose settings you want guarded.\n" +
		"It runs as YOU (not SYSTEM) every Sunday 03:00, while you are signed in, so per-user (HKCU) settings are yours. " + note + "\n\n" +
		`  schtasks /Create /TN "DriftGuard" /SC WEEKLY /D SUN /ST 03:00 /RL HIGHEST /TR "` + tr + `"` + "\n\n" +
		`Remove with: schtasks /Delete /TN "DriftGuard" /F` + "\n", nil
}

func isWindows() bool { return os.PathSeparator == '\\' }

func die(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
}

func parseOnly(s string) map[string]bool {
	if s == "" {
		return nil
	}
	m := map[string]bool{}
	for _, id := range strings.Split(s, ",") {
		id = strings.TrimSpace(id)
		if _, ok := ByID(id); !ok {
			die(fmt.Errorf("unknown id %q, run list", id))
		}
		m[id] = true
	}
	return m
}

func filterProfile(p Profile, f map[string]bool) Profile {
	if f == nil {
		return p
	}
	q := Profile{Created: p.Created, Note: p.Note, Settings: map[string]Value{}}
	for id, v := range p.Settings {
		if f[id] {
			q.Settings[id] = v
		}
	}
	return q
}

func loadOrRecommended(path string) Profile {
	if path == "" {
		return Recommended()
	}
	p, err := LoadProfile(path)
	die(err)
	return p
}

func undoPath() string {
	dir := os.Getenv("ProgramData")
	if dir == "" {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "driftguard")
	os.MkdirAll(dir, 0o755)
	return filepath.Join(dir, "undo-"+time.Now().Format("20060102-150405")+".json")
}

func printRows(rows []Row, all bool) {
	fmt.Printf("%-3s %-16s %-12s %-9s %-9s %s\n", "", "ID", "GROUP", "NOW", "WANT", "SETTING")
	for _, r := range rows {
		mark := "ok"
		if r.Drift {
			mark = "!!"
		}
		fmt.Printf("%-3s %-16s %-12s %-9s %-9s %s\n", mark, r.S.ID, r.S.Group, r.CurrentText(), r.WantText(), trunc(r.S.Title, 60))
	}
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
