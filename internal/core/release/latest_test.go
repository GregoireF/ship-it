// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

package release

import "testing"

func TestLatest(t *testing.T) {
	cases := []struct {
		name string
		tags []string
		want string
	}{
		{"none", nil, ""},
		{"no release tag", []string{"latest", "1.2.3", "vnext", "deploy-7"}, ""},
		{"highest, not newest", []string{"v0.10.0", "v0.9.3", "v0.2.0"}, "v0.10.0"},
		{"pre-release before its release", []string{"v1.0.0-rc.2", "v1.0.0", "v1.0.0-rc.10"}, "v1.0.0"},
		{"pre-release after the last release", []string{"v0.9.0", "v1.0.0-rc.1"}, "v1.0.0-rc.1"},
		{"numeric pre-release identifiers", []string{"v1.0.0-rc.2", "v1.0.0-rc.10"}, "v1.0.0-rc.10"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v, tag := Latest(c.tags)
			if tag != c.want {
				t.Fatalf("Latest(%q) = %q, want %q", c.tags, tag, c.want)
			}
			if (v == nil) != (c.want == "") || (v != nil && v.Tag() != c.want) {
				t.Errorf("Latest(%q) version = %v, tag %q", c.tags, v, tag)
			}
		})
	}
}
