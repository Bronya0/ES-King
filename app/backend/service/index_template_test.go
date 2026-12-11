package service

import (
	"app/backend/types"
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestCreateIndexFromTemplateUsesResolvedComponentsAndOverrides(t *testing.T) {
	var simulated, created atomic.Int32
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.EscapedPath() {
		case "GET /_index_template/metrics%25":
			fmt.Fprint(w, `{"index_templates":[{"name":"metrics%","index_template":{"composed_of":["base"],"template":{}}}]}`)
		case "POST /_index_template/_simulate/metrics%25":
			simulated.Add(1)
			fmt.Fprint(w, `{"template":{"settings":{"index":{"number_of_shards":"4","number_of_replicas":"1","refresh_interval":"30s"},"index.number_of_replicas":"1"},"mappings":{"properties":{"count":{"type":"long"}}},"aliases":{"metrics-read":{"filter":{"term":{"counter":9007199254740993}}}}}}`)
		case "PUT /copy-metrics":
			created.Add(1)
			var body indexTemplateConfig
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("invalid create request: %v", err)
			}
			if string(body.Settings["index"]) != `{"number_of_shards":"4","refresh_interval":"30s"}` || string(body.Settings["index.number_of_replicas"]) != "0" {
				t.Errorf("wrong inherited settings or overrides: %s / %s", body.Settings["index"], body.Settings["index.number_of_replicas"])
			}
			if string(body.Mappings["properties"]) != `{"count":{"type":"long"}}` || string(body.Aliases["metrics-read"]) != `{"filter":{"term":{"counter":9007199254740993}}}` {
				t.Errorf("resolved mapping or alias missing: %+v", body)
			}
			fmt.Fprint(w, `{"acknowledged":true}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	zero := 0
	res := es.CreateIndexFromTemplate(types.IndexTemplateCreateRequest{
		ConnectionID: es.active.Load().id, IndexName: "copy-metrics", TemplateName: "metrics%", Replicas: &zero,
	})
	if res.Err != "" || simulated.Load() != 1 || created.Load() != 1 {
		t.Fatalf("unexpected template creation: %+v, simulated=%d, created=%d", res, simulated.Load(), created.Load())
	}
}

func TestCreateIndexFromLegacyTemplatePreservesAliases(t *testing.T) {
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /_index_template/legacy":
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error":{"type":"invalid_index_name_exception"}}`)
		case "GET /_template/legacy":
			fmt.Fprint(w, `{"legacy":{"settings":{"index.number_of_shards":"2"},"aliases":{"read-logs":{}}}}`)
		case "PUT /logs":
			var body indexTemplateConfig
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || string(body.Aliases["read-logs"]) != "{}" || string(body.Settings["index.number_of_shards"]) != `"2"` {
				t.Errorf("legacy settings or aliases missing: %+v, %v", body, err)
			}
			fmt.Fprint(w, `{"acknowledged":true}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	if res := es.CreateIndexFromTemplate(types.IndexTemplateCreateRequest{ConnectionID: es.active.Load().id, IndexName: "logs", TemplateName: "legacy"}); res.Err != "" {
		t.Fatal(res.Err)
	}
}

func TestCreateIndexFromTemplateRejectsUnresolvedTemplate(t *testing.T) {
	for _, tc := range []struct{ name, template string }{
		{"no match", `{"index_templates":[{"name":"other","index_template":{"template":{}}}]}`},
		{"data stream", `{"index_templates":[{"name":"logs","index_template":{"data_stream":{}}}]}`},
		{"missing simulation", `{"index_templates":[{"name":"logs","index_template":{"composed_of":["component"]}}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			es := testES(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "GET /_index_template/logs":
					fmt.Fprint(w, tc.template)
				case "POST /_index_template/_simulate/logs":
					fmt.Fprint(w, `{}`)
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			if res := es.CreateIndexFromTemplate(types.IndexTemplateCreateRequest{ConnectionID: es.active.Load().id, IndexName: "target", TemplateName: "logs"}); res.Err == "" {
				t.Fatal("reported success for unresolved index template")
			}
		})
	}
}
