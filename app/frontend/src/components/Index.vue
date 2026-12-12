<!--
  - Copyright 2025 Bronya0 <tangssst@163.com>.
  - Author Github: https://github.com/Bronya0
  -
  - Licensed under the Apache License, Version 2.0 (the "License");
  - you may not use this file except in compliance with the License.
  - You may obtain a copy of the License at
  -
  -     https://www.apache.org/licenses/LICENSE-2.0
  -
  - Unless required by applicable law or agreed to in writing, software
  - distributed under the License is distributed on an "AS IS" BASIS,
  - WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  - See the License for the specific language governing permissions and
  - limitations under the License.
  -->

<template>
  <n-flex vertical>

    <n-flex align="center">
      <h2>{{ t('index.title') }}</h2>
      <n-text>{{ t('index.total', { count: data.length }) }}</n-text>
    </n-flex>
    <n-flex align="center">
      <n-input v-model:value="search_text" autosize :placeholder="t('index.fuzzySearch')" style="min-width: 20%"
               @keydown.enter="search"/>

      <n-button :render-icon="renderIcon(SearchFilled)" @click="search"></n-button>
      <n-button :render-icon="renderIcon(AddFilled)" :disabled="!activeConnectionId" @click="openCreateIndex">{{ t('index.addIndex') }}</n-button>
      <n-button :render-icon="renderIcon(DriveFileMoveTwotone)" @click="downloadAllDataCsv">{{ t('common.exportCsv') }}</n-button>
      <n-button :render-icon="renderIcon(AnnouncementOutlined)" @click="queryAlias">{{ t('index.readAlias') }}</n-button>
      <n-button :loading="downloadIndexConfig.loading" :render-icon="renderIcon(DriveFileMoveTwotone)"
                @click="downloadIndexConfig.show = true">
        {{ t('index.indexBackup') }}
      </n-button>

    </n-flex>

    <n-spin :show="tableBusy" :description="t('app.connecting')">
      <n-data-table
          ref="tableRef"
          v-model:checked-row-keys="selectedRowKeys"
          :bordered="false"
          :columns="refColumns(columns)"
          :data="data"
          :pagination="pagination"
          :row-key="rowKey"
          size="small"
          striped
      />
    </n-spin>
    <n-flex align="center">
      <n-dropdown :options="bulkOptions" @select="confirmBatchDelete">
        <n-button :disabled="!selectedRowKeys.length || tableBusy">{{ t('index.batchAction') }}</n-button>
      </n-dropdown>
      <n-text> {{ t('index.selectedRows', { count: selectedRowKeys.length }) }}</n-text>
    </n-flex>

    <n-drawer v-model:show="downloadIndexConfig.show" style="width: 38.2%">
      <n-drawer-content style="text-align: left;" :title="t('index.indexBackup')">
        <n-flex vertical>
          <n-p>{{ t('index.backupDesc') }}</n-p>
          {{ t('index.backupIndexName') }}
          <n-input v-model:value="downloadIndexConfig.indexName"/>
          {{ t('index.backupDsl') }}
          <n-input v-model:value="downloadIndexConfig.dsl" style="min-height: 300px; max-height: 800px;"
                   type="textarea"/>
          {{ t('index.backupCode') }}
          <n-input v-model:value="downloadIndexConfig.code"/>
          <n-flex align="center">
            <n-button @click="downloadIndexConfig.show = false">{{ t('common.cancel') }}</n-button>
            <n-button :loading="downloadIndexConfig.loading" type="primary" @click="downloadIndex">{{ t('common.startDownload') }}</n-button>
          </n-flex>
          {{ downloadIndexConfig.msg }}
        </n-flex>
      </n-drawer-content>
    </n-drawer>


    <n-drawer v-model:show="drawerVisible" style="width: 38.2%">
      <n-drawer-content :title="drawer_title" style="text-align: left;">
        <n-code :code="json_data" language="json" show-line-numbers word-wrap style="text-align: left;"/>
      </n-drawer-content>
    </n-drawer>

    <n-drawer v-model:show="CreateIndexDrawerVisible" :mask-closable="!addIndexLoading" style="width: 38.2%">
      <n-drawer-content style="text-align: left;" :title="t('index.createIndex')">
        <n-form
            ref="formRef"
            :model="indexConfig"
            :rules="{
              name: {required: true, message: t('index.validateName'), trigger: 'blur'},
              numberOfShards: {required: true, type: 'number', message: t('index.validateShards'), trigger: 'blur'},
              numberOfReplicas: {required: true, type: 'number', message: t('index.validateReplicas'), trigger: 'blur'},
            }"
            label-placement="top"
            style="text-align: left;"
        >
          <n-form-item :label="t('index.fromTemplate')" path="template">
            <n-select v-model:value="indexConfig.template" :options="templateOptions" :loading="templateLoading" clearable
                      :placeholder="t('index.templateOptional')"/>
          </n-form-item>
          <n-form-item :label="t('index.indexName')" path="name">
            <n-input v-model:value="indexConfig.name"/>
          </n-form-item>
          <template v-if="indexConfig.template">
            <n-p depth="3">{{ t('index.templateOverrides') }}</n-p>
            <n-form-item :label="t('index.primaryShards')">
              <n-input-number v-model:value="templateOverrides.shards" :min="1" :precision="0" clearable
                              :placeholder="t('index.inheritFromTemplate')"/>
            </n-form-item>
            <n-form-item :label="t('index.replicas')">
              <n-input-number v-model:value="templateOverrides.replicas" :min="0" :precision="0" clearable
                              :placeholder="t('index.inheritFromTemplate')"/>
            </n-form-item>
          </template>
          <template v-else>
            <n-form-item :label="t('index.primaryShards')" path="numberOfShards">
              <n-input-number v-model:value="indexConfig.numberOfShards" :min="1" :precision="0"/>
            </n-form-item>
            <n-form-item :label="t('index.replicas')" path="numberOfReplicas">
              <n-input-number v-model:value="indexConfig.numberOfReplicas" :min="0" :precision="0"/>
            </n-form-item>
            <n-p>{{ t('index.mapping') }}</n-p>
            <n-form-item path="mapping">
              <n-input v-model:value="indexConfig.mapping" :placeholder='JSON.stringify({"properties":{"created_at":{"type":"date","format":"yyyy-MM-dd HH:mm:ss"}}}, null, 2)' style="min-height: 300px; max-height: 800px;"
                        type="textarea"/>
            </n-form-item>
          </template>
        </n-form>
        <template #footer>
          <n-space justify="end">
            <n-button :disabled="addIndexLoading" @click="CreateIndexDrawerVisible = false">{{ t('common.cancel') }}</n-button>
            <n-button :loading="addIndexLoading" type="primary" @click="addIndex">{{ t('common.save') }}</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>

    <n-drawer v-model:show="addDocDrawerVisible" style="width: 38.2%">
      <n-drawer-content style="text-align: left;" :title="t('index.addDocument')">
        <n-form
            :model="docConfig"
            :rules="{
              doc: {required: true, message: t('index.validateDoc'), trigger: 'blur'},
            }"
            label-placement="top"
            style="text-align: left;"
        >
          <n-form-item :label="t('index.docContent')" path="doc">
            <n-input v-model:value="docConfig.doc" :placeholder='JSON.stringify({"field1": "value1", "field2": "value2"}, null, 2)' style="min-height: 300px; max-height: 800px;"
                     type="textarea"/>
          </n-form-item>
        </n-form>
        <template #footer>
          <n-space justify="end">
            <n-button @click="addDocDrawerVisible = false">{{ t('common.cancel') }}</n-button>
            <n-button :loading="addDocLoading" type="primary" @click="addDocumentFunc">{{ t('common.save') }}</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>

    <!-- 别名管理 -->
    <n-modal v-model:show="aliasModal.show" preset="card" :title="t('index.manageAlias') + ' - ' + aliasModal.index"
             style="width: 560px; text-align: left;">
      <n-spin :show="aliasModal.loading">
        <n-empty v-if="aliasModal.aliases.length === 0" :description="t('index.noAlias')"/>
        <n-list v-else>
          <n-list-item v-for="alias in aliasModal.aliases" :key="alias">
            <n-flex align="center" justify="space-between">
              <n-tag type="info">{{ alias }}</n-tag>
              <n-button size="small" quaternary type="error" @click="removeAlias(alias)">{{ t('common.delete') }}</n-button>
            </n-flex>
          </n-list-item>
        </n-list>
      </n-spin>
      <n-divider/>
      <n-form label-placement="top">
        <n-form-item :label="t('index.newAlias')">
          <n-input v-model:value="aliasModal.newAlias" placeholder="my-alias" @keydown.enter="addAlias"/>
        </n-form-item>
        <n-form-item :label="t('index.aliasExtra')">
          <n-input v-model:value="aliasModal.extra" type="textarea" :autosize="{minRows: 1, maxRows: 5}"
                   class="json-editor-input"
                   :placeholder='JSON.stringify({"filter": {"term": {"env": "prod"}}, "routing": "1"}, null, 2)'/>
        </n-form-item>
      </n-form>
      <n-flex justify="end">
        <n-button @click="aliasModal.show = false">{{ t('common.close') }}</n-button>
        <n-button type="primary" :loading="aliasModal.adding" @click="addAlias">{{ t('index.addAlias') }}</n-button>
      </n-flex>
    </n-modal>

    <!-- Reindex -->
    <n-modal v-model:show="reindexModal.show" preset="card" :title="t('index.reindex')" style="width: 560px; text-align: left;">
      <n-form label-placement="top">
        <n-form-item :label="t('index.sourceIndex')">
          <n-input :value="reindexModal.source" disabled/>
        </n-form-item>
        <n-form-item :label="t('index.destIndex')">
          <n-input v-model:value="reindexModal.dest" :placeholder="t('index.destIndexPlaceholder')"/>
        </n-form-item>
        <n-form-item :label="t('index.reindexQuery')">
          <n-input v-model:value="reindexModal.query" type="textarea" :autosize="{minRows: 3, maxRows: 10}"
                   class="json-editor-input" :placeholder='JSON.stringify({"term": {"status": "active"}}, null, 2)'/>
        </n-form-item>
      </n-form>
      <n-text depth="3">{{ t('index.reindexHint') }}</n-text>
      <n-flex justify="end" style="margin-top: 12px;">
        <n-button @click="reindexModal.show = false">{{ t('common.cancel') }}</n-button>
        <n-button type="primary" :loading="reindexModal.loading" @click="doReindex">{{ t('common.execute') }}</n-button>
      </n-flex>
    </n-modal>

    <!-- Mapping 编辑 -->
    <n-modal v-model:show="mappingModal.show" preset="card"
             :title="t('index.editMapping') + ' - ' + mappingModal.index" style="width: 640px; text-align: left;">
      <n-alert type="warning" :show-icon="true" style="margin-bottom: 12px;">{{ t('index.mappingEditWarning') }}</n-alert>
      <n-input v-model:value="mappingModal.content" type="textarea" :autosize="{minRows: 12, maxRows: 24}"
               class="json-editor-input"/>
      <n-flex justify="end" style="margin-top: 12px;">
        <n-button @click="mappingModal.show = false">{{ t('common.cancel') }}</n-button>
        <n-button type="primary" :loading="mappingModal.saving" @click="saveMapping">{{ t('common.save') }}</n-button>
      </n-flex>
    </n-modal>

    <!-- Settings 编辑 -->
    <n-modal v-model:show="settingsModal.show" preset="card"
             :mask-closable="!settingsModal.saving" :close-on-esc="!settingsModal.saving" :closable="!settingsModal.saving"
             :title="t('index.editSettings') + ' - ' + settingsModal.index" style="width: 640px; text-align: left;">
      <n-alert type="info" :show-icon="true" style="margin-bottom: 12px;">{{ t('index.settingsEditWarning') }}</n-alert>
      <n-input v-model:value="settingsModal.content" type="textarea" :autosize="{minRows: 12, maxRows: 24}"
               :disabled="settingsModal.saving" class="json-editor-input"/>
      <n-flex justify="end" style="margin-top: 12px;">
        <n-button :disabled="settingsModal.saving" @click="settingsModal.show = false">{{ t('common.cancel') }}</n-button>
        <n-button type="primary" :loading="settingsModal.saving" @click="saveSettings">{{ t('common.save') }}</n-button>
      </n-flex>
    </n-modal>
  </n-flex>
</template>

<script setup>
import { useI18n } from 'vue-i18n'
import {computed, h, ref, watch} from "vue";
import {activeConnectionId} from '../utils/connection'
import {buildIndexSettingsPatch} from '../utils/indexSettings.mjs'
import {NButton, NDataTable, NDropdown, NIcon, NTag, NText, useDialog, useMessage} from 'naive-ui'
import {
  createCsvContent,
  download_file,
  formatBytes,
  formattedJson,
  isValidJson,
  refColumns,
  renderIcon
} from "../utils/common";
import {AddFilled, AnnouncementOutlined, DriveFileMoveTwotone, MoreVertFilled, SearchFilled} from "@vicons/material";
import {
  AddDocument,
  AddIndexAlias,
  CacheClear,
  CreateIndex,
  CreateIndexFromTemplate,
  DeleteIndexes,
  DownloadESIndex,
  Flush,
  GetDoc10,
  GetIndexAliases,
  GetIndexes,
  GetIndexInfo,
  GetIndexSettings,
  GetIndexTemplates,
  MergeSegments,
  OpenCloseIndex,
  Refresh,
  RemoveIndexAlias,
  Reindex,
  UpdateIndexMappings,
  UpdateIndexSettings,
} from "../../wailsjs/go/service/ESService";

const { t } = useI18n()

const drawerVisible = ref(false)
const CreateIndexDrawerVisible = ref(false)
const json_data = ref({})
const drawer_title = ref("")
const loading = ref(false)
const searchLoading = ref(false)
const aliasLoading = ref(false)
const deleting = ref(false)
const tableBusy = computed(() => loading.value || searchLoading.value || aliasLoading.value || deleting.value)
const tableRef = ref();
const formRef = ref();
const indexConfig = ref({
  name: "",
  numberOfShards: 1,
  numberOfReplicas: 0,
  mapping: "",
  template: null,
});
const addIndexLoading = ref(false)
const templateOptions = ref([])
const templateLoading = ref(false)
const templateOverrides = ref({shards: null, replicas: null})
let templateRequest = 0
const data = ref([])
const message = useMessage()
const dialog = useDialog()

const search_text = ref("")
const selectedRowKeys = ref([]);
const rowKey = (row) => row.index
let aliases = {};

const downloadIndexConfig = ref({
  indexName: "",
  dsl: "",
  loading: false,
  show: false,
  code: null,
  msg: null,
});

const downloadIndex = async () => {
  const indexName = downloadIndexConfig.value.indexName.trim();
  const dsl = downloadIndexConfig.value.dsl;

  if (!indexName) {
    message.error(t('index.fillIndexName'));
    return;
  }
  if (downloadIndexConfig.value.code !== "964440643") {
    message.error(t('index.codeError'));
    return;
  }
  const fileNameIndex = indexName.replace(/[\\\/:*?"<>|]/g, '_')
  const file_path = `${fileNameIndex}-${Date.now()}.json`

  downloadIndexConfig.value.loading = true;
  try {
    const res = await DownloadESIndex(indexName, dsl, file_path);
    if (res.err !== "") {
      message.error(res.err);
      downloadIndexConfig.value.msg = res.err;
    } else {
      const savedPath = res.result || file_path;
      const downloadMsg = t('index.backupSuccess') + " " + savedPath;
      message.success(downloadMsg);
      downloadIndexConfig.value.msg = downloadMsg;
      downloadIndexConfig.value.show = false;
    }
  } catch (e) {
    message.error(e.message);
    downloadIndexConfig.value.msg = e;
  } finally {
    downloadIndexConfig.value.loading = false;
  }
};

let searchRequest = 0
const search = async () => {
  const connectionId = activeConnectionId.value
  if (!connectionId) return
  const id = ++searchRequest
  const isCurrent = () => id === searchRequest && connectionId === activeConnectionId.value
  searchLoading.value = true
  try {
    const res = await GetIndexes(search_text.value)
    if (!isCurrent()) return
    if (res.err !== "") {
      message.error(res.err)
      return
    }
    const rows = res.results || []
    const names = rows.map(row => row.index)
    const visible = new Set(names)
    data.value = rows
    selectedRowKeys.value = selectedRowKeys.value.filter(name => visible.has(name))
    pagination.value.page = 1
    cacheData(names)
  } catch (e) {
    if (isCurrent()) message.error(e.message)
  } finally {
    if (isCurrent()) searchLoading.value = false
  }
}

const cacheData = (indexes) => {
  try {
    const key = 'es_king_indexes'
    const cached = JSON.parse(localStorage.getItem(key) || '[]')
    const values = new Set([...(Array.isArray(cached) ? cached : []), ...indexes])
    localStorage.setItem(key, JSON.stringify([...values].slice(-1000)))
  } catch { /* Autocomplete cache must not break index search. */ }
}

const pageKey = 'esKing:index:pageKey'
const pagination = ref({
  page: 1,
  pageSize: parseInt(localStorage.getItem(pageKey)) || 10,
  showSizePicker: true,
  pageSizes: [5, 10, 15, 20, 25, 30, 40],
  onChange: (page) => {
    pagination.value.page = page
  },
  onUpdatePageSize: (pageSize) => {
    pagination.value.pageSize = pageSize
    pagination.value.page = 1
    localStorage.setItem(pageKey, pageSize.toString())
  },
})

const emptySettingsModal = () => ({show: false, index: '', content: '', baseline: null, connectionId: '', saving: false})
const settingsModal = ref(emptySettingsModal())
let settingsRequest = 0

watch(activeConnectionId, () => {
  ++searchRequest
  searchLoading.value = false
  aliasLoading.value = false
  deleting.value = false
  data.value = []
  selectedRowKeys.value = []
  pagination.value.page = 1
  aliases = {}
  ++templateRequest
  templateOptions.value = []
  templateLoading.value = false
  addIndexLoading.value = false
  CreateIndexDrawerVisible.value = false
  ++settingsRequest
  settingsModal.value = emptySettingsModal()
  // 换集群后清空列表，但已连上的集群不用再等用户手点一次搜索。
  if (activeConnectionId.value) search()
}, {flush: 'sync'})

const getType = (value) => {
  const type = {
    "green": "success",
    "yellow": "warning",
    "open": "success",
    "close": "error",
  }
  return type[value] || 'error'
}

const columns = [
  {
    type: "selection",
  },
  {
    title: t('index.colIndexName'),
    key: 'index',
    width: 200,
    render: (row) => h(NText, {
          type: 'info',
          style: {cursor: 'pointer'},
          onClick: () => viewIndexDocs(row)
        },
        {default: () => row['index']}
    )
  },
  {title: t('index.colAlias'), key: 'alias',   },
  {
    title: t('index.colHealth'),
    key: 'health',
    render: (row) => h(NTag, {type: getType(row['health'])}, {default: () => row['health']}),
  },
  {
    title: t('index.colStatus'),
    key: 'status',
    render: (row) => h(NTag, {type: getType(row['status'])}, {default: () => row['status']}),
  },
  {
    title: t('index.colPrimary'),
    key: 'pri',
    sorter: (a, b) => Number(a['pri']) - Number(b['pri'])
  },
  {
    title: t('index.colReplica'),
    key: 'rep',
    sorter: (a, b) => Number(a['rep']) - Number(b['rep'])
  },
  {
    title: t('index.colDocCount'),
    key: 'docs.count',
    sorter: (a, b) => Number(a['docs.count']) - Number(b['docs.count'])
  },
  {
    title: t('index.colDeleted'),
    key: 'docs.deleted',
    sorter: (a, b) => Number(a['docs.deleted']) - Number(b['docs.deleted'])
  },
  {
    title: t('index.colStore'),
    key: 'store.size',
    sorter: (a, b) => Number(a['store.size']) - Number(b['store.size']),
    render(row) {
      return h('span', formatBytes(row['store.size']))
    }
  },
  {
    title: t('index.colActions'),
    key: 'actions',
    render: (row) => {
      const options = [
        {label: t('index.actAddDoc'), key: 'addDocument'},
        {label: t('index.actViewDetails'), key: 'viewDetails'},
        {label: t('index.actViewAlias'), key: 'viewAlias'},
        {label: t('index.actViewDocs'), key: 'viewDocs'},
        {label: t('index.actManageAlias'), key: 'manageAlias'},
        {label: t('index.actEditMapping'), key: 'editMapping'},
        {label: t('index.actEditSettings'), key: 'editSettings'},
        {label: t('index.actReindex'), key: 'reindex'},
        {label: t('index.actMerge'), key: 'mergeSegments'},
        {label: t('index.actDelete'), key: 'deleteIndex'},
        {label: row.status === 'close' ? t('index.actOpen') : t('index.actClose'), key: 'openCloseIndex'},
        {label: t('index.actRefresh'), key: 'refresh'},
        {label: t('index.actFlush'), key: 'flush'},
        {label: t('index.actClearCache'), key: 'clearCache'},
      ]
      return h(
          NDropdown,
          {
            trigger: 'click',
            options,
            onSelect: (key) => handleMenuSelect(key, row)
          },
          {
            default: () => h(
                NButton,
                {
                  strong: true,
                  secondary: true,
                },
                {default: () => t('common.operation'), icon: () => h(NIcon, null, {default: () => h(MoreVertFilled)})}
            )
          }
      )
    }
  }
]

const handleMenuSelect = async (key, row) => {
  const func = {
    "addDocument": addDocument,
    "viewDetails": viewIndexDetails,
    "viewAlias": viewIndexAlias,
    "viewDocs": viewIndexDocs,
    "manageAlias": manageAlias,
    "editMapping": editMapping,
    "editSettings": editSettings,
    "reindex": openReindex,
    "mergeSegments": mergeSegments,
    "deleteIndex": deleteIndex,
    "refresh": refreshIndex,
    "openCloseIndex": openCloseIndex,
    "flush": flushIndex,
    "clearCache": clearCache,
  }
  loading.value = true
  try {
    await func[key](row)
  } catch (e) {
    message.error(e.message)
  }
  loading.value = false
}

const addDocDrawerVisible = ref(false);
const addDocLoading = ref(false);
const docConfig = ref({
  index: "",
  doc: "",
});

const addDocument = async (row) => {
  addDocDrawerVisible.value = true;
  docConfig.value.index = row.index;
}
const addDocumentFunc = async () => {
  if (!docConfig.value.doc) {
    message.error(t('index.validateDoc'))
    return
  }
  if (!isValidJson(docConfig.value.doc)) {
    message.error(t('common.fillRequired'))
    return
  }
  addDocLoading.value = true;
  try {
    const res = await AddDocument(docConfig.value.index, docConfig.value.doc);
    if (res.err !== "") {
      message.error(res.err);
    } else {
      message.success(t('index.docAdded', { id: res.result['_id'] }));
      await search();
    }
  } catch (e) {
    message.error(e.message);
  } finally {
    addDocLoading.value = false;
    addDocDrawerVisible.value = false;
    docConfig.value.index = "";
    docConfig.value.doc = "";
  }
}

const viewIndexDetails = async (row) => {
  const res = await GetIndexInfo(row.index)
  if (res.err !== "") {
    message.error(res.err)
  } else {
    json_data.value = formattedJson(res.result)
    drawer_title.value = row.index
    drawerVisible.value = true
  }
}
const viewIndexAlias = async (row) => {
  const res = await GetIndexAliases([row.index])
  if (res.err !== "") {
    message.error(res.err)
  } else {
    json_data.value = formattedJson(res.result)
    drawer_title.value = row.index
    drawerVisible.value = true
  }
}
const viewIndexDocs = async (row) => {
  loading.value = true
  try {
    const res = await GetDoc10(row.index)
    if (res.err !== "") {
      message.error(res.err)
    } else {
      json_data.value = formattedJson(res.result)
      drawer_title.value = row.index
      drawerVisible.value = true
    }
  } catch (e) {
    message.error(e.message)
  }
  loading.value = false
}
const mergeSegments = async (row) => {
  dialog.info({
    title: t('common.warning'),
    content: t('index.confirmMerge', { name: row.index }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      await mergeSegmentsFunc(row)
    }
  })
}
const mergeSegmentsFunc = async (row) => {
  const res = await MergeSegments(row.index)
  if (res.err !== "") {
    message.error(res.err)
  } else {
    json_data.value = formattedJson(res.result)
    drawer_title.value = row.index
    drawerVisible.value = true
    message.success(t('index.mergeSubmitted'))
    await search()
  }
}
const deleteIndex = (row) => confirmIndexDeletion([row.index])
const openCloseIndex = async (row) => {
  const res = await OpenCloseIndex(row.index, row.status)
  if (res.err !== "") {
    message.error(res.err)
  } else {
    json_data.value = formattedJson(res.result)
    drawer_title.value = row.index
    drawerVisible.value = true
    await search()
  }
}
const refreshIndex = async (row) => {
  const res = await Refresh(row.index)
  if (res.err !== "") {
    message.error(res.err)
  } else {
    json_data.value = formattedJson(res.result)
    drawer_title.value = row.index
    drawerVisible.value = true
  }
}
const flushIndex = async (row) => {
  const res = await Flush(row.index)
  if (res.err !== "") {
    message.error(res.err)
  } else {
    json_data.value = formattedJson(res.result)
    drawer_title.value = row.index
    drawerVisible.value = true
  }
}
const clearCache = async (row) => {
  const res = await CacheClear(row.index)
  if (res.err !== "") {
    message.error(res.err)
  } else {
    json_data.value = formattedJson(res.result)
    drawer_title.value = row.index
    drawerVisible.value = true
    await search()
  }
}

// 打开创建索引抽屉时加载模板列表
const openCreateIndex = async () => {
  const connectionId = activeConnectionId.value
  if (!connectionId || addIndexLoading.value) return
  const request = ++templateRequest
  const isCurrent = () => request === templateRequest && connectionId === activeConnectionId.value
  indexConfig.value.template = null
  templateOverrides.value = {shards: null, replicas: null}
  templateOptions.value = []
  CreateIndexDrawerVisible.value = true
  templateLoading.value = true
  try {
    const res = await GetIndexTemplates(connectionId)
    if (!isCurrent() || !CreateIndexDrawerVisible.value) return
    if (res.err !== "") {
      message.error(res.err)
      return
    }
    templateOptions.value = (res.results || []).map(tpl => {
      const patterns = Array.isArray(tpl.index_patterns) ? tpl.index_patterns.join(', ') : ''
      return {label: patterns ? `${tpl.name} (${patterns})` : tpl.name, value: tpl.name}
    })
  } catch (e) {
    if (isCurrent() && CreateIndexDrawerVisible.value) message.error(e.message)
  } finally {
    if (isCurrent()) templateLoading.value = false
  }
}

const addIndex = async () => {
  const connectionId = activeConnectionId.value
  if (!connectionId || !formRef.value || addIndexLoading.value) return
  const sameCluster = () => connectionId === activeConnectionId.value
  addIndexLoading.value = true
  try {
    try {
      await formRef.value.validate()
    } catch {
      if (sameCluster()) message.error(t('common.fillRequired'))
      return
    }
    if (!sameCluster() || !CreateIndexDrawerVisible.value) return
    const {name, template, numberOfShards, numberOfReplicas, mapping} = indexConfig.value
    if (!template && mapping && !isValidJson(mapping)) {
      message.error(t('index.invalidMapping'))
      return
    }
    const res = template
        ? await CreateIndexFromTemplate({connectionId, indexName: name, templateName: template, ...templateOverrides.value})
        : await CreateIndex(name, numberOfShards, numberOfReplicas, mapping)
    if (!sameCluster()) return
    if (res.err !== "") {
      message.error(res.err)
    } else {
      message.success(t('index.indexCreated', {name}))
      CreateIndexDrawerVisible.value = false
      await search()
    }
  } catch (e) {
    if (sameCluster()) message.error(e.message)
  } finally {
    if (sameCluster()) addIndexLoading.value = false
  }
}

const downloadAllDataCsv = async () => {
  const csvContent = createCsvContent(data.value, columns)
  download_file(csvContent, t('index.csvFileName'), 'text/csv;charset=utf-8;')
}

const queryAlias = async () => {
  const connectionId = activeConnectionId.value
  const rows = data.value
  const start = (pagination.value.page - 1) * pagination.value.pageSize
  const nameList = rows.slice(start, start + pagination.value.pageSize).map(row => row.index)
  if (!connectionId || aliasLoading.value || !nameList.length) return
  const sameCluster = () => connectionId === activeConnectionId.value
  aliasLoading.value = true
  try {
    const res = await GetIndexAliases(nameList)
    if (!sameCluster() || rows !== data.value) return
    if (res.err !== "") {
      message.error(res.err)
      return
    }
    aliases = {...aliases, ...res.result}
    for (const row of rows) {
      const alias = aliases[row.index]
      if (alias) {
        row.alias = alias
      }
    }
  } catch (e) {
    if (sameCluster()) message.error(e.message)
  } finally {
    if (sameCluster()) aliasLoading.value = false
  }
}

// ==================== 别名管理 ====================
const aliasModal = ref({
  show: false,
  index: '',
  aliases: [],
  newAlias: '',
  extra: '',
  loading: false,
  adding: false,
})

const manageAlias = async (row) => {
  aliasModal.value.show = true
  aliasModal.value.index = row.index
  aliasModal.value.newAlias = ''
  aliasModal.value.extra = ''
  aliasModal.value.loading = true
  try {
    const res = await GetIndexAliases([row.index])
    if (res.err !== "") {
      message.error(res.err)
      aliasModal.value.aliases = []
    } else {
      const joined = res.result[row.index] || ''
      aliasModal.value.aliases = joined ? joined.split(',') : []
    }
  } catch (e) {
    message.error(e.message)
  } finally {
    aliasModal.value.loading = false
  }
}

const refreshAliasList = async () => {
  const res = await GetIndexAliases([aliasModal.value.index])
  if (res.err !== "") {
    message.error(res.err)
    return
  }
  const joined = res.result[aliasModal.value.index] || ''
  aliasModal.value.aliases = joined ? joined.split(',') : []
}

const addAlias = async () => {
  if (!aliasModal.value.newAlias) {
    message.warning(t('index.inputAlias'))
    return
  }
  if (aliasModal.value.extra && !isValidJson(aliasModal.value.extra)) {
    message.error(t('index.invalidAliasExtra'))
    return
  }
  aliasModal.value.adding = true
  try {
    const res = await AddIndexAlias(aliasModal.value.index, aliasModal.value.newAlias, aliasModal.value.extra)
    if (res.err !== "") {
      message.error(res.err)
    } else {
      message.success(t('index.aliasAdded'))
      aliasModal.value.newAlias = ''
      aliasModal.value.extra = ''
      await refreshAliasList()
    }
  } catch (e) {
    message.error(e.message)
  } finally {
    aliasModal.value.adding = false
  }
}

const removeAlias = async (alias) => {
  dialog.warning({
    title: t('common.warning'),
    content: t('index.confirmRemoveAlias', {alias}),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const res = await RemoveIndexAlias(aliasModal.value.index, alias)
      if (res.err !== "") {
        message.error(res.err)
      } else {
        message.success(t('index.aliasRemoved'))
        await refreshAliasList()
      }
    }
  })
}

// ==================== Reindex ====================
const reindexModal = ref({
  show: false,
  source: '',
  dest: '',
  query: '',
  loading: false,
})

const openReindex = (row) => {
  reindexModal.value = {show: true, source: row.index, dest: '', query: '', loading: false}
}

const doReindex = async () => {
  if (!reindexModal.value.dest) {
    message.warning(t('index.inputDestIndex'))
    return
  }
  if (reindexModal.value.query && !isValidJson(reindexModal.value.query)) {
    message.error(t('docs.invalidQuery'))
    return
  }
  reindexModal.value.loading = true
  try {
    const res = await Reindex(reindexModal.value.source, reindexModal.value.dest, reindexModal.value.query)
    if (res.err !== "") {
      message.error(res.err)
    } else {
      message.success(t('index.reindexSubmitted'))
      reindexModal.value.show = false
    }
  } catch (e) {
    message.error(e.message)
  } finally {
    reindexModal.value.loading = false
  }
}

// ==================== Mapping / Settings 编辑 ====================
const mappingModal = ref({
  show: false,
  index: '',
  content: '',
  saving: false,
})

const editMapping = async (row) => {
  const res = await GetIndexInfo(row.index)
  if (res.err !== "") {
    message.error(res.err)
    return
  }
  const info = (res.result && res.result[row.index]) || {}
  const mappings = info.mappings || {}
  mappingModal.value = {
    show: true,
    index: row.index,
    content: JSON.stringify(mappings, null, 2),
    saving: false,
  }
}

const saveMapping = async () => {
  if (!isValidJson(mappingModal.value.content)) {
    message.error(t('index.invalidMapping'))
    return
  }
  mappingModal.value.saving = true
  try {
    const res = await UpdateIndexMappings(mappingModal.value.index, mappingModal.value.content)
    if (res.err !== "") {
      message.error(res.err)
    } else {
      message.success(t('index.mappingSaved'))
      mappingModal.value.show = false
    }
  } catch (e) {
    message.error(e.message)
  } finally {
    mappingModal.value.saving = false
  }
}

const editSettings = async (row) => {
  const connectionId = activeConnectionId.value
  if (!connectionId) return
  const request = ++settingsRequest
  const isCurrent = () => request === settingsRequest && connectionId === activeConnectionId.value
  try {
    const res = await GetIndexSettings(connectionId, row.index)
    if (!isCurrent()) return
    if (res.err !== "") {
      message.error(res.err)
      return
    }
    const baseline = res.result?.[row.index]?.settings
    if (!baseline || typeof baseline !== 'object' || Array.isArray(baseline)) {
      message.error(t('index.invalidSettings'))
      return
    }
    settingsModal.value = {
      show: true, index: row.index, content: JSON.stringify(baseline, null, 2), baseline, connectionId, saving: false,
    }
  } catch (e) {
    if (isCurrent()) message.error(e.message)
  }
}

const saveSettings = async () => {
  const draft = settingsModal.value
  const isCurrent = () => draft === settingsModal.value && draft.connectionId === activeConnectionId.value
  if (!draft.show || draft.saving || !draft.connectionId || !isCurrent()) return
  let patch
  try {
    patch = buildIndexSettingsPatch(draft.baseline, draft.content)
  } catch {
    message.error(t('index.invalidSettings'))
    return
  }
  if (Object.keys(patch).length === 0) {
    message.info(t('index.settingsNoChanges'))
    return
  }
  draft.saving = true
  try {
    const res = await UpdateIndexSettings(draft.connectionId, draft.index, JSON.stringify(patch))
    if (!isCurrent()) return
    if (res.err !== "") {
      message.error(res.err)
    } else {
      message.success(t('index.settingsSaved'))
      settingsModal.value = emptySettingsModal()
      await search()
    }
  } catch (e) {
    if (isCurrent()) message.error(e.message)
  } finally {
    if (isCurrent()) draft.saving = false
  }
}

const confirmIndexDeletion = (selected) => {
  const connectionId = activeConnectionId.value
  const visible = new Set(data.value.map(row => row.index))
  const indexes = [...new Set(selected)].filter(name => visible.has(name))
  if (!connectionId || !indexes.length || deleting.value) return
  const sameCluster = () => connectionId === activeConnectionId.value
  dialog.warning({
    title: t('common.warning'),
    content: indexes.length === 1
        ? t('index.confirmDelete', {name: indexes[0]})
        : t('index.confirmBatchDelete', {names: indexes.join(', ')}),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      if (!sameCluster()) {
        message.warning(t('common.clusterChanged'))
        return
      }
      if (deleting.value) return
      deleting.value = true
      try {
        const res = await DeleteIndexes(connectionId, indexes)
        if (!sameCluster()) return
        if (res.err !== "") message.error(res.err)
        else message.success(t('index.downloadSuccess', {count: indexes.length}))
        await search()
      } catch (e) {
        if (sameCluster()) message.error(e.message)
      } finally {
        if (sameCluster()) deleting.value = false
      }
    }
  })
}

const confirmBatchDelete = () => confirmIndexDeletion(selectedRowKeys.value)
const bulkOptions = computed(() => [{label: t('common.delete'), key: 'delete'}])
</script>

<style scoped>
.json-editor-input :deep(textarea) {
  text-align: left !important;
  font-family: Consolas, Monaco, monospace;
}
</style>
