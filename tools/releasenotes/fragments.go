// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

package main

import (
	"os"
	"path/filepath"
	"sort"

	"github.com/GregoireF/ship-it/internal/core/release"
)

// FragmentDir holds one changelog fragment per pull request (#148); the
// format and the assembly live in internal/core/release.
const FragmentDir = release.FragmentDir

// unreleasedNote stays under [Unreleased] once its entries are dated.
const unreleasedNote = "Entries wait in [changelog.d](changelog.d/) until the release: `go run ./tools/releasenotes -pending` shows them."

// readFragments reads every fragment of dir, by file name, and returns
// their entries and the files read (README.md is not a fragment).
func readFragments(dir string) (release.Entries, []string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	all := release.Entries{}
	var read []string
	for _, f := range files {
		if filepath.Base(f) == "README.md" {
			continue
		}
		content, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, err
		}
		e, err := release.ParseEntries(string(content), filepath.ToSlash(f))
		if err != nil {
			return nil, nil, err
		}
		all = all.Merge(e)
		read = append(read, f)
	}
	return all, read, nil
}

// pending is what the next release says: the entries still written under
// [Unreleased], then the fragments.
func pending(changelog string, fragments release.Entries) (string, error) {
	written, err := release.Unreleased(changelog)
	if err != nil {
		return "", err
	}
	return written.Merge(fragments).Render(), nil
}
