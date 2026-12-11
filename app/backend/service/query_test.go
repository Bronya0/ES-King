package service

import (
	"app/backend/types"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testES(t *testing.T, handler http.HandlerFunc) *ESService {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	es := NewESService()
	if res := installTestConnection(es, server.URL, "", ""); res.Err != "" {
		t.Fatal(res.Err)
	}
	t.Cleanup(func() { releaseESConnection(es.active.Load()) })
	return es
}

// API fixtures serve only the endpoints under test. Connection probing has its own tests.
func installTestConnection(es *ESService, host, username, password string) types.ConnectResp {
	conn, err := buildESConnection(host, username, password, "", false, false, clusterOperationTimeout, "", "", "", "", false)
	if err != nil {
		return types.ConnectResp{Err: err.Error()}
	}
	return es.publishConnection(conn)
}

func TestQueryDSLPreservesIntegers(t *testing.T) {
	const clause = `{"term":{"id":9007199254740993}}`
	query := `{"query":` + clause + `}`
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query  json.RawMessage `json:"query"`
			Source struct {
				Query json.RawMessage `json:"query"`
			} `json:"source"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("could not decode %s: %v", r.URL, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		got := body.Query
		if r.URL.Path == "/_reindex" {
			got = body.Source.Query
		}
		if string(got) != clause {
			t.Errorf("%s sent query %s, want %s", r.URL, got, clause)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"hits":{"hits":[]}}`)
	})

	for _, operation := range []struct {
		name string
		call func() *types.ResultResp
	}{
		{"search", func() *types.ResultResp { return es.SearchDocs("index", query, 10, 20) }},
		{"delete by query", func() *types.ResultResp { return es.DeleteByQuery(es.active.Load().id, "index", query) }},
		{"reindex", func() *types.ResultResp { return es.Reindex("index", "new-index", clause) }},
		{"export", func() *types.ResultResp {
			return es.DownloadESIndex("index", query, filepath.Join(t.TempDir(), "backup.json"))
		}},
	} {
		if res := operation.call(); res.Err != "" {
			t.Errorf("%s: %s", operation.name, res.Err)
		}
	}
}

func TestInvalidQueryDSLNeverReachesCluster(t *testing.T) {
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("invalid query reached %s", r.URL)
		w.WriteHeader(http.StatusBadRequest)
	})
	backup := filepath.Join(t.TempDir(), "backup.json")
	for _, query := range []string{`null`, `[]`, `42`, `"term"`, `{}`, `{"query":null}`, `{"query":[]}`, `{"query":{}}`, `{"query":`} {
		for _, res := range []*types.ResultResp{
			es.SearchDocs("index", query, 0, 10),
			es.DeleteByQuery(es.active.Load().id, "index", query),
			es.Reindex("index", "new-index", query),
			es.DownloadESIndex("index", query, backup),
		} {
			if res.Err == "" {
				t.Errorf("invalid query accepted: %q", query)
			}
		}
	}
	if res := es.DeleteByQuery(es.active.Load().id, "index", " \n\t "); res.Err == "" {
		t.Fatal("delete by query accepted a blank query")
	}
	if _, err := os.Stat(backup); !os.IsNotExist(err) {
		t.Fatalf("invalid query created an export: %v", err)
	}
}

func TestIndexAndDocumentPathsPreserveLiteralNames(t *testing.T) {
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		want := "/logs%2561"
		if r.Method == http.MethodGet {
			want += "/_doc/id%2Fpart%23tag"
		}
		if r.URL.EscapedPath() != want || r.URL.RawQuery != "" {
			t.Errorf("%s got path %s, want %s", r.Method, r.URL, want)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"found":true,"acknowledged":true}`)
	})
	if res := es.GetDoc(types.DocumentTarget{ConnectionID: es.active.Load().id, Index: "logs%61", ID: "id/part#tag"}); res.Err != "" {
		t.Fatal(res.Err)
	}
	if res := es.DeleteIndexes(es.active.Load().id, []string{"logs%61"}); res.Err != "" {
		t.Fatal(res.Err)
	}
}

func TestExportRejectsIncompleteScrollPage(t *testing.T) {
	for _, tc := range []struct {
		name string
		flag string
	}{
		{"timeout", `"timed_out":true`},
		{"failed shards", `"_shards":{"failed":1}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cleared := make(chan string, 1)
			es := testES(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodPost && r.URL.Path == "/index/_search":
					fmt.Fprint(w, `{"_scroll_id":"first","hits":{"hits":[{"_source":{"id":1}}]}}`)
				case r.Method == http.MethodPost && r.URL.Path == "/_search/scroll":
					fmt.Fprintf(w, `{"_scroll_id":"latest",%s,"hits":{"hits":[]}}`, tc.flag)
				case r.Method == http.MethodDelete && r.URL.Path == "/_search/scroll":
					var body struct {
						ScrollID []string `json:"scroll_id"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Errorf("invalid clear scroll body: %v", err)
					}
					cleared <- strings.Join(body.ScrollID, ",")
					fmt.Fprint(w, `{}`)
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL)
					w.WriteHeader(http.StatusNotFound)
				}
			})
			path := filepath.Join(t.TempDir(), "backup.json")
			const previous = `[{"id":42}]`
			if err := os.WriteFile(path, []byte(previous), 0600); err != nil {
				t.Fatal(err)
			}
			if res := es.DownloadESIndex("index", "", path); res.Err == "" {
				t.Error("reported success for an incomplete backup")
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != previous {
				t.Errorf("existing backup changed: %s, %v", got, err)
			}
			select {
			case id := <-cleared:
				if id != "latest" {
					t.Errorf("cleared scroll %q, want latest", id)
				}
			default:
				t.Error("failed export did not clear its scroll")
			}
		})
	}
}
