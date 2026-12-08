package service

import (
	"app/backend/types"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestConnectionErrorsAndTLS(t *testing.T) {
	var calls atomic.Int32
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer plain.Close()
	es := NewESService()
	if err := es.TestClient(plain.URL, "", "", "", false, false, "", "", "", ""); !strings.Contains(err, "HTTP 401") {
		t.Fatalf("empty 401 reported as %q", err)
	}
	if err := es.TestClient(plain.URL, "", "", "", true, false, "", "", "", ""); err == "" {
		t.Fatal("test accepted SSL with an HTTP address")
	}
	if res := es.SetConnect("", plain.URL, "", "", "", true, false, "", "", "", ""); res.Err == "" || es.active.Load() != nil {
		t.Fatal("switch accepted SSL with an HTTP address")
	}
	tls := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL+HealthApi, http.StatusFound)
	}))
	defer tls.Close()
	if err := es.TestClient(tls.URL, "", "", "", true, true, "", "", "", ""); err == "" {
		t.Fatal("test allowed HTTPS to downgrade to HTTP")
	}
	if calls.Load() != 1 {
		t.Fatalf("unexpected HTTP calls: %d", calls.Load())
	}
}

func TestExportPinsConnectionAndRestoreRejectsOldTarget(t *testing.T) {
	es := NewESService()
	var destinationRequests, clears atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		destinationRequests.Add(1)
		http.Error(w, "unexpected request to destination", http.StatusBadRequest)
	}))
	defer destination.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if username, password, ok := r.BasicAuth(); !ok || username != "source" || password != "secret" {
			t.Error("export did not use the source client's credentials")
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/test-index/_search" && r.Method == http.MethodPost:
			if res := es.SetConnect("", destination.URL, "destination", "other", "", false, false, "", "", "", ""); res.Err != "" {
				t.Error(res.Err)
			}
			fmt.Fprint(w, `{"_scroll_id":"abc","hits":{"total":1,"hits":[{"_source":{"id":9007199254740993}}]}}`)
		case r.URL.Path == "/_search/scroll" && r.Method == http.MethodPost:
			fmt.Fprint(w, `{"hits":{"hits":[]}}`)
		case r.URL.Path == "/_search/scroll" && r.Method == http.MethodDelete:
			clears.Add(1)
			fmt.Fprint(w, `{}`)
		default:
			t.Errorf("unexpected source request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer source.Close()
	current := es.SetConnect("", source.URL, "source", "secret", "", false, false, "", "", "", "")
	if current.Err != "" {
		t.Fatal(current.Err)
	}
	path := filepath.Join(t.TempDir(), "result.json")
	if result := es.DownloadESIndex("test-index", "", path); result.Err != "" {
		t.Fatal(result.Err)
	}
	contents, err := os.ReadFile(path)
	if err != nil || string(contents) != `[{"id":9007199254740993}]` || clears.Load() != 1 {
		t.Fatalf("unexpected export: %q, %v, clears=%d", contents, err, clears.Load())
	}
	target := types.SnapshotRepositoryTarget{ConnectionID: current.ConnectionID, Repository: "repo"}
	if result := es.RestoreSnapshot(target, "snap", "", "", "", false); result.Err == "" {
		t.Fatal("restored a snapshot from a stale connection")
	}
	if destinationRequests.Load() != 0 {
		t.Fatal("a source operation reached the destination cluster")
	}
}

func TestBulkImportPreservesLargeInteger(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		want := "{\"index\":{\"_index\":\"test\"}}\n{\"id\":9007199254740993}\n"
		if err != nil || r.URL.Path != "/_bulk" || string(body) != want {
			t.Errorf("request = %s %q, err = %v", r.URL.Path, body, err)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"errors":false,"items":[{"index":{"status":201}}]}`)
	}))
	defer server.Close()
	es := NewESService()
	if res := es.SetConnect("", server.URL, "", "", "", false, false, "", "", "", ""); res.Err != "" {
		t.Fatal(res.Err)
	}
	if result := es.BulkImport("test", "[\n  {\"id\":9007199254740993}\n]"); result.Err != "" {
		t.Fatal(result.Err)
	}
}
