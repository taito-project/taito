package update

import "testing"

func FuzzParseSemver(f *testing.F) {
	for _, seed := range []string{
		"v1.0.0",
		"1.2.3",
		"1.2.3-alpha.1",
		"",
		"not-a-version",
		"v1.2",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, s string) {
		sv, ok := ParseSemver(s)
		if !ok {
			return
		}
		if sv.Major < 0 || sv.Minor < 0 || sv.Patch < 0 {
			t.Fatalf("ParseSemver(%q) returned negative component: %+v", s, sv)
		}
		if sv.Original == "" {
			t.Fatalf("ParseSemver(%q) ok but Original is empty", s)
		}
	})
}
