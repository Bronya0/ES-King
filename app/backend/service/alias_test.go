package service

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
)

// 别名请求带多个索引时必须逐个转义、用字面逗号拼接。
// 整体转义会把逗号变成 %2C，中间层不还原就会查不到索引。
func TestGetIndexAliasesKeepsLiteralCommaBetweenIndexes(t *testing.T) {
	var requests atomic.Int32
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}
		if got, want := r.URL.EscapedPath(), "/logs%2561,metrics/_alias"; got != want {
			t.Errorf("unexpected path: got %q want %q", got, want)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"logs%61":{"aliases":{"a1":{}}},"metrics":{"aliases":{}}}`)
	})

	res := es.GetIndexAliases([]string{"logs%61", "metrics", "logs%61"})
	if res.Err != "" {
		t.Fatal(res.Err)
	}
	if n := requests.Load(); n != 1 {
		t.Fatalf("expected one request, got %d", n)
	}
	alias, ok := res.Result.(map[string]any)
	if !ok {
		t.Fatalf("unexpected result type: %T", res.Result)
	}
	if alias["logs%61"] != "a1" {
		t.Fatalf("unexpected aliases: %v", alias)
	}
}

// 空列表不拼出 //_alias 这种地址，直接返回空结果。
func TestGetIndexAliasesEmptySelectionSkipsRequest(t *testing.T) {
	var requests atomic.Int32
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		fmt.Fprint(w, `{}`)
	})

	res := es.GetIndexAliases(nil)
	if res.Err != "" {
		t.Fatal(res.Err)
	}
	if n := requests.Load(); n != 0 {
		t.Fatalf("empty selection caused %d requests", n)
	}
}
