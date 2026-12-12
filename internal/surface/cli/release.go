// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/GregoireF/ship-it/internal/app"
	"github.com/GregoireF/ship-it/internal/i18n"
)

// release runs `ship release plan [--json]`: the next release of HEAD, its
// version, the commits that decide it and its notes. It changes nothing.
func (r runner) release(args []string) int {
	if r.groupHelp("release", args) {
		return ExitOK
	}
	if len(args) == 0 || args[0] != "plan" {
		r.status(i18n.Render(r.lang, "cli.error.unknown_command", map[string]string{"command": strings.TrimSpace("release " + firstOf(args))}))
		return ExitUsage
	}
	fs, asJSON := r.flags("release plan")
	if code, ok := r.parse(fs, args[1:]); !ok {
		return code
	}
	plan, err := app.PlanRelease(r.ctx, r.deps)
	if err != nil {
		return r.fail(err)
	}
	if *asJSON {
		return r.writeJSON(plan)
	}
	out := r.streams.Out
	params := map[string]string{"tag": plan.Tag, "last": plan.Last, "impact": plan.Impact, "count": strconv.Itoa(plan.Commits)}
	if plan.Last == "" {
		fmt.Fprintln(out, i18n.Render(r.lang, "cli.release.first", params))
	} else {
		fmt.Fprintln(out, i18n.Render(r.lang, "cli.release.next", params))
	}
	if plan.Since != plan.Last {
		fmt.Fprintln(out, i18n.Render(r.lang, "cli.release.since", map[string]string{"since": plan.Since, "last": plan.Last}))
	}
	if plan.Ignored > 0 {
		fmt.Fprintln(out, i18n.Render(r.lang, "cli.release.ignored", map[string]string{"count": strconv.Itoa(plan.Ignored)}))
	}
	fmt.Fprintf(out, "\n%s\n", i18n.Render(r.lang, "cli.release.decided_by", nil))
	for _, c := range plan.Decisive {
		ref := c.Ref
		if ref == "" {
			ref = "-"
		}
		fmt.Fprintf(out, "  %-8s %s\n", ref, c.Header)
	}
	fmt.Fprintf(out, "\n%s\n\n%s\n", i18n.Render(r.lang, "cli.release.notes_"+plan.Source, nil), plan.Notes)
	return ExitOK
}
