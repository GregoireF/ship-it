// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

package release

import (
	"testing"

	"github.com/GregoireF/ship-it/internal/core/convention"
	"github.com/GregoireF/ship-it/internal/core/fault"
)

func commits(t *testing.T, headers ...string) []Commit {
	t.Helper()
	out := make([]Commit, 0, len(headers))
	for i, h := range headers {
		parsed, err := convention.ParseHeader(h)
		if err != nil {
			t.Fatalf("%q: %v", h, err)
		}
		out = append(out, Commit{Header: parsed, Ref: "#" + string(rune('1'+i))})
	}
	return out
}

func version(t *testing.T, s string) *convention.Version {
	t.Helper()
	v, err := convention.ParseVersion(s)
	if err != nil {
		t.Fatal(err)
	}
	return &v
}

func TestNext(t *testing.T) {
	cases := []struct {
		name, last string
		headers    []string
		want       string
		impact     convention.ReleaseImpact
		decisive   int
	}{
		{"fix", "v1.2.3", []string{"docs: a", "fix: b"}, "1.2.4", convention.PatchRelease, 1},
		{"feature wins", "v1.2.3", []string{"fix: a", "✨ feat(cli): b", "feat: c"}, "1.3.0", convention.MinorRelease, 2},
		{"breaking", "v1.2.3", []string{"feat: a", "fix!: b"}, "2.0.0", convention.MajorRelease, 1},
		{"breaking before 1.0", "v0.4.1", []string{"feat!: a"}, "0.5.0", convention.MajorRelease, 1},
		{"first release", "", []string{"feat: a"}, "0.1.0", convention.MinorRelease, 1},
		{"after a pre-release", "v1.0.0-rc.2", []string{"fix: a"}, "1.0.0", convention.PatchRelease, 1},
		{"security", "v1.0.0", []string{"security: a"}, "1.0.1", convention.PatchRelease, 1},
	}
	for _, tc := range cases {
		var last *convention.Version
		if tc.last != "" {
			last = version(t, tc.last)
		}
		b, err := Next(last, commits(t, tc.headers...), convention.Rules{})
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if b.To.String() != tc.want || b.Impact != tc.impact || len(b.Decisive) != tc.decisive || b.From != last {
			t.Errorf("%s: %s (%s, %d decisive), want %s (%s, %d)", tc.name, b.To, b.Impact, len(b.Decisive), tc.want, tc.impact, tc.decisive)
		}
	}
}

func TestNextWithNothingToRelease(t *testing.T) {
	only := commits(t, "docs: a", "test: b", "ci: c")
	if _, err := Next(version(t, "v1.0.0"), only, convention.Rules{}); !isCode(err, fault.NothingToRelease) {
		t.Errorf("since v1.0.0: %v", err)
	}
	if _, err := Next(nil, nil, convention.Rules{}); !isCode(err, fault.NothingToRelease) {
		t.Errorf("first release without commits: %v", err)
	}
}

func TestEntriesFromCommits(t *testing.T) {
	got := EntriesFromCommits(commits(t,
		"✨ feat(cli): add ship release",
		"fix: keep the tag",
		"docs: explain releases",
		"perf: faster parsing",
		"feat!: drop the old flag",
		"security: pin the toolchain",
	), convention.Rules{})
	want := "### Added\n\n- `cli`: add ship release (#1)\n\n" +
		"### Changed\n\n- faster parsing (#4)\n- **Breaking:** drop the old flag (#5)\n\n" +
		"### Fixed\n\n- keep the tag (#2)\n\n" +
		"### Security\n\n- pin the toolchain (#6)"
	if got.Render() != want {
		t.Errorf("entries:\n%s\nwant:\n%s", got.Render(), want)
	}
}
