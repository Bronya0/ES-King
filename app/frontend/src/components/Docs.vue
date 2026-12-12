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
      <h2>{{ t('docs.title') }}</h2>
      <n-text>{{ t('docs.desc') }}</n-text>
    </n-flex>

    <n-tabs type="line" v-model:value="activeTab">
      <!-- ============ 文档浏览 ============ -->
      <n-tab-pane name="browse" :tab="t('docs.tabBrowse')">
        <n-flex vertical>
          <n-flex align="center">
            <n-select
                v-model:value="browseIndex"
                :options="indexOptions"
                :loading="indexLoading"
                filterable
                clearable
                :placeholder="t('docs.selectIndex')"
                style="width: 260px; min-width: 240px; flex-shrink: 0;"
                @update:value="resetBrowse"
            />
            <n-tooltip trigger="hover">
              <template #trigger>
                <n-button :loading="indexLoading" :render-icon="renderIcon(RefreshOutlined)" @click="loadIndexes" />
              </template>
              {{ t('docs.refreshIndexes') }}
            </n-tooltip>
            <n-input
                v-model:value="queryDsl"
                type="textarea"
                :autosize="{minRows: 1, maxRows: 6}"
                :placeholder='t("docs.queryPlaceholder")'
                style="min-width: 280px; flex: 1;"
                @keydown.enter="newSearch"
            />
            <n-button :loading="loading" :render-icon="renderIcon(SearchFilled)" @click="newSearch">
              {{ t('common.search') }}
            </n-button>
            <n-button :render-icon="renderIcon(AddFilled)" @click="openAddDoc">{{ t('docs.addDoc') }}</n-button>
            <n-button :render-icon="renderIcon(DriveFileMoveTwotone)" @click="openImportTab">
              {{ t('docs.import') }}
            </n-button>
            <n-button type="error" ghost :render-icon="renderIcon(DeleteFilled)" @click="confirmDeleteByQuery">
              {{ t('docs.deleteByQuery') }}
            </n-button>
          </n-flex>

          <n-spin :show="loading" :description="t('app.loading')">
            <n-data-table
                :bordered="false"
                :columns="docColumns"
                :data="docs"
                :max-height="480"
                size="small"
                striped
            />
          </n-spin>

          <n-flex align="center">
            <n-button size="small" :disabled="loading || from <= 0" @click="prevPage">{{ t('docs.prevPage') }}</n-button>
            <n-text>{{ t('docs.pageInfo', {from: total === 0 ? 0 : from + 1, to: from + docs.length, total}) }}</n-text>
            <n-button size="small" :disabled="loading || from + pageSize >= total || docs.length === 0" @click="nextPage">
              {{ t('docs.nextPage') }}
            </n-button>
            <n-select v-model:value="pageSize" :options="pageSizeOptions" style="width: 100px" size="small"
                      @update:value="resetBrowse"/>
          </n-flex>
        </n-flex>
      </n-tab-pane>

      <!-- ============ 字段统计 ============ -->
      <n-tab-pane name="fieldStats" :tab="t('docs.tabFieldStats')">
        <n-flex vertical>
          <n-flex align="center">
            <n-select
                v-model:value="statsIndex"
                :options="indexOptions"
                :loading="indexLoading"
                filterable
                clearable
                :placeholder="t('docs.selectIndex')"
                style="width: 260px; min-width: 240px; flex-shrink: 0;"
            />
            <n-tooltip trigger="hover">
              <template #trigger>
                <n-button :loading="indexLoading" :render-icon="renderIcon(RefreshOutlined)" @click="loadIndexes" />
              </template>
              {{ t('docs.refreshIndexes') }}
            </n-tooltip>
            <n-input v-model:value="statsField" :placeholder="t('docs.fieldName')" style="width: 220px; flex-shrink: 0;"
                     @keydown.enter="queryFieldStats"/>
            <n-input-number v-model:value="statsSize" :min="1" :max="1000" style="width: 140px; flex-shrink: 0;"/>
            <n-button :loading="statsLoading" :render-icon="renderIcon(SearchFilled)" @click="queryFieldStats">
              {{ t('common.search') }}
            </n-button>
          </n-flex>
          <n-text v-if="cardinality !== null">{{ t('docs.cardinality', {count: formatNumber(cardinality)}) }}</n-text>
          <n-spin :show="statsLoading" :description="t('app.loading')">
            <n-data-table
                :bordered="false"
                :columns="statsColumns"
                :data="statsData"
                :max-height="480"
                size="small"
                striped
            />
          </n-spin>
        </n-flex>
      </n-tab-pane>

      <!-- ============ 导入 ============ -->
      <n-tab-pane name="import" :tab="t('docs.tabImport')">
        <n-flex vertical>
          <n-flex align="center">
            <n-select
                v-model:value="importIndex"
                :options="indexOptions"
                :loading="indexLoading"
                filterable
                clearable
                :placeholder="t('docs.selectIndex')"
                style="width: 260px; min-width: 240px; flex-shrink: 0;"
            />
            <n-tooltip trigger="hover">
              <template #trigger>
                <n-button :loading="indexLoading" :render-icon="renderIcon(RefreshOutlined)" @click="loadIndexes" />
              </template>
              {{ t('docs.refreshIndexes') }}
            </n-tooltip>
            <n-radio-group v-model:value="importFormat">
              <n-radio-button value="json">JSON</n-radio-button>
              <n-radio-button value="csv">CSV</n-radio-button>
            </n-radio-group>
            <input
                ref="fileInput"
                type="file"
                accept=".json,.csv,.txt"
                style="display: none;"
                @change="handleFileSelect"
            />
            <n-button :render-icon="renderIcon(DriveFileMoveTwotone)" @click="fileInput?.click()">
              {{ t('docs.selectFile') }}
            </n-button>
            <n-button quaternary @click="fillSampleData">
              {{ t('docs.fillSample') }}
            </n-button>
            <n-button quaternary @click="importData = ''">
              {{ t('docs.clear') }}
            </n-button>
          </n-flex>
          <n-flex align="center" justify="space-between">
            <n-text depth="3">{{ importFormat === 'csv' ? t('docs.csvHint') : t('docs.jsonHint') }}</n-text>
            <n-tag v-if="importPreview.count > 0" type="success" size="small" round>
              {{ t('docs.recordsReady', { count: importPreview.count }) }}
            </n-tag>
            <n-tag v-else-if="importPreview.error" type="error" size="small" round>
              {{ importPreview.error }}
            </n-tag>
          </n-flex>
          <n-input
              v-model:value="importData"
              type="textarea"
              :autosize="{minRows: 12, maxRows: 24}"
              :placeholder="importFormat === 'csv' ? t('docs.csvPlaceholder') : t('docs.jsonPlaceholder')"
              class="json-editor-input"
              style="min-height: 260px;"
          />
          <n-flex align="center">
            <n-button
                type="primary"
                :loading="importLoading"
                :disabled="!importIndex || !importPreview.count"
                :render-icon="renderIcon(UploadFilled)"
                @click="importDocs"
            >
              {{ t('docs.startImport') }}
            </n-button>
            <n-text depth="3" v-if="!importIndex">
              {{ t('docs.selectIndexFirst') }}
            </n-text>
          </n-flex>
        </n-flex>
      </n-tab-pane>
    </n-tabs>

    <!-- 查看/编辑文档 -->
    <n-modal v-model:show="docDetail.show" preset="card" :title="docDetail.title" style="width: 680px; max-width: 90vw; text-align: left;">
      <template v-if="!docDetail.editing">
        <n-scrollbar style="max-height: 65vh;">
          <n-code :code="docDetail.content" language="json" show-line-numbers word-wrap style="text-align: left;"/>
        </n-scrollbar>
        <n-flex justify="end" style="margin-top: 12px;">
          <n-button @click="docDetail.show = false">{{ t('common.close') }}</n-button>
        </n-flex>
      </template>
      <template v-else>
        <n-input v-model:value="docDetail.content" type="textarea" :autosize="{minRows: 10, maxRows: 22}"
                 class="json-editor-input"/>
        <n-flex justify="end" style="margin-top: 12px;">
          <n-button @click="docDetail.show = false">{{ t('common.cancel') }}</n-button>
          <n-button type="primary" :loading="docDetail.saving" @click="saveDoc">{{ t('common.save') }}</n-button>
        </n-flex>
      </template>
    </n-modal>

    <!-- 添加文档 -->
    <n-modal v-model:show="addDoc.show" preset="card" :title="t('docs.addDoc')" style="width: 640px; text-align: left;">
      <n-input v-model:value="addDoc.doc" type="textarea" :autosize="{minRows: 10, maxRows: 22}"
               :placeholder='JSON.stringify({"field1": "value1"}, null, 2)' class="json-editor-input"/>
      <n-flex justify="end" style="margin-top: 12px;">
        <n-button @click="addDoc.show = false">{{ t('common.cancel') }}</n-button>
        <n-button type="primary" :loading="addDoc.saving" @click="submitAddDoc">{{ t('common.save') }}</n-button>
      </n-flex>
    </n-modal>
  </n-flex>
</template>

<script setup>
import {useI18n} from 'vue-i18n'
import {computed, h, ref, watch} from "vue";
import {activeConnectionId} from '../utils/connection'
import {NButton, NDropdown, NIcon, NRadioButton, NRadioGroup, NTag, NTooltip, useDialog, useMessage} from 'naive-ui'
import {formatNumber, isValidJson, refColumns, renderIcon} from "../utils/common";
import {CsvImportError, parseCsvDocuments} from '../utils/csvImport.mjs'
import {
  AddFilled, DeleteFilled, DriveFileMoveTwotone, MoreVertFilled, RefreshOutlined, SearchFilled, UploadFilled
} from "@vicons/material";
import {
  AddDocument,
  BulkImport,
  DeleteByQuery,
  DeleteDoc,
  GetDoc,
  GetFieldTopValues,
  GetIndexes,
  SearchDocs,
  UpdateDoc,
} from "../../wailsjs/go/service/ESService";

const {t} = useI18n()
const message = useMessage()
const dialog = useDialog()

const activeTab = ref('browse')

// ==================== 索引下拉 ====================
const indexOptions = ref([])
const indexLoading = ref(false)
let indexRequest = 0

const loadIndexes = async () => {
  const connectionId = activeConnectionId.value
  if (!connectionId) return
  const id = ++indexRequest
  const isCurrent = () => id === indexRequest && connectionId === activeConnectionId.value
  indexLoading.value = true
  try {
    const res = await GetIndexes("")
    if (!isCurrent()) return
    if (res.err !== "") {
      message.error(res.err)
      return
    }
    const idxs = (res.results || []).map(item => item.index).filter(Boolean)
    indexOptions.value = idxs.map(idx => ({label: idx, value: idx}))
    try {
      const key = 'es_king_indexes'
      const stored = localStorage.getItem(key)
      const values = stored ? JSON.parse(stored) : []
      const names = new Set([...(Array.isArray(values) ? values : []), ...idxs])
      localStorage.setItem(key, JSON.stringify([...names].slice(-1000)))
    } catch (e) {}
  } catch (e) {
    if (isCurrent()) message.error(e.message)
  } finally {
    if (isCurrent()) indexLoading.value = false
  }
}

// ==================== 文档浏览 ====================
const browseIndex = ref(null)
const queryDsl = ref("")
const docs = ref([])
const total = ref(0)
const from = ref(0)
const pageSize = ref(10)
const loading = ref(false)
let browseRequest = 0
let appliedQuery = ''

const pageSizeOptions = [10, 20, 50, 100].map(v => ({label: String(v), value: v}))

const resetBrowse = () => {
  ++browseRequest
  loading.value = false
  from.value = 0
  docs.value = []
  total.value = 0
  appliedQuery = ''
  if (browseIndex.value) {
    newSearch()
  }
}

const prevPage = () => searchDocs(Math.max(0, from.value - pageSize.value))
const nextPage = () => searchDocs(from.value + pageSize.value)

// 新搜索从第一页开始，翻页保留偏移量
const newSearch = () => searchDocs(0, queryDsl.value)

const searchDocs = async (offset = from.value, query = appliedQuery) => {
  const index = browseIndex.value
  const connectionId = activeConnectionId.value
  if (!connectionId || !index) {
    message.warning(t('docs.selectIndexFirst'))
    return
  }
  if (query.trim() && !isValidJson(query)) {
    message.error(t('docs.invalidQuery'))
    return
  }
  const id = ++browseRequest
  const isCurrent = () => id === browseRequest && connectionId === activeConnectionId.value
  loading.value = true
  try {
    const res = await SearchDocs(index, query, offset, pageSize.value)
    if (!isCurrent()) return
    if (res.err !== "") {
      message.error(res.err)
      return
    }
    const hits = res.result?.hits
    docs.value = hits?.hits || []
    total.value = typeof hits?.total === 'number' ? hits.total : (hits?.total?.value ?? 0)
    from.value = offset
    appliedQuery = query
  } catch (e) {
    if (isCurrent()) message.error(e.message)
  } finally {
    if (isCurrent()) loading.value = false
  }
}

const renderCellValue = (value) => {
  if (value === null || value === undefined) return ''
  if (typeof value === 'object') return JSON.stringify(value)
  return String(value)
}

// 动态列：取所有文档 _source 顶层字段并集
const docColumns = computed(() => {
  const keyCount = {}
  for (const hit of docs.value) {
    const source = hit._source || {}
    for (const key of Object.keys(source)) {
      keyCount[key] = (keyCount[key] || 0) + 1
    }
  }
  const keys = Object.keys(keyCount)
      .sort((a, b) => keyCount[b] - keyCount[a] || a.localeCompare(b))
      .slice(0, 15)
  const cols = [
    {
      title: '_id',
      key: '_id',
      width: 160,
      render: (row) => h(NTag, {size: 'small', type: 'info'}, {default: () => row._id}),
    },
    ...keys.map(key => ({
      title: key,
      key: `source.${key}`,
      render: (row) => renderCellValue((row._source || {})[key]),
    })),
  ]
  cols.push({
    title: t('common.operation'),
    key: 'actions',
    width: 90,
    render: (row) => h(
        NDropdown,
        {
          trigger: 'click',
          options: [
            {label: t('common.details'), key: 'view'},
            {label: t('common.edit'), key: 'edit'},
            {label: t('common.delete'), key: 'delete'},
          ],
          onSelect: (opKey) => handleDocAction(opKey, row),
        },
        {
          default: () => h(
              NButton,
              {strong: true, secondary: true, size: 'small'},
              {default: () => t('common.operation'), icon: () => h(NIcon, null, {default: () => h(MoreVertFilled)})}
          )
        }
    )
  })
  return refColumns(cols)
})

const docDetail = ref({
  show: false,
  title: '',
  content: '',
  editing: false,
  saving: false,
  target: null,
  version: null,
})
let detailRequest = 0

const requireCurrentConnection = (connectionId) => {
  if (connectionId && connectionId === activeConnectionId.value) return true
  message.warning(t('common.clusterChanged'))
  return false
}

const handleDocAction = async (opKey, row) => {
  const target = {
    connectionId: activeConnectionId.value,
    index: row._index,
    id: row._id,
    routing: row._routing ?? row.fields?._routing?.[0] ?? '',
  }
  if (!target.connectionId || !target.index || !target.id) return
  const sameCluster = () => target.connectionId === activeConnectionId.value
  if (opKey === 'view' || opKey === 'edit') {
    const id = ++detailRequest
    const isCurrent = () => id === detailRequest && sameCluster() && docs.value.includes(row)
    try {
      const res = await GetDoc(target)
      if (!isCurrent()) return
      if (res.err !== "") {
        message.error(res.err)
        return
      }
      const editing = opKey === 'edit'
      const {source, json, version} = res.result
      if (editing && (!source || !version)) {
        message.warning(t('docs.editUnavailable'))
        return
      }
      docDetail.value = {
        show: true, editing, saving: false,
        title: `${target.index} / ${target.id}`,
        content: editing ? source : json,
        target, version,
      }
    } catch (e) {
      if (isCurrent()) message.error(e.message)
    }
  } else if (opKey === 'delete') {
    dialog.warning({
      title: t('common.warning'),
      content: t('docs.confirmDeleteDoc', {id: target.id, index: target.index}),
      positiveText: t('common.confirm'),
      negativeText: t('common.cancel'),
      onPositiveClick: async () => {
        if (!requireCurrentConnection(target.connectionId)) return
        try {
          const res = await DeleteDoc(target)
          if (!sameCluster()) return
          if (res.err !== "") {
            message.error(res.err)
          } else {
            message.success(t('docs.docDeleted', {id: target.id}))
            if (browseIndex.value) await searchDocs()
          }
        } catch (e) {
          if (sameCluster()) message.error(e.message)
        }
      }
    })
  }
}

const saveDoc = async () => {
  const detail = docDetail.value
  if (detail.saving || !detail.target || !requireCurrentConnection(detail.target.connectionId)) return
  if (!detail.content.trimStart().startsWith('{') || !isValidJson(detail.content)) {
    message.error(t('docs.invalidDocJson'))
    return
  }
  detail.saving = true
  const isCurrent = () => detail === docDetail.value && detail.target.connectionId === activeConnectionId.value
  try {
    const res = await UpdateDoc(detail.target, detail.version, detail.content)
    if (!isCurrent()) return
    if (res.err !== "") {
      message.error(res.err)
    } else {
      message.success(t('docs.docUpdated'))
      detail.show = false
      if (browseIndex.value) await searchDocs()
    }
  } catch (e) {
    if (isCurrent()) message.error(e.message)
  } finally {
    detail.saving = false
  }
}

const addDoc = ref({
  show: false,
  doc: '',
  saving: false,
})

const openAddDoc = () => {
  if (!browseIndex.value) {
    message.warning(t('docs.selectIndexFirst'))
    return
  }
  addDoc.value.show = true
}

const submitAddDoc = async () => {
  if (!isValidJson(addDoc.value.doc)) {
    message.error(t('docs.invalidDocJson'))
    return
  }
  addDoc.value.saving = true
  // 记下点击时的集群：等回来时集群已经换了就不提示成在新集群上的结果。
  const connectionId = activeConnectionId.value
  try {
    const res = await AddDocument(browseIndex.value, addDoc.value.doc)
    if (!requireCurrentConnection(connectionId)) return
    if (res.err !== "") {
      message.error(res.err)
    } else {
      message.success(t('index.docAdded', {id: res.result['_id']}))
      addDoc.value.show = false
      addDoc.value.doc = ''
      await searchDocs()
    }
  } catch (e) {
    message.error(e.message)
  } finally {
    addDoc.value.saving = false
  }
}

const confirmDeleteByQuery = () => {
  const index = browseIndex.value
  const connectionId = activeConnectionId.value
  const query = queryDsl.value
  if (!index) {
    message.warning(t('docs.selectIndexFirst'))
    return
  }
  if (!query.trim()) {
    message.warning(t('docs.deleteByQueryNeedQuery'))
    return
  }
  dialog.error({
    title: t('common.warning'),
    content: t('docs.confirmDeleteByQuery', {index}),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      if (!requireCurrentConnection(connectionId)) return
      try {
        const res = await DeleteByQuery(connectionId, index, query)
        if (connectionId !== activeConnectionId.value) return
        if (res.err !== "") message.error(res.err)
        else message.success(t('docs.deleteByQuerySubmitted'))
      } catch (e) {
        if (connectionId === activeConnectionId.value) message.error(e.message)
      }
    }
  })
}

// ==================== 字段统计 ====================
const statsIndex = ref(null)
const statsField = ref("")
const statsSize = ref(10)
const statsData = ref([])
const statsLoading = ref(false)
const cardinality = ref(null)
let statsRequest = 0

const statsColumns = computed(() => refColumns([
  {title: t('docs.colValue'), key: 'key'},
  {
    title: t('docs.colDocCount'), key: 'doc_count',
    sorter: (a, b) => a.doc_count - b.doc_count,
  },
]))

const queryFieldStats = async () => {
  const connectionId = activeConnectionId.value
  if (!statsIndex.value) {
    message.warning(t('docs.selectIndexFirst'))
    return
  }
  if (!statsField.value) {
    message.warning(t('docs.inputFieldFirst'))
    return
  }
  const id = ++statsRequest
  const isCurrent = () => id === statsRequest && connectionId === activeConnectionId.value
  statsLoading.value = true
  cardinality.value = null
  try {
    const res = await GetFieldTopValues(statsIndex.value, statsField.value, statsSize.value)
    if (!isCurrent()) return
    if (res.err !== "") {
      message.error(res.err)
      return
    }
    const aggs = (res.result && res.result.aggregations) || {}
    const buckets = (aggs.top_values && aggs.top_values.buckets) || []
    statsData.value = buckets.map(b => ({
      key: typeof b.key === 'object' ? JSON.stringify(b.key) : String(b.key),
      doc_count: b.doc_count,
    }))
    if (aggs.unique_count) {
      cardinality.value = aggs.unique_count.value
    }
  } catch (e) {
    if (isCurrent()) message.error(e.message)
  } finally {
    if (isCurrent()) statsLoading.value = false
  }
}

// ==================== 导入 ====================
const importIndex = ref(null)
const importFormat = ref('json')
const importData = ref("")
const importLoading = ref(false)
const fileInput = ref(null)

const handleFileSelect = (e) => {
  const file = e.target.files?.[0]
  if (!file) return
  const isCsv = file.name.toLowerCase().endsWith('.csv')
  const reader = new FileReader()
  reader.onload = (event) => {
    importData.value = event.target?.result || ''
    if (isCsv) {
      importFormat.value = 'csv'
    } else if (file.name.toLowerCase().endsWith('.json')) {
      importFormat.value = 'json'
    }
    message.success(t('docs.fileLoaded', { name: file.name }))
  }
  reader.onerror = () => {
    message.error(t('docs.fileReadError'))
  }
  reader.readAsText(file)
  e.target.value = ''
}

const fillSampleData = () => {
  if (importFormat.value === 'csv') {
    importData.value = `title,category,views,publish_date
Elasticsearch Guide,database,1500,2026-01-15
Naive UI Tutorial,frontend,820,2026-02-20
Go Wails Desktop App,golang,2300,2026-03-01`
  } else {
    importData.value = JSON.stringify([
      {
        "title": "Elasticsearch Guide",
        "category": "database",
        "views": 1500,
        "publish_date": "2026-01-15"
      },
      {
        "title": "Naive UI Tutorial",
        "category": "frontend",
        "views": 820,
        "publish_date": "2026-02-20"
      },
      {
        "title": "Go Wails Desktop App",
        "category": "golang",
        "views": 2300,
        "publish_date": "2026-03-01"
      }
    ], null, 2)
  }
}

// Preview and submit deliberately share the same validated data.
const importPreview = computed(() => {
  const raw = importData.value.trim()
  if (!raw) return {count: 0}
  try {
    if (importFormat.value === 'csv') {
      const csvDocs = parseCsvDocuments(importData.value)
      return {count: csvDocs.length, csvDocs}
    }
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) return {count: 0, error: t('docs.needJsonArray')}
    if (!parsed.length) return {count: 0, error: t('docs.jsonImportEmpty')}
    const invalid = parsed.findIndex(doc => !doc || typeof doc !== 'object' || Array.isArray(doc))
    if (invalid !== -1) {
      return {count: 0, error: t('docs.jsonImportInvalidDocument', {row: invalid + 1})}
    }
    // Keep the original JSON text rather than rounding its numbers via JSON.stringify.
    return {count: parsed.length, raw}
  } catch (e) {
    const error = e instanceof CsvImportError ? t(`docs.${e.key}`, e.params) : e.message
    return {count: 0, error}
  }
})

const importDocs = async () => {
  if (!importIndex.value) {
    message.warning(t('docs.selectIndexFirst'))
    return
  }
  const {count, raw, csvDocs} = importPreview.value
  if (!count || importLoading.value) return
  importLoading.value = true
  const connectionId = activeConnectionId.value
  try {
    const docsJSON = csvDocs ? JSON.stringify(csvDocs) : raw
    const res = await BulkImport(importIndex.value, docsJSON)
    if (!requireCurrentConnection(connectionId)) return
    if (res.err !== "") {
      message.error(res.err)
      return
    }
    const summary = res.result || {}
    if (summary.failed > 0) {
      message.warning(t('docs.importPartial', {success: summary.success, failed: summary.failed, msg: summary.first_error || ''}))
    } else {
      message.success(t('docs.importSuccess', {count: summary.total}))
    }
  } catch (e) {
    message.error(e.message)
  } finally {
    importLoading.value = false
  }
}

const openImportTab = () => {
  if (browseIndex.value) {
    importIndex.value = browseIndex.value
  } else if (!importIndex.value && indexOptions.value.length > 0) {
    importIndex.value = indexOptions.value[0].value
  }
  activeTab.value = 'import'
}

watch(activeTab, (tab) => {
  if (tab === 'import') {
    if (!importIndex.value) {
      importIndex.value = browseIndex.value || (indexOptions.value[0]?.value ?? null)
    }
  }
  if (tab === 'fieldStats') {
    if (!statsIndex.value) {
      statsIndex.value = browseIndex.value || (indexOptions.value[0]?.value ?? null)
    }
  }
})

// ==================== 生命周期 ====================
watch(activeConnectionId, () => {
  ++indexRequest
  ++detailRequest
  ++statsRequest
  indexOptions.value = []
  indexLoading.value = false
  browseIndex.value = null
  resetBrowse()
  statsIndex.value = null
  statsData.value = []
  statsLoading.value = false
  cardinality.value = null
  importIndex.value = null
  docDetail.value.show = false
  addDoc.value.show = false
  loadIndexes()
}, {immediate: true, flush: 'sync'})
</script>

<style scoped>
.json-editor-input :deep(textarea) {
  text-align: left !important;
  font-family: Consolas, Monaco, monospace;
}
</style>
