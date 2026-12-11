package service

import (
	"app/backend/types"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestBulkImportRejectsUnconfirmedResults(t *testing.T) {
	for _, tc := range []struct {
		name, contentType, body string
	}{
		{"proxy HTML", "text/html", "<html>Sign in</html>"},
		{"missing items", "application/json", `{"errors":false}`},
		{"short response", "application/json", `{"errors":false,"items":[{"index":{"status":201}}]}`},
		{"missing item status", "application/json", `{"errors":false,"items":[{"index":{}},{"index":{"status":201}}]}`},
		{"inconsistent flag", "application/json", `{"errors":true,"items":[{"index":{"status":201}},{"index":{"status":201}}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			es := testES(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				fmt.Fprint(w, tc.body)
			})
			if res := es.BulkImport("logs", `[{"id":1},{"id":2}]`); res.Err == "" {
				t.Fatalf("reported success for unconfirmed writes: %v", res.Result)
			}
		})
	}
}

func TestBulkImportReportsActualFailures(t *testing.T) {
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"errors":true,"items":[{"index":{"status":201}},{"index":{"status":400,"error":{"type":"mapper_parsing_exception"}}},{"index":{"status":429}}]}`)
	})
	res := es.BulkImport("logs", `[{"id":1},{"id":2},{"id":3}]`)
	summary, ok := res.Result.(types.H)
	if res.Err != "" || !ok || summary["total"] != 3 || summary["success"] != 1 || summary["failed"] != 2 {
		t.Fatalf("incorrect bulk result: %+v", res)
	}
	if first, ok := summary["first_error"].(string); !ok || !strings.Contains(first, "mapper_parsing_exception") {
		t.Fatalf("incorrect first failure: %v", summary["first_error"])
	}
}
