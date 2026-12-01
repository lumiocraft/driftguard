# Lumio DriftGuard

[![ci](https://github.com/lumiocraft/lumio-driftguard/actions/workflows/ci.yml/badge.svg)](https://github.com/lumiocraft/lumio-driftguard/actions/workflows/ci.yml) [![license: MIT](https://img.shields.io/badge/license-MIT-2ea44f.svg)](LICENSE) ![platform: Windows](https://img.shields.io/badge/platform-Windows-555555) ![telemetry: none](https://img.shields.io/badge/telemetry-none-lightgrey)

Windows Update, installers and apps quietly flip your privacy and performance settings back. You tweak something once, and a month later it is undone. DriftGuard remembers what you want, tells you what drifted, and puts it right.

Single `.exe`, no dependencies, no network, no telemetry. MIT licence.

## Install

Download `lumio-driftguard-windows-amd64.exe` (or `-arm64`) and `SHA256SUMS.txt` from the [latest release](https://github.com/lumiocraft/lumio-driftguard/releases/latest), then check the file:

```
certutil -hashfile lumio-driftguard-windows-amd64.exe SHA256
```

The hash must match the line in `SHA256SUMS.txt`. The exe is unsigned, so SmartScreen may warn. Or build it yourself with Go (see Build).

## Why this exists

The big Windows tweak tools (WinUtil, Win11Debloat, Optimizer, Winhance) apply settings once. Their issue trackers keep asking for the same missing pieces: a way to notice settings that Windows reverted ([WinUtil #5206](https://github.com/ChrisTitusTech/winutil/issues/5206)), a way to keep a machine matching a config, and a clean undo. DriftGuard does only that, and does it safely:

- Dry run by default. Nothing is written without `--apply`.
- Every fix saves an undo file with the previous values first.
- `check` returns exit code 1 on drift, so scripts and the scheduler can react.
- Each of the 28 catalog settings is a documented registry value with a one-line reason. Run `list` to see them.

## What it looks like

This is real output from the program (run against a file-backed demo registry so it can be tried anywhere; on Windows it reads the real registry):

![drift check, dry run, fix, and clean check](docs/demo.svg)

```
$ lumio-driftguard check --only adid,copilot,recall,gamedvr,fileext
!!  adid       Privacy      not set   0         Advertising ID
!!  copilot    AI           not set   1         Windows Copilot
...
5 of 5 settings differ from the profile.      (exit code 1)

$ lumio-driftguard fix --only adid,copilot,recall,gamedvr,fileext --apply
Undo file: C:\ProgramData\lumio-driftguard\undo-20261130-183250.json
Fixed 5 settings.
```

## Commands

| Command | What it does |
|---|---|
| `scan` | Show every catalog setting against the recommended value |
| `snapshot -o my.json` | Save the current state of this PC as your own profile |
| `check [-p my.json]` | Report drift. Exit 1 if anything differs |
| `fix [-p my.json] --apply` | Put drifted settings right, saving an undo file first |
| `undo -f undo-....json --apply` | Restore the values a fix replaced |
| `schedule` | Print the `schtasks` command for a weekly check or fix |
| `list` | List catalog ids. Use `--only id1,id2` to limit any command |

## Typical use

1. Set Windows up the way you like it, then run `lumio-driftguard snapshot -o my.json`.
2. Run `lumio-driftguard schedule -p my.json` and paste the printed command into an admin prompt, signed in as your normal user. Every Sunday at 03:00 it runs `check` (read only) as you. Relative profile paths are made absolute. Add `--apply` to schedule `fix --apply` instead.
3. When a Windows feature update undoes something, run `lumio-driftguard fix -p my.json --apply`.

## Honest limits

- Windows only for real use. On other systems the `--demo FILE` option uses a JSON file as a fake registry.
- The scheduled task runs as the user who creates it, not SYSTEM, because many catalog settings are per-user (HKCU) and SYSTEM would read its own empty hive. It runs only while you are signed in. Keep the profile file where it is, since the task points at its full path.
- HKLM settings need an admin prompt to write. Reads work without it.
- The Diagnostic data policy is fully honored only on Enterprise and Education. Home and Pro treat 0 as Basic.
- It manages registry DWORD settings only. It does not remove apps or touch services.
- CI runs the unit tests and a read-only `scan` on a real Windows runner. Live writes on a real machine are not covered by CI yet.

## Build

```
go build -o lumio-driftguard.exe .
go test ./...
```
