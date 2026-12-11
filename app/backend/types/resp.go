/*
 * Copyright 2025 Bronya0 <tangssst@163.com>.
 * Author Github: https://github.com/Bronya0
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package types

type Tag struct {
	Name    string `json:"name"`
	TagName string `json:"tag_name"`
	Body    string `json:"body"`
}
type Config struct {
	Width    int       `json:"width"`
	Height   int       `json:"height"`
	Language string    `json:"language"`
	Theme    string    `json:"theme"`
	Connects []Connect `json:"connects"`
}

// ConfigUpdate must contain exactly one section. A non-nil empty Connects
// slice explicitly clears the connection list; nil leaves it untouched.
type ConfigUpdate struct {
	Preferences *Preferences `json:"preferences,omitempty"`
	Connects    []Connect    `json:"connects"`
}

type Preferences struct {
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Language string `json:"language"`
	Theme    string `json:"theme"`
}

type ConnectResp struct {
	ConnectionID string `json:"connectionId"`
	Err          string `json:"err"`
}

type SnapshotRepositoryTarget struct {
	ConnectionID string `json:"connectionId"`
	Repository   string `json:"repository"`
}

type SnapshotRepositoryFailure struct {
	Repository string `json:"repository"`
	Reason     string `json:"reason"`
}

type SnapshotListResp struct {
	Results  []any                       `json:"results"`
	Failures []SnapshotRepositoryFailure `json:"failures"`
	Err      string                      `json:"err"`
}

type IndexTemplateCreateRequest struct {
	ConnectionID string `json:"connectionId"`
	IndexName    string `json:"indexName"`
	TemplateName string `json:"templateName"`
	Shards       *int   `json:"shards"`
	Replicas     *int   `json:"replicas"`
}

type DocumentTarget struct {
	ConnectionID string `json:"connectionId"`
	Index        string `json:"index"`
	ID           string `json:"id"`
	Routing      string `json:"routing"`
}

type DocumentVersion struct {
	SeqNo       string `json:"seqNo"`
	PrimaryTerm string `json:"primaryTerm"`
}

type DocumentDetail struct {
	JSON    string           `json:"json"`
	Source  string           `json:"source"`
	Version *DocumentVersion `json:"version"`
}

type History struct {
	Time   int    `json:"timestamp"`
	Method string `json:"method"`
	Path   string `json:"path"`
	DSL    string `json:"dsl"`
}
type ResultsResp struct {
	Results []any  `json:"results"`
	Err     string `json:"err"`
}
type ResultResp struct {
	Result any    `json:"result"`
	Err    string `json:"err"`
}
type Connect struct {
	Id            int    `json:"id"`
	Name          string `json:"name"`
	Host          string `json:"host"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	UseSSL        bool   `json:"useSSL"`
	SkipSSLVerify bool   `json:"skipSSLVerify"`
	CACert        string `json:"caCert"`
	// 空字符串与 basic 相同。只认小写的 basic、kerberos。
	AuthType   string `json:"authType" yaml:"authType"`
	Principal  string `json:"principal" yaml:"principal"`
	KeytabPath string `json:"keytabPath" yaml:"keytabPath"`
	Krb5Config string `json:"krb5Config" yaml:"krb5Config"`
}
type H map[string]any
