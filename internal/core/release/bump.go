// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

package release

import (
	"github.com/GregoireF/ship-it/internal/core/convention"
	"github.com/GregoireF/ship-it/internal/core/fault"
)

// FirstVersion is the version of a project's first release: initial
// development, where 1.0.0 stays a human decision (ADR-0013).
var FirstVersion = convention.Version{Minor: 1}

// Commit is a commit since the last release: its parsed header and a
// reference to show (its short SHA, or its pull request).
type Commit struct {
	Header convention.Header
	Ref    string
}

// Bump is the next release: the version it follows (nil for a first
// release), the version it gets, the increment and the commits that decided
// it, the ones with the highest impact.
type Bump struct {
	From     *convention.Version
	To       convention.Version
	Impact   convention.ReleaseImpact
	Decisive []Commit
}

// Next computes the next release from the commits since last (nil when the
// project has no release yet), with the repository's commit types (rules).
//
// The increment is the highest impact of the commits: a breaking change is
// major, then each type's release in the table. Before 1.0.0 a major impact
// increments the minor version (convention.Version.Next). A pre-release is
// followed by its own version: 1.0.0-rc.2 and a fix give 1.0.0. It fails with
// NothingToRelease when no commit calls for a release.
func Next(last *convention.Version, commits []Commit, rules convention.Rules) (Bump, error) {
	b := Bump{From: last}
	for _, c := range commits {
		impact := rules.ReleaseImpactOf(c.Header)
		switch {
		case impact > b.Impact:
			b.Impact, b.Decisive = impact, []Commit{c}
		case impact == b.Impact && impact != convention.NoRelease:
			b.Decisive = append(b.Decisive, c)
		}
	}
	if b.Impact == convention.NoRelease {
		if last == nil {
			return Bump{}, fault.New(fault.NothingToRelease, "release.nothing_yet")
		}
		return Bump{}, fault.New(fault.NothingToRelease, "release.nothing_since", "tag", last.Tag())
	}
	switch {
	case last == nil:
		b.To = FirstVersion
	case last.Pre != "":
		b.To = convention.Version{Major: last.Major, Minor: last.Minor, Patch: last.Patch}
	default:
		b.To = last.Next(b.Impact)
	}
	return b, nil
}

// sectionOf is the Keep a Changelog section of a commit type, for entries
// made from commits.
var sectionOf = map[convention.CommitType]string{
	convention.Feature:     "Added",
	convention.BugFix:      "Fixed",
	convention.SecurityFix: "Security",
	convention.Reversion:   "Removed",
}

// EntriesFromCommits makes changelog entries from the commits that call for
// a release, for a repository without fragments: one entry per commit, in
// the section of its type ("Changed" for the others), breaking changes
// flagged first. Commits without release impact (docs, tests, CI…) are left
// out: users see nothing of them.
func EntriesFromCommits(commits []Commit, rules convention.Rules) Entries {
	e := Entries{}
	for _, c := range commits {
		if rules.ReleaseImpactOf(c.Header) == convention.NoRelease {
			continue
		}
		section, ok := sectionOf[c.Header.Type]
		if !ok || c.Header.Breaking {
			section = "Changed"
		}
		entry := "- "
		if c.Header.Breaking {
			entry += "**Breaking:** "
		}
		if c.Header.Scope != "" {
			entry += "`" + c.Header.Scope + "`: "
		}
		entry += c.Header.Subject
		if c.Ref != "" {
			entry += " (" + c.Ref + ")"
		}
		e[section] = append(e[section], entry)
	}
	return e
}
