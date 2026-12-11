package service

import (
	"app/backend/types"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type indexTemplateConfig struct {
	Settings map[string]json.RawMessage `json:"settings,omitempty"`
	Mappings map[string]json.RawMessage `json:"mappings,omitempty"`
	Aliases  map[string]json.RawMessage `json:"aliases,omitempty"`
}

func (es *ESService) CreateIndexFromTemplate(input types.IndexTemplateCreateRequest) *types.ResultResp {
	conn, err := es.connectionForID(input.ConnectionID)
	if err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	if !isConcreteIndexName(input.IndexName) || strings.TrimSpace(input.TemplateName) == "" {
		return &types.ResultResp{Err: "请输入具体的索引名和模板名"}
	}
	if input.Shards != nil && *input.Shards < 1 || input.Replicas != nil && *input.Replicas < 0 {
		return &types.ResultResp{Err: "主分片数至少为 1，副本数不能小于 0"}
	}
	config, err := conn.loadIndexTemplateConfig(input.TemplateName)
	if err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	if err := config.overrideShardSettings(input.Shards, input.Replicas); err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	resp, err := conn.client.R().SetBody(config).Put(conn.indexURL(input.IndexName))
	if err != nil {
		return &types.ResultResp{Err: err.Error()}
	}
	if resp.StatusCode() != http.StatusOK {
		return &types.ResultResp{Err: responseError(resp)}
	}
	var result struct {
		Acknowledged bool `json:"acknowledged"`
	}
	if err := json.Unmarshal(resp.Body(), &result); err != nil || !result.Acknowledged {
		return &types.ResultResp{Err: "集群未确认索引已创建，请刷新索引列表核对结果"}
	}
	return &types.ResultResp{Result: types.H{"acknowledged": true}}
}

func (conn *esConnection) loadIndexTemplateConfig(name string) (*indexTemplateConfig, error) {
	suffix := "/" + url.PathEscape(name)
	templateAPI := conn.host + "/_index_template"
	resp, err := conn.client.R().Get(templateAPI + suffix)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() != http.StatusOK {
		body := string(resp.Body())
		unsupported := (resp.StatusCode() == http.StatusBadRequest || resp.StatusCode() == http.StatusNotFound) &&
			(strings.Contains(body, "invalid_index_name_exception") || strings.Contains(body, "no handler found for uri"))
		if unsupported {
			return conn.loadLegacyTemplateConfig(name, suffix)
		}
		return nil, errors.New(responseError(resp))
	}
	var result struct {
		Templates []struct {
			Name          string `json:"name"`
			IndexTemplate *struct {
				Template   indexTemplateConfig `json:"template"`
				ComposedOf []string            `json:"composed_of"`
				DataStream json.RawMessage     `json:"data_stream"`
			} `json:"index_template"`
		} `json:"index_templates"`
	}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("解析索引模板失败: %w", err)
	}
	for _, entry := range result.Templates {
		if entry.Name != name || entry.IndexTemplate == nil {
			continue
		}
		template := entry.IndexTemplate
		if len(template.DataStream) != 0 && string(template.DataStream) != "null" {
			return nil, errors.New("数据流模板不能用于手动创建普通索引")
		}
		if len(template.ComposedOf) == 0 {
			return &template.Template, nil
		}
		// Let Elasticsearch merge components in the same order as automatic index creation.
		resolved, err := conn.client.R().Post(templateAPI + "/_simulate" + suffix)
		if err != nil {
			return nil, err
		}
		if resolved.StatusCode() != http.StatusOK {
			return nil, fmt.Errorf("解析组件模板失败: %s", responseError(resolved))
		}
		var simulation struct {
			Template *indexTemplateConfig `json:"template"`
		}
		if err := json.Unmarshal(resolved.Body(), &simulation); err != nil || simulation.Template == nil {
			return nil, errors.New("模拟响应缺少合并后的模板配置")
		}
		return simulation.Template, nil
	}
	return nil, fmt.Errorf("响应未包含选中的索引模板 %q", name)
}

func (conn *esConnection) loadLegacyTemplateConfig(name, suffix string) (*indexTemplateConfig, error) {
	resp, err := conn.client.R().Get(conn.host + "/_template" + suffix)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, errors.New(responseError(resp))
	}
	var templates map[string]*indexTemplateConfig
	if err := json.Unmarshal(resp.Body(), &templates); err != nil {
		return nil, fmt.Errorf("解析旧版索引模板失败: %w", err)
	}
	if config := templates[name]; config != nil {
		return config, nil
	}
	return nil, fmt.Errorf("响应未包含选中的索引模板 %q", name)
}

func (config *indexTemplateConfig) overrideShardSettings(shards, replicas *int) error {
	if shards == nil && replicas == nil {
		return nil
	}
	if config.Settings == nil {
		config.Settings = make(map[string]json.RawMessage)
	}
	var nested map[string]json.RawMessage
	if raw, ok := config.Settings["index"]; ok {
		if err := json.Unmarshal(raw, &nested); err != nil {
			return fmt.Errorf("无法覆盖模板 index 设置: %w", err)
		}
	}
	for name, value := range map[string]*int{"number_of_shards": shards, "number_of_replicas": replicas} {
		if value != nil {
			// Avoid two values for the same setting in flat and nested representations.
			delete(nested, name)
			delete(config.Settings, name)
			config.Settings["index."+name] = json.RawMessage(strconv.Itoa(*value))
		}
	}
	if len(nested) == 0 {
		delete(config.Settings, "index")
	} else {
		raw, err := json.Marshal(nested)
		if err != nil {
			return err
		}
		config.Settings["index"] = raw
	}
	return nil
}
