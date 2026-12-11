package service

import (
	"app/backend/types"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDocumentEditPreservesSourceAndUsesRoutingAndRevision(t *testing.T) {
	const number = "9007199254740993"
	const edited = `{"counter":` + number + `,"note":"edited"}`
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/backing%25index/_doc/id%2Fpart" || r.URL.Query().Get("routing") != "tenant&2" {
			t.Errorf("incorrect document target: %s %s", r.Method, r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			fmt.Fprintf(w, `{"found":true,"_seq_no":%s,"_primary_term":2,"_source":{"counter":%s}}`, number, number)
		case http.MethodPut:
			if r.URL.Query().Get("if_seq_no") != number || r.URL.Query().Get("if_primary_term") != "2" {
				t.Errorf("missing exact version: %s", r.URL)
			}
			if body, err := io.ReadAll(r.Body); err != nil || string(body) != edited {
				t.Errorf("body = %s, err = %v", body, err)
			}
			fmt.Fprint(w, `{"result":"updated"}`)
		case http.MethodDelete:
			fmt.Fprint(w, `{"result":"deleted"}`)
		default:
			t.Errorf("unexpected method %s", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	target := types.DocumentTarget{ConnectionID: es.active.Load().id, Index: "backing%index", ID: "id/part", Routing: "tenant&2"}
	resp := es.GetDoc(target)
	result, ok := resp.Result.(types.DocumentDetail)
	if resp.Err != "" || !ok || !strings.Contains(result.Source, `"counter": `+number) || !strings.Contains(result.JSON, `"_seq_no": `+number) {
		t.Fatalf("unexpected document response: %+v", resp)
	}
	if result.Version == nil || result.Version.SeqNo != number || result.Version.PrimaryTerm != "2" {
		t.Fatalf("unexpected version: %+v", result.Version)
	}
	if res := es.UpdateDoc(target, *result.Version, edited); res.Err != "" {
		t.Fatal(res.Err)
	}
	if res := es.DeleteDoc(target); res.Err != "" {
		t.Fatal(res.Err)
	}
}

func TestDocumentMutationRejectsStaleConnectionAndInvalidInput(t *testing.T) {
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("invalid request reached cluster: %s %s", r.Method, r.URL)
		w.WriteHeader(http.StatusBadRequest)
	})
	target := types.DocumentTarget{ConnectionID: "old-connection", Index: "logs", ID: "1"}
	version := types.DocumentVersion{SeqNo: "0", PrimaryTerm: "1"}
	for _, res := range []*types.ResultResp{
		es.GetDoc(target),
		es.UpdateDoc(target, version, `{}`),
		es.DeleteDoc(target),
		es.DeleteByQuery(target.ConnectionID, "logs", `{"match_all":{}}`),
	} {
		if res.Err == "" {
			t.Fatal("accepted a stale document operation")
		}
	}
	target.ConnectionID = es.active.Load().id
	if res := es.UpdateDoc(target, types.DocumentVersion{}, `{}`); res.Err == "" {
		t.Fatal("accepted a write without a version")
	}
	if res := es.UpdateDoc(target, version, `[]`); res.Err == "" {
		t.Fatal("accepted a non-object document")
	}
	target.Index = "logs*"
	if res := es.DeleteDoc(target); res.Err == "" {
		t.Fatal("accepted a non-concrete target")
	}
}

func TestDocumentUpdateReportsVersionConflict(t *testing.T) {
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		fmt.Fprint(w, `{"error":"version_conflict_engine_exception"}`)
	})
	target := types.DocumentTarget{ConnectionID: es.active.Load().id, Index: "logs", ID: "1"}
	version := types.DocumentVersion{SeqNo: "0", PrimaryTerm: "1"}
	if res := es.UpdateDoc(target, version, `{}`); !strings.Contains(res.Err, "version_conflict_engine_exception") {
		t.Fatalf("version conflict was not reported: %+v", res)
	}
}
