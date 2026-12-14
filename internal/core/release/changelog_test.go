// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

package release

import (
	"errors"
	"strings"
	"testing"

	"github.com/GregoireF/ship-it/internal/core/convention"
	"github.com/GregoireF/ship-it/internal/core/fault"
)

const changelog = `# Changelog

## [Unreleased]

Entries wait in changelog.d.

### Added

- ` + "`ship uninstall`" + ` (#1).

## [0.1.1] - 2026-11-07

Fixes found on real repositories.

### Fixed

- a fix (#17)

## [0.1.0] - 2026-11-07 [YANKED]

First release.

[Unreleased]: https://github.com/GregoireF/ship-it/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/GregoireF/ship-it/compare/v0.1.0...v0.1.1
`

func isCode(err error, code fault.Code) bool { return errors.Is(err, &fault.Fault{Code: code}) }

func TestParseEntries(t *testing.T) {
	e, err := ParseEntries("<!-- how to -->\n### Added\n\n- `ship preview` suggests reviewers,\n  from CODEOWNERS (#2).\n\n### Fixed\n\n- a typo (#4).\n", "a.md")
	if err != nil {
		t.Fatal(err)
	}
	want := Entries{"Added": {"- `ship preview` suggests reviewers, from CODEOWNERS (#2)."}, "Fixed": {"- a typo (#4)."}}
	if got, w := e.Render(), want.Render(); got != w || e.Len() != 2 {
		t.Errorf("entries = %q (%d), want %q", got, e.Len(), w)
	}
	for text, code := range map[string]fault.Code{
		"- an entry without a section\n":        fault.ChangelogOutsideSection,
		"### Improved\n\n- x\n":                 fault.ChangelogUnknownSection,
		"### Fixed\n\nprose, not an entry\n":    fault.ChangelogNotAnEntry,
		"### Fixed\r\n\r\nprose on Windows\r\n": fault.ChangelogNotAnEntry,
	} {
		if _, err := ParseEntries(text, "f.md"); !isCode(err, code) {
			t.Errorf("%q: %v, want %s", text, err, code)
		}
	}
}

func TestRenderKeepsTheSectionOrder(t *testing.T) {
	e := Entries{"Security": {"- s"}, "Added": {"- a"}, "Fixed": {"- f"}}
	if got, want := e.Render(), "### Added\n\n- a\n\n### Fixed\n\n- f\n\n### Security\n\n- s"; got != want {
		t.Errorf("Render = %q, want %q", got, want)
	}
	if (Entries{}).Render() != "" {
		t.Error("no entry must render nothing")
	}
}

func TestMerge(t *testing.T) {
	got := Entries{"Added": {"- 1"}}.Merge(Entries{"Added": {"- 2"}, "Fixed": {"- 3"}}, Entries{"Added": {"- 4"}})
	if want := "### Added\n\n- 1\n- 2\n- 4\n\n### Fixed\n\n- 3"; got.Render() != want {
		t.Errorf("Merge = %q, want %q", got.Render(), want)
	}
}

func TestSection(t *testing.T) {
	notes, err := Section(changelog, "v0.1.1")
	if err != nil || notes != "Fixes found on real repositories.\n\n### Fixed\n\n- a fix (#17)" {
		t.Errorf("Section(v0.1.1) = %q, %v", notes, err)
	}
	// The last section ends before the link definitions; a marker after the date is fine.
	if notes, err := Section(changelog, "0.1.0"); err != nil || notes != "First release." {
		t.Errorf("Section(0.1.0) = %q, %v", notes, err)
	}
	for version, code := range map[string]fault.Code{
		"Unreleased": fault.ChangelogUndated,
		"v9.9.9":     fault.ChangelogNoSection,
	} {
		if _, err := Section(changelog, version); !isCode(err, code) {
			t.Errorf("Section(%s): %v, want %s", version, err, code)
		}
	}
	if _, err := Section("## [1.0.0] - 2026-01-01\n\n[1.0.0]: https://x\n", "1.0.0"); !isCode(err, fault.ChangelogEmptySection) {
		t.Errorf("empty section: %v", err)
	}
	if _, err := Section("## [1.0.0]\n\n- x\n", "1.0.0"); !isCode(err, fault.ChangelogUndated) {
		t.Errorf("heading without a suffix: %v", err)
	}
}

func TestUnreleased(t *testing.T) {
	e, err := Unreleased(changelog)
	if err != nil || e.Render() != "### Added\n\n- `ship uninstall` (#1)." {
		t.Errorf("Unreleased = %q, %v (the prose before the first section is not an entry)", e.Render(), err)
	}
	if e, err := Unreleased("## [Unreleased]\n\nOnly a note.\n"); err != nil || e.Len() != 0 {
		t.Errorf("note only: %v, %v", e, err)
	}
	if _, err := Unreleased("# Changelog\n"); !isCode(err, fault.ChangelogNoUnreleased) {
		t.Errorf("no [Unreleased]: %v", err)
	}
}

func TestDate(t *testing.T) {
	written, err := Unreleased(changelog)
	if err != nil {
		t.Fatal(err)
	}
	fragments := Entries{"Fixed": {"- `ship bug` reads the right run (#3)."}}
	v := convention.Version{Minor: 2}
	got, err := Date(changelog, v, "2026-12-01", written.Merge(fragments), DateOptions{Intro: "Releases, built in.", Note: "See changelog.d."})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"## [Unreleased]\n\nSee changelog.d.\n\n## [0.2.0] - 2026-12-01\n\nReleases, built in.\n\n### Added\n\n- `ship uninstall` (#1).\n\n### Fixed\n\n- `ship bug` reads the right run (#3).\n\n## [0.1.1]",
		"[Unreleased]: https://github.com/GregoireF/ship-it/compare/v0.2.0...HEAD\n[0.2.0]: https://github.com/GregoireF/ship-it/compare/v0.1.1...v0.2.0\n[0.1.1]:",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("CHANGELOG lacks:\n%s\n--- got:\n%s", want, got)
		}
	}
	if notes, err := Section(got, v.Tag()); err != nil || !strings.HasPrefix(notes, "Releases, built in.") {
		t.Errorf("notes of the new release: %q, %v", notes, err)
	}
	// Once dated, nothing is pending, and the default note is used.
	if e, err := Unreleased(got); err != nil || e.Len() != 0 {
		t.Errorf("pending after the release: %v, %v", e, err)
	}
	again, err := Date(changelog, v, "2026-12-01", written, DateOptions{})
	if err != nil || !strings.Contains(again, "## [Unreleased]\n\n"+UnreleasedNote+"\n\n## [0.2.0]") {
		t.Errorf("default note: %v\n%s", err, again)
	}
}

func TestDateRefuses(t *testing.T) {
	v := convention.Version{Minor: 2}
	some := Entries{"Added": {"- x"}}
	cases := []struct {
		name, changelog, date string
		notes                 Entries
		code                  fault.Code
	}{
		{"bad date", changelog, "2026-12-1", some, fault.InvalidReleaseDate},
		{"no unreleased", "# Changelog\n", "2026-12-01", some, fault.ChangelogNoUnreleased},
		{"no notes", changelog, "2026-12-01", Entries{}, fault.NothingToRelease},
	}
	for _, tc := range cases {
		if _, err := Date(tc.changelog, v, tc.date, tc.notes, DateOptions{}); !isCode(err, tc.code) {
			t.Errorf("%s: %v, want %s", tc.name, err, tc.code)
		}
	}
}
