package service

import (
	"app/backend/types"
	"encoding/pem"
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

func TestConnectionProbeRejectsUnexpected200AndKeepsActiveCluster(t *testing.T) {
	var healthCalls atomic.Int32
	valid := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/gateway"+HealthApi {
			t.Errorf("unexpected probe path %s", r.URL)
		}
		healthCalls.Add(1)
		fmt.Fprint(w, `{"cluster_name":"logs","status":"red"}`)
	}))
	defer valid.Close()
	es := NewESService()
	t.Cleanup(func() { releaseESConnection(es.active.Load()) })
	active := es.SetConnect("", valid.URL+"/gateway", "", "", "", false, false, "", "", "", "")
	if active.Err != "" || active.ConnectionID == "" {
		t.Fatalf("valid but unhealthy cluster was rejected: %+v", active)
	}
	if n := healthCalls.Load(); n != 1 {
		t.Errorf("opening the connection issued %d probes, want 1", n)
	}
	for _, body := range []string{`<html>Proxy login</html>`, `{}`, `{"cluster_name":"logs","status":"login"}`} {
		other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, body)
		}))
		if err := es.TestClient(other.URL, "", "", "", false, false, "", "", "", ""); err == "" {
			t.Errorf("test accepted %q as cluster health", body)
		}
		res := es.SetConnect("", other.URL, "", "", "", false, false, "", "", "", "")
		other.Close()
		if res.Err == "" || es.active.Load().id != active.ConnectionID {
			t.Errorf("invalid probe replaced active connection: %+v", res)
		}
	}
}

func TestConnectionRejectsInvalidCAAndTrustsConfiguredCertificate(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"cluster_name":"secure-cluster","status":"green"}`)
	}))
	defer server.Close()
	es := NewESService()
	if err := es.TestClient(server.URL, "", "", "invalid-ca", true, true, "", "", "", ""); !strings.Contains(err, "CA") {
		t.Errorf("invalid CA was not rejected: %q", err)
	}
	caCert := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}))
	if err := es.TestClient(server.URL, "", "", caCert, true, false, "", "", "", ""); err != "" {
		t.Fatalf("a valid user-supplied CA did not verify the server: %s", err)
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
			if res := installTestConnection(es, destination.URL, "destination", "other"); res.Err != "" {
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
	current := installTestConnection(es, source.URL, "source", "secret")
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
	if res := installTestConnection(es, server.URL, "", ""); res.Err != "" {
		t.Fatal(res.Err)
	}
	if result := es.BulkImport("test", "[\n  {\"id\":9007199254740993}\n]"); result.Err != "" {
		t.Fatal(result.Err)
	}
}
