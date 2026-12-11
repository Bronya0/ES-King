package service

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestDeleteIndexesStaysOnConfirmedCluster(t *testing.T) {
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("old deletion reached new cluster: %s %s", r.Method, r.URL)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer destination.Close()
	var requests atomic.Int32
	es := NewESService()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodDelete || r.URL.EscapedPath() != "/logs%2561,metrics" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		if res := installTestConnection(es, destination.URL, "", ""); res.Err != "" {
			t.Error(res.Err)
		}
		fmt.Fprint(w, `{"acknowledged":true}`)
	}))
	defer source.Close()
	t.Cleanup(func() { releaseESConnection(es.active.Load()) })
	conn := installTestConnection(es, source.URL, "", "")
	if conn.Err != "" {
		t.Fatal(conn.Err)
	}
	if res := es.DeleteIndexes(conn.ConnectionID, []string{"logs%61", "metrics", "logs%61"}); res.Err != "" {
		t.Fatal(res.Err)
	}
	if res := es.DeleteIndexes(conn.ConnectionID, []string{"metrics"}); res.Err == "" {
		t.Fatal("accepted deletion from stale cluster")
	}
	if n := requests.Load(); n != 1 {
		t.Fatalf("expected one request to original cluster, got %d", n)
	}
}

func TestDeleteIndexesRequiresConcreteNamesAndAcknowledgement(t *testing.T) {
	var requests atomic.Int32
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		fmt.Fprint(w, `{"acknowledged":false}`)
	})
	connectionID := es.active.Load().id
	for _, names := range [][]string{nil, {"valid", "logs*"}, {"_all"}, {"a,b"}, {""}} {
		if res := es.DeleteIndexes(connectionID, names); res.Err == "" {
			t.Errorf("accepted non-concrete selection: %v", names)
		}
	}
	if n := requests.Load(); n != 0 {
		t.Fatalf("invalid targets caused %d requests", n)
	}
	if res := es.DeleteIndexes(connectionID, []string{"logs"}); res.Err == "" {
		t.Fatal("reported success without acknowledgement")
	}
}
