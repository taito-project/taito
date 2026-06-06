package ociref

import "testing"

func FuzzTagFromReference(f *testing.F) {
	for _, seed := range []string{
		"ghcr.io/org/name:v1.0.0",
		"ghcr.io/org/name",
		"ghcr.io/org/name@sha256:abc123",
		"localhost:5000/my/image:tag",
		"v1.0.0",
		"",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, ref string) {
		// Must never panic; parsing is best-effort for display/update logic.
		_ = TagFromReference(ref)
	})
}
