package service

import (
	"app/backend/types"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSnapshotListKeepsPartialResultsAndNamesFailures(t *testing.T) {
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.EscapedPath() {
		case "/_snapshot":
			fmt.Fprint(w, `{"offline":{},"backup%61":{},"partial":{},"malformed":{}}`)
		case "/_snapshot/backup%2561/_all":
			fmt.Fprint(w, `{"snapshots":[{"snapshot":"day-1","state":"success"}]}`)
		case "/_snapshot/offline/_all":
			http.Error(w, "repository unavailable", http.StatusServiceUnavailable)
		case "/_snapshot/malformed/_all":
			fmt.Fprint(w, `{}`)
		case "/_snapshot/partial/_all":
			fmt.Fprint(w, `{"snapshots":[{"snapshot":"day-2","state":"SUCCESS"}],"failures":{"partial":{"reason":"some snapshots cannot be read"}}}`)
		default:
			t.Errorf("unexpected path %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	res := es.GetSnapshots()
	if res.Err != "" || len(res.Results) != 2 || len(res.Failures) != 3 {
		t.Fatalf("unexpected snapshot results: %+v", res)
	}
	for i, name := range []string{"backup%61", "partial"} {
		if item, ok := res.Results[i].(types.H); !ok || item["repository"] != name || item["state"] != "SUCCESS" {
			t.Errorf("invalid snapshot for %q: %+v", name, res.Results[i])
		}
	}
	for i, want := range []struct{ repo, reason string }{
		{"malformed", "snapshots"}, {"offline", "repository unavailable"}, {"partial", "some snapshots cannot be read"},
	} {
		failure := res.Failures[i]
		if failure.Repository != want.repo || !strings.Contains(failure.Reason, want.reason) {
			t.Errorf("unexpected failure: %+v", failure)
		}
	}
}

func TestSnapshotListLimitsRepositoryConcurrency(t *testing.T) {
	repositories := make(map[string]struct{})
	for i := 0; i < snapshotRepositoryConcurrency*3; i++ {
		repositories[fmt.Sprintf("backup-%02d", i)] = struct{}{}
	}
	var inflight, peak, requests atomic.Int32
	es := testES(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_snapshot" {
			_ = json.NewEncoder(w).Encode(repositories)
			return
		}
		requests.Add(1)
		current := inflight.Add(1)
		defer inflight.Add(-1)
		for old := peak.Load(); current > old; old = peak.Load() {
			if peak.CompareAndSwap(old, current) {
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
		fmt.Fprint(w, `{"snapshots":[]}`)
	})
	res := es.GetSnapshots()
	if res.Err != "" || len(res.Failures) != 0 || res.Results == nil || len(res.Results) != 0 {
		t.Fatalf("valid empty repositories were not recognized: %+v", res)
	}
	if n := requests.Load(); n != int32(len(repositories)) {
		t.Errorf("got %d repository requests, want %d", n, len(repositories))
	}
	if n := peak.Load(); n > snapshotRepositoryConcurrency {
		t.Errorf("made %d concurrent requests; limit is %d", n, snapshotRepositoryConcurrency)
	}
}
