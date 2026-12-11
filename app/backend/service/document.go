package service

import (
	"app/backend/types"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-resty/resty/v2"
)

func (es *ESService) documentRequest(target types.DocumentTarget) (*resty.Request, string, error) {
	conn, err := es.connectionForID(target.ConnectionID)
	if err != nil {
		return nil, "", err
	}
	if !isConcreteIndexName(target.Index) || target.ID == "" {
		return nil, "", errors.New("请选择一个具体的索引和文档")
	}
	req := conn.client.R()
	if target.Routing != "" {
		req.SetQueryParam("routing", target.Routing)
	}
	return req, conn.indexURL(target.Index) + "/_doc/" + url.PathEscape(target.ID), nil
}

// GetDoc sends JSON text across the JS bridge so that document values and
// version tokens aren't rounded before the user can view or edit them.
func (es *ESService) GetDoc(target types.DocumentTarget) *types.ResultResp {
	req, path, err := es.documentRequest(target)
	if err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	resp, err := req.Get(path)
	if err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	if resp.StatusCode() != http.StatusOK {
		return &types.ResultResp{Err: responseError(resp)}
	}
	var doc struct {
		Found       bool            `json:"found"`
		Source      json.RawMessage `json:"_source"`
		SeqNo       json.Number     `json:"_seq_no"`
		PrimaryTerm json.Number     `json:"_primary_term"`
	}
	if err := json.Unmarshal(resp.Body(), &doc); err != nil {
		return &types.ResultResp{Err: "解析文档响应失败: " + err.Error()}
	}
	if !doc.Found {
		return &types.ResultResp{Err: "未找到该文档"}
	}
	var formatted bytes.Buffer
	if err := json.Indent(&formatted, bytes.TrimSpace(resp.Body()), "", "  "); err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	result := types.DocumentDetail{JSON: formatted.String()}
	if source := bytes.TrimSpace(doc.Source); len(source) > 0 && source[0] == '{' {
		formatted.Reset()
		if err := json.Indent(&formatted, source, "", "  "); err != nil {
			return &types.ResultResp{Err: err.Error()}
		}
		result.Source = formatted.String()
	}
	version := types.DocumentVersion{SeqNo: doc.SeqNo.String(), PrimaryTerm: doc.PrimaryTerm.String()}
	if validDocumentVersion(version) {
		result.Version = &version
	}
	return &types.ResultResp{Result: result}
}

func validDocumentVersion(version types.DocumentVersion) bool {
	seqNo, seqErr := strconv.ParseInt(version.SeqNo, 10, 64)
	primaryTerm, termErr := strconv.ParseInt(version.PrimaryTerm, 10, 64)
	return seqErr == nil && termErr == nil && seqNo >= 0 && primaryTerm > 0
}

// UpdateDoc only replaces the revision originally opened in the editor. It
// must not recreate a deleted document or replace somebody else's edits.
func (es *ESService) UpdateDoc(target types.DocumentTarget, version types.DocumentVersion, doc string) *types.ResultResp {
	req, path, err := es.documentRequest(target)
	if err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	if !validDocumentVersion(version) {
		return &types.ResultResp{Err: "缺少有效的文档版本，请重新打开文档"}
	}
	if !strings.HasPrefix(strings.TrimSpace(doc), "{") || !json.Valid([]byte(doc)) {
		return &types.ResultResp{Err: "文档内容必须是 JSON 对象"}
	}
	var result map[string]any
	resp, err := req.SetQueryParam("if_seq_no", version.SeqNo).
		SetQueryParam("if_primary_term", version.PrimaryTerm).
		SetBody(doc).SetResult(&result).Put(path)
	if err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	if resp.StatusCode() == http.StatusConflict {
		return &types.ResultResp{Err: fmt.Sprintf("文档已变更或删除，请重新打开后编辑: %s", responseError(resp))}
	}
	if resp.StatusCode() != http.StatusOK {
		return &types.ResultResp{Err: responseError(resp)}
	}
	return &types.ResultResp{Result: result}
}

func (es *ESService) DeleteDoc(target types.DocumentTarget) *types.ResultResp {
	req, path, err := es.documentRequest(target)
	if err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	var result map[string]any
	resp, err := req.SetResult(&result).Delete(path)
	if err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	if resp.StatusCode() != http.StatusOK {
		return &types.ResultResp{Err: responseError(resp)}
	}
	return &types.ResultResp{Result: result}
}
