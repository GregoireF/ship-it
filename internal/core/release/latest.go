// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Grégoire Favreau

package release

import (
	"strings"

	"github.com/GregoireF/ship-it/internal/core/convention"
)

// Latest returns the last release among tags: the highest version, by
// Semantic Versioning precedence, of the tags named "v" and a version
// (v1.2.3, v1.0.0-rc.1). Other tags are ignored. It returns nil and "" when
// no tag is a release.
func Latest(tags []string) (*convention.Version, string) {
	var best *convention.Version
	tag := ""
	for _, t := range tags {
		if !strings.HasPrefix(t, "v") {
			continue
		}
		v, err := convention.ParseVersion(t)
		if err != nil {
			continue
		}
		if best == nil || convention.Compare(v, *best) > 0 {
			best, tag = &v, t
		}
	}
	return best, tag
}
