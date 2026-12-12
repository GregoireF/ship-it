// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

package release

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/GregoireF/ship-it/internal/core/convention"
	"github.com/GregoireF/ship-it/internal/core/fault"
)

// FragmentDir holds one changelog fragment per pull request, so that pull
// requests never conflict on CHANGELOG.md: a fragment is a Markdown file of
// "### <section>" headings and "- " entries, assembled at release.
const FragmentDir = "changelog.d"

// Sections are Keep a Changelog's, in its order.
var Sections = []string{"Added", "Changed", "Deprecated", "Removed", "Fixed", "Security"}

// Entries maps a section to its entries, each one "- " line with its
// continuation lines joined.
type Entries map[string][]string

// Len counts the entries of every section.
func (e Entries) Len() int {
	n := 0
	for _, s := range Sections {
		n += len(e[s])
	}
	return n
}

// Merge appends the entries of others to e, section by section, in order.
func (e Entries) Merge(others ...Entries) Entries {
	out := Entries{}
	for _, s := range Sections {
		out[s] = append(out[s], e[s]...)
		for _, o := range others {
			out[s] = append(out[s], o[s]...)
		}
	}
	return out
}

// Render writes the entries by section, in Keep a Changelog's order, without
// a trailing newline; "" when there is none.
func (e Entries) Render() string {
	var b strings.Builder
	for _, s := range Sections {
		if len(e[s]) == 0 {
			continue
		}
		fmt.Fprintf(&b, "### %s\n\n%s\n\n", s, strings.Join(e[s], "\n"))
	}
	return strings.TrimSpace(b.String())
}

// ParseEntries reads "### Section" blocks; name says where they come from in
// errors. It fails on an unknown section, or on text outside a section or an
// entry. HTML comments and blank lines are ignored.
func ParseEntries(text, name string) (Entries, error) {
	e := Entries{}
	section := ""
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		at := fmt.Sprintf("%s:%d", name, i+1)
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "" || strings.HasPrefix(trimmed, "<!--"):
		case strings.HasPrefix(trimmed, "### "):
			section = strings.TrimSpace(strings.TrimPrefix(trimmed, "### "))
			if !slices.Contains(Sections, section) {
				return nil, fault.New(fault.ChangelogUnknownSection, "release.changelog.section_unknown",
					"at", at, "section", section, "sections", strings.Join(Sections, ", "))
			}
		case section == "":
			return nil, fault.New(fault.ChangelogOutsideSection, "release.changelog.outside_section", "at", at)
		case strings.HasPrefix(trimmed, "- "):
			e[section] = append(e[section], trimmed)
		default:
			items := e[section]
			if len(items) == 0 {
				return nil, fault.New(fault.ChangelogNotAnEntry, "release.changelog.not_an_entry", "at", at)
			}
			items[len(items)-1] += " " + trimmed
		}
	}
	return e, nil
}

// heading is a version heading of Keep a Changelog: "## [0.1.2] - 2026-11-12".
var heading = regexp.MustCompile(`(?m)^## \[([^\]]+)\](.*)$`)

// datePattern is the ISO date Keep a Changelog writes after a version.
var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// linkDefinition is a line of the file's footer: "[0.1.2]: https://…".
var linkDefinition = regexp.MustCompile(`^\[[^\]]+\]: `)

// bounds returns where the body of the section titled label starts and ends.
func bounds(changelog, label string) (start, end int, found bool) {
	matches := heading.FindAllStringSubmatchIndex(changelog, -1)
	for i, m := range matches {
		if changelog[m[2]:m[3]] != label {
			continue
		}
		end = len(changelog)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		return m[1], end, true
	}
	return 0, 0, false
}

// Section returns the body of version's section ("v0.1.2" or "0.1.2"), the
// notes of its GitHub release: without its heading and without the link
// definitions of the file's footer. It fails when the section is missing,
// undated or empty, so that a release never goes out without its notes.
func Section(changelog, version string) (string, error) {
	version = strings.TrimPrefix(version, "v")
	matches := heading.FindAllStringSubmatchIndex(changelog, -1)
	for _, m := range matches {
		if changelog[m[2]:m[3]] != version {
			continue
		}
		suffix := strings.Fields(strings.TrimPrefix(strings.TrimSpace(changelog[m[4]:m[5]]), "-"))
		if len(suffix) == 0 || !datePattern.MatchString(suffix[0]) {
			return "", fault.New(fault.ChangelogUndated, "release.changelog.undated", "version", version)
		}
		start, end, _ := bounds(changelog, version)
		var body []string
		for _, line := range strings.Split(changelog[start:end], "\n") {
			if !linkDefinition.MatchString(line) {
				body = append(body, line)
			}
		}
		notes := strings.TrimSpace(strings.Join(body, "\n"))
		if notes == "" {
			return "", fault.New(fault.ChangelogEmptySection, "release.changelog.empty_section", "version", version)
		}
		return notes, nil
	}
	return "", fault.New(fault.ChangelogNoSection, "release.changelog.no_section", "version", version)
}

// Unreleased returns the entries written under [Unreleased]. Prose before
// its first "### " heading (a pointer to changelog.d) is not an entry.
func Unreleased(changelog string) (Entries, error) {
	start, end, ok := bounds(changelog, "Unreleased")
	if !ok {
		return nil, fault.New(fault.ChangelogNoUnreleased, "release.changelog.no_unreleased")
	}
	lines := strings.Split(changelog[start:end], "\n")
	first := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), "### ") })
	if first < 0 {
		return Entries{}, nil
	}
	return ParseEntries(strings.Join(lines[first:], "\n"), "CHANGELOG.md [Unreleased]")
}

// UnreleasedNote stays under [Unreleased] once its entries are dated, unless
// DateOptions.Note says otherwise.
const UnreleasedNote = "Entries wait in [changelog.d](changelog.d/) until the release."

// DateOptions completes a dated section: Intro is a summary written before
// the entries, Note the text left under [Unreleased] (UnreleasedNote when empty).
type DateOptions struct {
	Intro, Note string
}

// compareLink is the footer link of [Unreleased]: "[Unreleased]: <repo>/compare/v0.1.2...HEAD".
var compareLink = regexp.MustCompile(`(?m)^\[Unreleased\]: (\S+)/compare/(v[^.\s]+\.[^.\s]+\.[^.\s]+)\.\.\.HEAD$`)

// Date turns [Unreleased] into the dated section of version, with notes as
// its body (the entries under [Unreleased] and the fragments, or entries made
// from commits), and points the compare links at the new version. The
// [Unreleased] section keeps only the note.
func Date(changelog string, version convention.Version, date string, notes Entries, opts DateOptions) (string, error) {
	if !datePattern.MatchString(date) {
		return "", fault.New(fault.InvalidReleaseDate, "release.date.invalid", "date", date)
	}
	start, end, ok := bounds(changelog, "Unreleased")
	if !ok {
		return "", fault.New(fault.ChangelogNoUnreleased, "release.changelog.no_unreleased")
	}
	body := notes.Render()
	if body == "" {
		return "", fault.New(fault.NothingToRelease, "release.nothing", "version", version.String())
	}
	if intro := strings.TrimSpace(opts.Intro); intro != "" {
		body = intro + "\n\n" + body
	}
	note := strings.TrimSpace(opts.Note)
	if note == "" {
		note = UnreleasedNote
	}
	v := version.String()
	out := changelog[:start] + "\n\n" + note + "\n\n## [" + v + "] - " + date + "\n\n" + body + "\n\n" + changelog[end:]
	if m := compareLink.FindStringSubmatch(out); m != nil {
		out = compareLink.ReplaceAllLiteralString(out,
			"[Unreleased]: "+m[1]+"/compare/"+version.Tag()+"...HEAD\n["+v+"]: "+m[1]+"/compare/"+m[2]+"..."+version.Tag())
	}
	return out, nil
}
