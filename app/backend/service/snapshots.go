package service

import (
	"app/backend/types"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
)

const snapshotRepositoryConcurrency = 4

// GetSnapshots keeps usable results even when some repositories cannot be read.
func (es *ESService) GetSnapshots() *types.SnapshotListResp {
	conn := es.active.Load()
	if conn == nil {
		return &types.SnapshotListResp{Err: noConnectionError}
	}
	resp, err := conn.client.R().Get(conn.host + "/_snapshot")
	if err != nil {
		return &types.SnapshotListResp{Err: err.Error()}
	}
	if resp.StatusCode() != http.StatusOK {
		return &types.SnapshotListResp{Err: responseError(resp)}
	}
	var repositories map[string]map[string]json.RawMessage
	if err := json.Unmarshal(resp.Body(), &repositories); err != nil || repositories == nil {
		return &types.SnapshotListResp{Err: "快照仓库列表响应不是有效的 JSON 对象"}
	}

	names := make([]string, 0, len(repositories))
	for name := range repositories {
		names = append(names, name)
	}
	sort.Strings(names)
	type repositoryResult struct {
		items []any
		err   error
	}
	byRepository := make([]repositoryResult, len(names))
	permits := make(chan struct{}, snapshotRepositoryConcurrency)
	var wg sync.WaitGroup
	for i, name := range names {
		permits <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-permits }()
			byRepository[i].items, byRepository[i].err = conn.listRepositorySnapshots(name)
		}()
	}
	wg.Wait()

	result := &types.SnapshotListResp{Results: []any{}, Failures: []types.SnapshotRepositoryFailure{}}
	for i, repo := range byRepository {
		result.Results = append(result.Results, repo.items...)
		if repo.err != nil {
			result.Failures = append(result.Failures, types.SnapshotRepositoryFailure{Repository: names[i], Reason: repo.err.Error()})
		}
	}
	return result
}

func (conn *esConnection) listRepositorySnapshots(repo string) ([]any, error) {
	resp, err := conn.client.R().Get(conn.host + "/_snapshot/" + url.PathEscape(repo) + "/_all")
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, errors.New(responseError(resp))
	}
	var result struct {
		Snapshots []struct {
			Name      string   `json:"snapshot"`
			State     string   `json:"state"`
			StartTime string   `json:"start_time"`
			EndTime   string   `json:"end_time"`
			Indices   []string `json:"indices"`
			Shards    struct {
				Total      *int `json:"total"`
				Successful *int `json:"successful"`
			} `json:"shards"`
		} `json:"snapshots"`
		Failures  map[string]json.RawMessage `json:"failures"`
		Next      string                     `json:"next"`
		Remaining int                        `json:"remaining"`
	}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("解析快照响应失败: %w", err)
	}
	if result.Snapshots == nil {
		return nil, errors.New("响应缺少 snapshots 数组")
	}
	items := make([]any, 0, len(result.Snapshots))
	var partialErr error
	for _, snap := range result.Snapshots {
		if snap.Name == "" {
			partialErr = errors.New("部分条目缺少快照名称")
			continue
		}
		items = append(items, types.H{
			"snapshot": snap.Name, "repository": repo, "state": strings.ToUpper(snap.State),
			"start_time": snap.StartTime, "end_time": snap.EndTime, "indices": snap.Indices,
			"total_shards": snap.Shards.Total, "successful_shards": snap.Shards.Successful,
		})
	}
	if len(result.Failures) != 0 {
		failure, _ := json.Marshal(result.Failures)
		partialErr = fmt.Errorf("仓库返回读取错误: %s", failure)
	} else if result.Next != "" || result.Remaining > 0 {
		partialErr = errors.New("仓库仅返回了部分结果")
	}
	return items, partialErr
}
