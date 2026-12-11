// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

// Command releasenotes prints the section of CHANGELOG.md for one version,
// without its heading: the notes of the GitHub release, which GoReleaser
// would otherwise fill with a list of commits (release.yml passes them with
// --release-notes). Run it from the module root:
//
//	go run ./tools/releasenotes v0.1.2 > notes.md
//
// It fails when the version has no dated section, so that a release never
// goes out without its notes.
//
// Pull requests write their entries in changelog.d/ (#148), never in
// CHANGELOG.md, so that they do not conflict:
//
//	go run ./tools/releasenotes -pending                      # what the next release says
//	go run ./tools/releasenotes -release v0.2.0 2026-12-01    # date it in CHANGELOG.md, remove the fragments
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/GregoireF/ship-it/internal/core/convention"
	"github.com/GregoireF/ship-it/internal/core/fault"
	"github.com/GregoireF/ship-it/internal/core/release"
	"github.com/GregoireF/ship-it/internal/i18n"
)

func main() {
	args := os.Args[1:]
	// -check reads the pull request from the environment (untrusted input,
	// never a command line): TITLE, LABELS (comma-separated), CHANGED (the
	// changed files, one per line).
	if len(args) == 1 && args[0] == "-check" {
		if !checkFragment(os.Stdout, os.Getenv("TITLE"), strings.Split(os.Getenv("LABELS"), ","), strings.Fields(os.Getenv("CHANGED"))) {
			os.Exit(1)
		}
		return
	}
	if len(args) == 0 || (args[0] == "-release" && len(args) != 3) || (args[0] != "-release" && len(args) != 1) {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/releasenotes <version> | -pending | -release <version> <YYYY-MM-DD>")
		os.Exit(2)
	}
	content, err := os.ReadFile("CHANGELOG.md")
	if err == nil {
		err = run(args, string(content))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "releasenotes:", message(err))
		os.Exit(1)
	}
}

// message renders a fault in English, with its code; other errors as they are.
func message(err error) string {
	var f *fault.Fault
	if errors.As(err, &f) {
		return string(f.Code) + ": " + i18n.Render(i18n.English, f.Key, f.Params)
	}
	return err.Error()
}

func run(args []string, changelog string) error {
	switch args[0] {
	case "-pending", "-release":
		fragments, files, err := readFragments(FragmentDir)
		if err != nil {
			return err
		}
		if args[0] == "-pending" {
			notes, err := pending(changelog, fragments)
			if err == nil {
				fmt.Println(notes)
			}
			return err
		}
		out, err := date(changelog, fragments, args[1], args[2])
		if err != nil {
			return err
		}
		if err := os.WriteFile("CHANGELOG.md", []byte(out), 0o644); err != nil {
			return err
		}
		for _, f := range files {
			if err := os.Remove(f); err != nil {
				return err
			}
		}
		fmt.Fprintf(os.Stderr, "CHANGELOG.md: [%s] dated %s from %d fragments; add its summary line.\n", strings.TrimPrefix(args[1], "v"), args[2], len(files))
		return nil
	}
	return write(os.Stdout, changelog, args[0])
}

// date turns [Unreleased] and the fragments into the dated section of version.
func date(changelog string, fragments release.Entries, version, day string) (string, error) {
	v, err := convention.ParseVersion(version)
	if err != nil {
		return "", err
	}
	written, err := release.Unreleased(changelog)
	if err != nil {
		return "", err
	}
	return release.Date(changelog, v, day, written.Merge(fragments), release.DateOptions{Note: unreleasedNote})
}

// write prints the section of version ("v0.1.2" or "0.1.2"), its body only.
func write(w io.Writer, changelog, version string) error {
	notes, err := release.Section(changelog, version)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, notes)
	return err
}
