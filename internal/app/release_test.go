// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/GregoireF/ship-it/internal/core/fault"
	"github.com/GregoireF/ship-it/internal/ports"
	"github.com/GregoireF/ship-it/internal/testkit"
)

func releaseGit(tags []string, files map[string]string, messages ...string) testkit.FakeGit {
	git := testkit.HealthyRepository("main")
	git.TagNames = tags
	git.Files = files
	for i, m := range messages {
		git.Range = append(git.Range, ports.CommitRecord{ID: strings.Repeat(string(rune('a'+i)), 40), Message: m})
	}
	return git
}

func TestPlanReleaseFromCommits(t *testing.T) {
	asked := ""
	git := releaseGit([]string{"v0.3.1", "v0.3.0", "nightly"}, nil,
		"🐛 fix(cli): keep the exit code (#12)",
		"✨ feat(release): plan the next release",
		"Merge branch 'x'",
		"📝 docs: explain releases")
	git.RangeAsked = &asked
	plan, err := PlanRelease(context.Background(), Workspace{Git: git})
	if err != nil {
		t.Fatal(err)
	}
	if asked != "v0.3.1..HEAD" {
		t.Errorf("range = %q", asked)
	}
	if plan.Last != "v0.3.1" || plan.Tag != "v0.4.0" || plan.Impact != "minor" || plan.Commits != 4 || plan.Ignored != 1 {
		t.Fatalf("plan = %+v", plan)
	}
	if len(plan.Decisive) != 1 || plan.Decisive[0].Ref != "bbbbbbb" || plan.Decisive[0].Header != "✨ feat(release): plan the next release" {
		t.Errorf("decisive = %+v", plan.Decisive)
	}
	want := "### Added\n\n- `release`: plan the next release (bbbbbbb)\n\n### Fixed\n\n- `cli`: keep the exit code (#12)"
	if plan.Source != "commits" || plan.Notes != want {
		t.Errorf("notes from %s:\n%s\nwant:\n%s", plan.Source, plan.Notes, want)
	}
}

func TestPlanReleasePrefersFragments(t *testing.T) {
	files := map[string]string{
		"changelog.d/README.md":       "How to write a fragment.\n",
		"changelog.d/release-plan.md": "### Added\n\n- `ship release plan` shows the next release.\n",
	}
	plan, err := PlanRelease(context.Background(), Workspace{Git: releaseGit(nil, files, "✨ feat: add release plan")})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Last != "" || plan.Tag != "v0.1.0" || plan.Source != "fragments" ||
		plan.Notes != "### Added\n\n- `ship release plan` shows the next release." {
		t.Fatalf("plan = %+v", plan)
	}
}

func TestPlanReleaseAfterAMaintenanceRelease(t *testing.T) {
	asked := ""
	git := releaseGit([]string{"v0.1.0", "v0.1.1", "v0.1.2"}, nil, "🐛 fix: one more")
	git.ReachableTags = []string{"v0.1.0"}
	git.RangeAsked = &asked
	plan, err := PlanRelease(context.Background(), Workspace{Git: git})
	if err != nil {
		t.Fatal(err)
	}
	if asked != "v0.1.0..HEAD" || plan.Last != "v0.1.2" || plan.Since != "v0.1.0" || plan.Tag != "v0.1.3" {
		t.Fatalf("range %q, plan = %+v", asked, plan)
	}
}

func TestPlanReleaseNothingToRelease(t *testing.T) {
	_, err := PlanRelease(context.Background(), Workspace{Git: releaseGit([]string{"v1.2.0"}, nil, "📝 docs: typo")})
	if !errors.Is(err, &fault.Fault{Code: fault.NothingToRelease}) {
		t.Fatalf("error = %v", err)
	}
}
