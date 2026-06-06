package update

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/taito-project/taito/internal/httputil"
)

type githubRewriteTransport struct {
	base    string
	wrapped http.RoundTripper
}

func (t *githubRewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host == "api.github.com" {
		req = req.Clone(req.Context())
		req.URL.Scheme = "http"
		req.URL.Host = t.base[len("http://"):]
	}
	if t.wrapped == nil {
		return http.DefaultTransport.RoundTrip(req)
	}
	return t.wrapped.RoundTrip(req)
}

func withGitHubTestServer(t *testing.T, mux *http.ServeMux, fn func()) {
	t.Helper()

	server := httptest.NewServer(mux)
	defer server.Close()

	orig := httputil.Client
	httputil.Client = &http.Client{
		Transport: &githubRewriteTransport{base: server.URL, wrapped: http.DefaultTransport},
		Timeout:   orig.Timeout,
	}
	defer func() { httputil.Client = orig }()

	fn()
}

func TestCheckGitHubSemverUpdate(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/tags", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]gitHubTag{
			{Name: "v2.0.0", Commit: struct{ SHA string `json:"sha"` }{SHA: "aaa1111"}},
			{Name: "v1.0.0", Commit: struct{ SHA string `json:"sha"` }{SHA: "bbb2222"}},
		})
	})

	withGitHubTestServer(t, mux, func() {
		result, err := CheckGitHub("o", "r", "v1.0.0")
		if err != nil {
			t.Fatalf("CheckGitHub: %v", err)
		}
		if !result.HasUpdate {
			t.Error("expected update from v1.0.0 to v2.0.0")
		}
		if result.LatestVersion != "v2.0.0" {
			t.Errorf("LatestVersion = %q, want v2.0.0", result.LatestVersion)
		}
	})
}

func TestCheckGitHubSemverUpToDate(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/tags", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]gitHubTag{
			{Name: "v2.0.0", Commit: struct{ SHA string `json:"sha"` }{SHA: "aaa1111"}},
		})
	})

	withGitHubTestServer(t, mux, func() {
		result, err := CheckGitHub("o", "r", "v2.0.0")
		if err != nil {
			t.Fatalf("CheckGitHub: %v", err)
		}
		if result.HasUpdate {
			t.Error("expected no update when already on latest semver")
		}
	})
}

func TestCheckGitHubSHAOnLatestTagCommit(t *testing.T) {
	const fullSHA = "deadbeef1234567890abcdef1234567890abcdef"
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/tags", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]gitHubTag{
			{Name: "v1.0.0", Commit: struct{ SHA string `json:"sha"` }{SHA: fullSHA}},
		})
	})

	withGitHubTestServer(t, mux, func() {
		result, err := CheckGitHub("o", "r", "deadbee")
		if err != nil {
			t.Fatalf("CheckGitHub: %v", err)
		}
		if result.HasUpdate {
			t.Error("expected no update when SHA matches latest semver tag commit")
		}
		if result.LatestVersion != "v1.0.0" {
			t.Errorf("LatestVersion = %q, want v1.0.0", result.LatestVersion)
		}
	})
}

func TestCheckGitHubSHABehindLatestTag(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/tags", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]gitHubTag{
			{Name: "v2.0.0", Commit: struct{ SHA string `json:"sha"` }{SHA: "aaa1111111111111111111111111111111111111"}},
			{Name: "v1.0.0", Commit: struct{ SHA string `json:"sha"` }{SHA: "bbb2222222222222222222222222222222222222"}},
		})
	})

	withGitHubTestServer(t, mux, func() {
		result, err := CheckGitHub("o", "r", "bbb2222")
		if err != nil {
			t.Fatalf("CheckGitHub: %v", err)
		}
		if !result.HasUpdate {
			t.Error("expected update when SHA is behind latest semver tag")
		}
		if result.LatestVersion != "v2.0.0" {
			t.Errorf("LatestVersion = %q, want v2.0.0", result.LatestVersion)
		}
	})
}

func TestCheckGitHubNoTagsUsesLatestCommit(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/tags", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]gitHubTag{})
	})
	mux.HandleFunc("/repos/o/r/commits", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]struct {
			SHA string `json:"sha"`
		}{{SHA: "cafebab1234567890cafebab1234567890cafebab"}})
	})

	withGitHubTestServer(t, mux, func() {
		result, err := CheckGitHub("o", "r", "deadbee")
		if err != nil {
			t.Fatalf("CheckGitHub: %v", err)
		}
		if !result.HasUpdate {
			t.Error("expected update when SHA differs from latest commit")
		}
		if result.LatestVersion != "cafebab" {
			t.Errorf("LatestVersion = %q, want cafebab", result.LatestVersion)
		}
	})
}

func TestCheckGitHubRepositoryNotFound(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/missing/tags", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	withGitHubTestServer(t, mux, func() {
		_, err := CheckGitHub("o", "missing", "v1.0.0")
		if err == nil {
			t.Fatal("expected error for missing repository")
		}
	})
}

func TestTagCommitSHA(t *testing.T) {
	tags := []gitHubTag{
		{Name: "v1.0.0", Commit: struct{ SHA string `json:"sha"` }{SHA: "abc"}},
	}
	if got := tagCommitSHA(tags, "v1.0.0"); got != "abc" {
		t.Errorf("tagCommitSHA = %q, want abc", got)
	}
	if got := tagCommitSHA(tags, "missing"); got != "" {
		t.Errorf("tagCommitSHA missing = %q, want empty", got)
	}
}
