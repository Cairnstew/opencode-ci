package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Cairnstew/opencode-ci/internal/github"
)

type fakeComments struct {
	mu       sync.Mutex
	comments []github.Comment
	labels   []string
	nextID   int64
}

func (f *fakeComments) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/comments"):
			_ = json.NewEncoder(w).Encode(f.comments)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/comments"):
			var payload struct {
				Body string `json:"body"`
			}
			_ = json.NewDecoder(r.Body).Decode(&payload)
			f.nextID++
			c := github.Comment{ID: f.nextID, Body: payload.Body}
			f.comments = append(f.comments, c)
			w.WriteHeader(201)
			_ = json.NewEncoder(w).Encode(c)
		case r.Method == http.MethodPatch && strings.Contains(r.URL.Path, "/comments/"):
			var payload struct {
				Body string `json:"body"`
			}
			_ = json.NewDecoder(r.Body).Decode(&payload)
			f.comments[0].Body = payload.Body
			_ = json.NewEncoder(w).Encode(f.comments[0])
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/labels"):
			var payload struct {
				Labels []string `json:"labels"`
			}
			_ = json.NewDecoder(r.Body).Decode(&payload)
			f.labels = append(f.labels, payload.Labels...)
			w.WriteHeader(200)
			_ = json.NewEncoder(w).Encode([]github.Label{})
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/labels/"):
			w.WriteHeader(404)
		default:
			t.Logf("unhandled %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}
}

func TestUpstreamFileProposeEndToEnd(t *testing.T) {
	f := &fakeComments{}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()
	t.Setenv("OPENCODE_CI_GITHUB_API", srv.URL)
	t.Setenv("GH_TOKEN", "test-token")
	t.Setenv("GITHUB_REPOSITORY", "o/src")
	t.Setenv("GITHUB_EVENT_PATH", "")

	dir := t.TempDir()
	spec := filepath.Join(dir, "upstream.json")
	body := `{"version":1,"links":[{
	  "key":"upstream-feature",
	  "repo":"someone/else",
	  "kind":"feature",
	  "severity":"minor",
	  "title":"Add a useful upstream feature",
	  "summary":"This would unblock the downstream project.",
	  "evidence":["src/x.go:10"]
	}]}`
	if err := os.WriteFile(spec, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := Run([]string{"upstream", "file", "--spec", spec, "--issue", "1", "--mode", "propose"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "proposed=1") {
		t.Fatalf("unexpected output: %s", out.String())
	}
	if len(f.comments) != 1 || !strings.Contains(f.comments[0].Body, "<!-- opencode-upstream-links -->") || !strings.Contains(f.comments[0].Body, "Add a useful upstream feature") {
		t.Fatalf("tracking comment missing: %+v", f.comments)
	}
	if len(f.labels) == 0 || f.labels[0] != "upstream:proposal" {
		t.Fatalf("proposal label missing: %v", f.labels)
	}
}

func TestUpstreamFileMissingSpecIsNoOp(t *testing.T) {
	t.Setenv("GITHUB_REPOSITORY", "o/src")
	var out, errb bytes.Buffer
	code := Run([]string{"upstream", "file", "--spec", filepath.Join(t.TempDir(), "absent.json"), "--issue", "1"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "no findings") {
		t.Fatalf("unexpected output: %s", out.String())
	}
}
