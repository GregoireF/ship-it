// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

package app

import (
	"context"
	"path"
	"regexp"

	"github.com/GregoireF/ship-it/internal/core/pullrequest"
	"github.com/GregoireF/ship-it/internal/core/release"
)

// fragmentReadLimit bounds the size of one changelog fragment.
const fragmentReadLimit = 64 << 10

// ReleasePlan is what `ship release plan` shows: the next release of HEAD,
// computed from the commits since the last release tag. It changes nothing.
type ReleasePlan struct {
	// Last is the tag of the last release, "" for a first release: the
	// highest version tag of the repository, so that a release made from a
	// maintenance branch (v0.1.2 off v0.1.0) is never released again.
	Last string `json:"last,omitempty"`
	// Since is the highest version tag HEAD reaches, where the commits are
	// counted from; it differs from Last after a maintenance release.
	Since string `json:"since,omitempty"`
	// Version and Tag are the next release.
	Version string `json:"version"`
	Tag     string `json:"tag"`
	// Impact is the increment: patch, minor or major.
	Impact string `json:"impact"`
	// Commits counts the commits since Since; Ignored those whose header does
	// not follow the conventions, which change no version.
	Commits int `json:"commits"`
	Ignored int `json:"ignored,omitempty"`
	// Decisive are the commits with the highest impact, which decided it.
	Decisive []ReleaseCommit `json:"decisive"`
	// Source says where Notes come from: "fragments" (changelog.d/) or
	// "commits" when there are none.
	Source string `json:"source"`
	Notes  string `json:"notes"`
}

// ReleaseCommit is one commit of a release plan.
type ReleaseCommit struct {
	Ref    string `json:"ref"`
	Header string `json:"header"`
}

// pullRequestRef is the "(#123)" GitHub appends to a squash-merged title.
var pullRequestRef = regexp.MustCompile(`\(#\d+\)$`)

// PlanRelease computes the next release of HEAD: it follows the highest
// version tag of the repository, by the highest impact of the commits since
// the highest version tag HEAD reaches (release.Next); the notes are the
// fragments of changelog.d/ in HEAD or, without fragments, the commits. It fails with
// NothingToRelease when no commit calls for a release.
func PlanRelease(ctx context.Context, ws Workspace) (ReleasePlan, error) {
	eff, err := LoadSettings(ctx, ws)
	if err != nil {
		return ReleasePlan{}, err
	}
	rules := eff.Settings.Conventions()
	all, err := ws.Git.Tags(ctx, "")
	if err != nil {
		return ReleasePlan{}, err
	}
	reachable, err := ws.Git.Tags(ctx, "HEAD")
	if err != nil {
		return ReleasePlan{}, err
	}
	last, lastTag := release.Latest(all)
	_, since := release.Latest(reachable)
	records, err := ws.Git.CommitsBetween(ctx, since, "HEAD")
	if err != nil {
		return ReleasePlan{}, err
	}
	plan := ReleasePlan{Last: lastTag, Since: since, Commits: len(records)}
	var commits []release.Commit
	var subjects []string
	for _, r := range records {
		subject, _ := pullrequest.ParseMessage(r.Message)
		h, err := rules.ParseHeader(subject)
		if err != nil {
			plan.Ignored++
			continue
		}
		ref := ""
		if !pullRequestRef.MatchString(h.Subject) {
			ref = shortID(r.ID)
		}
		commits = append(commits, release.Commit{Header: h, Ref: ref})
		subjects = append(subjects, subject)
	}
	bump, err := release.Next(last, commits, rules)
	if err != nil {
		return plan, err
	}
	plan.Version, plan.Tag, plan.Impact = bump.To.String(), bump.To.Tag(), bump.Impact.String()
	for _, c := range bump.Decisive {
		plan.Decisive = append(plan.Decisive, ReleaseCommit{Ref: c.Ref, Header: headerOf(c, commits, subjects)})
	}
	notes, err := fragmentEntries(ctx, ws)
	if err != nil {
		return plan, err
	}
	plan.Source = "fragments"
	if notes.Len() == 0 {
		notes, plan.Source = release.EntriesFromCommits(commits, rules), "commits"
	}
	plan.Notes = notes.Render()
	return plan, nil
}

// headerOf is the header of c as its commit wrote it; subjects[i] is the
// subject of commits[i].
func headerOf(c release.Commit, commits []release.Commit, subjects []string) string {
	for i, o := range commits {
		if o.Ref == c.Ref && o.Header.Subject == c.Header.Subject {
			return subjects[i]
		}
	}
	return c.Header.Subject
}

// fragmentEntries reads the fragments of changelog.d/ in HEAD (README.md is
// not one).
func fragmentEntries(ctx context.Context, ws Workspace) (release.Entries, error) {
	files, err := ws.Git.FilesAt(ctx, "HEAD", release.FragmentDir)
	if err != nil {
		return nil, err
	}
	all := release.Entries{}
	for _, f := range files {
		if path.Ext(f) != ".md" || path.Base(f) == "README.md" {
			continue
		}
		content, err := ws.Git.ReadFileAt(ctx, "HEAD", f, fragmentReadLimit)
		if err != nil {
			return nil, err
		}
		e, err := release.ParseEntries(string(content), f)
		if err != nil {
			return nil, err
		}
		all = all.Merge(e)
	}
	return all, nil
}

// shortID is the abbreviated form of a commit ID.
func shortID(id string) string { return id[:min(7, len(id))] }
