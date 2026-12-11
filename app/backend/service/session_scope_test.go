package service

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDisconnectRetiresOnlyMatchingSession(t *testing.T) {
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL)
	})
	previous := es.active.Load()
	current := installTestConnection(es, previous.host, "", "")
	if current.Err != "" {
		t.Fatal(current.Err)
	}
	es.Disconnect(previous.id)
	if _, err := es.connectionForID(current.ConnectionID); err != nil {
		t.Fatalf("stale disconnect retired the newer connection: %v", err)
	}
	es.Disconnect(current.ConnectionID)
	es.Disconnect(current.ConnectionID)
	if _, err := es.connectionForID(current.ConnectionID); err == nil || err.Error() != noConnectionError {
		t.Fatalf("expected no active connection, got %v", err)
	}
}

func TestTemplateAndSettingsOperationsRejectRetiredSession(t *testing.T) {
	var requests atomic.Int32
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})
	previous := es.active.Load()
	if current := installTestConnection(es, previous.host, "", ""); current.Err != "" {
		t.Fatal(current.Err)
	}
	const template = `{"index_patterns":["logs-*"]}`
	for operation, result := range map[string]string{
		"list index templates":     es.GetIndexTemplates(previous.id).Err,
		"list component templates": es.GetComponentTemplates(previous.id).Err,
		"create template":          es.CreateIndexTemplate(previous.id, "logs", template).Err,
		"delete template":          es.DeleteIndexTemplate(previous.id, "logs").Err,
		"read settings":            es.GetIndexSettings(previous.id, "logs-2026").Err,
		"write settings":           es.UpdateIndexSettings(previous.id, "logs-2026", `{"index.number_of_replicas":0}`).Err,
	} {
		if !strings.Contains(result, "已切换") {
			t.Errorf("%s: want stale-connection error, got %q", operation, result)
		}
	}
	if requests.Load() != 0 {
		t.Fatalf("stale operations made %d HTTP requests", requests.Load())
	}
}

func TestIndexSettingsTransfersOnlyRequestedChanges(t *testing.T) {
	var requests atomic.Int32
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.EscapedPath() != "/logs%25/_settings" {
			t.Errorf("unexpected settings URL: %s", r.URL.EscapedPath())
		}
		switch r.Method {
		case http.MethodGet:
			fmt.Fprint(w, `{"logs%":{"settings":{"index":{"number_of_shards":"2","number_of_replicas":"1","uuid":"read-only"}}}}`)
		case http.MethodPut:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}
			switch string(body) {
			case `{"index.number_of_replicas":0}`:
				fmt.Fprint(w, `{"acknowledged":true}`)
			case `{"index.refresh_interval":null}`:
				fmt.Fprint(w, `{"acknowledged":false}`)
			default:
				t.Errorf("unexpected settings patch: %s", body)
				w.WriteHeader(http.StatusBadRequest)
			}
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	})
	id := es.active.Load().id
	for _, body := range []string{"null", "{}", "[]", `"text"`} {
		if res := es.UpdateIndexSettings(id, "logs%", body); res.Err == "" {
			t.Errorf("accepted invalid settings patch %q", body)
		}
	}
	if res := es.GetIndexSettings(id, "logs%"); res.Err != "" || res.Result == nil {
		t.Fatalf("could not load settings: %+v", res)
	}
	if res := es.UpdateIndexSettings(id, "logs%", `{"index.number_of_replicas":0}`); res.Err != "" {
		t.Fatalf("could not apply replica change: %s", res.Err)
	}
	if res := es.UpdateIndexSettings(id, "logs%", `{"index.refresh_interval":null}`); res.Err == "" {
		t.Fatal("reported success for unacknowledged settings update")
	}
	if count := requests.Load(); count != 3 {
		t.Fatalf("expected 3 settings requests, got %d", count)
	}
}
