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
  <div>
    <n-flex vertical>
      <n-flex align="center">
        <h2>{{ t('conn.title') }}</h2>
        <n-text>{{ searchTerms.length
          ? t('conn.searchCount', { shown: filteredNodes.length, total: esNodes.length })
          : t('common.total', { count: esNodes.length }) }}</n-text>
        <n-input
            v-model:value="searchText"
            class="conn-search-input"
            clearable
            :placeholder="t('conn.quickSearch')"
            :input-props="{ 'aria-label': t('conn.quickSearch') }"
        >
          <template #prefix><n-icon :component="SearchOutlined"/></template>
        </n-input>
        <n-button @click="addNewNode" :render-icon="renderIcon(AddFilled)">{{ t('conn.addCluster') }}</n-button>
        <n-button @click="triggerImport" :render-icon="renderIcon(FileUploadOutlined)">{{ t('conn.importConn') }}</n-button>
        <n-button @click="exportConn" :render-icon="renderIcon(FileDownloadOutlined)">{{ t('conn.exportConn') }}</n-button>
        <input ref="fileInputRef" type="file" accept="application/json,.json" style="display: none"
               @change="onImportFileChange"/>
      </n-flex>
      <n-spin :show="spin_loading" :description="t('app.connecting')">

        <n-empty v-if="searchTerms.length && !filteredNodes.length" :description="t('conn.noSearchResults')"/>
        <n-grid v-else :x-gap="12" :y-gap="12" cols="1 520:2 780:3 1040:4" responsive="self">
          <n-gi v-for="node in filteredNodes" :key="node.id">
            <n-card @click="selectNode(node)" hoverable class="conn_card"
                    :class="{ conn_card_selected: selectedNodeId === node.id }">

              <template #header>
                <n-ellipsis>{{ node.name }}</n-ellipsis>
              </template>
              <template #header-extra>
                <n-space size="small" :wrap="false">
                  <n-tag v-if="selectedNodeId === node.id" type="success" size="small" round>
                    {{ t('conn.connected') }}
                  </n-tag>
                  <n-button @click.stop="editNode(node)" size="tiny">
                    {{ t('common.edit') }}
                  </n-button>
                  <n-popconfirm @positive-click="deleteNode(node.id)" :negative-text="t('common.cancel')" :positive-text="t('common.confirm')">
                    <template #trigger>
                      <n-button @click.stop size="tiny">
                        {{ t('common.delete') }}
                      </n-button>
                    </template>
                    {{ t('conn.deleteConfirm') }}
                  </n-popconfirm>
                </n-space>
              </template>
              <n-flex align="center" :size="8">
                <n-ellipsis>{{ node.host }}</n-ellipsis>
                <n-tag size="small" :bordered="false">{{ authTag(node) }}</n-tag>
              </n-flex>
            </n-card>
          </n-gi>
        </n-grid>
      </n-spin>
    </n-flex>

    <n-drawer v-model:show="showEditDrawer" style="width: 38.2%" placement="right">
      <n-drawer-content :title="drawerTitle">
        <n-form
            ref="formRef"
            :model="currentNode"
            :rules="formRules"
            label-placement="top"
            style="text-align: left;"
        >
          <n-form-item :label="t('conn.nickname')" path="name">
            <n-input v-model:value="currentNode.name" :placeholder="t('conn.inputNickname')"/>
          </n-form-item>
          <n-form-item :label="t('conn.host')" path="host">
            <n-input v-model:value="currentNode.host" :placeholder="t('conn.inputHost')"/>
          </n-form-item>
          <n-form-item :label="t('conn.authType')" path="authType">
            <n-select v-model:value="currentNode.authType" :options="authOptions"/>
          </n-form-item>
          <template v-if="currentNode.authType !== 'kerberos'">
            <n-form-item :label="t('conn.username')" path="username">
              <n-input v-model:value="currentNode.username" :placeholder="t('conn.inputUsername')"/>
            </n-form-item>
            <n-form-item :label="t('conn.password')" path="password">
              <n-input
                  v-model:value="currentNode.password"
                  type="password"
                  :placeholder="t('conn.inputPassword')"
              />
            </n-form-item>
          </template>
          <template v-else>
            <n-form-item :label="t('conn.principal')" path="principal">
              <n-input v-model:value="currentNode.principal" :placeholder="t('conn.inputPrincipal')"/>
            </n-form-item>
            <n-form-item :label="t('conn.keytab')" path="keytabPath">
              <n-input-group>
                <n-input v-model:value="currentNode.keytabPath" :placeholder="t('conn.inputKeytab')"/>
                <n-button @click="pickFile('keytabPath')">{{ t('conn.browse') }}</n-button>
              </n-input-group>
            </n-form-item>
            <n-form-item :label="t('conn.krb5Config')" path="krb5Config">
              <n-input-group>
                <n-input v-model:value="currentNode.krb5Config" :placeholder="t('conn.inputKrb5')"/>
                <n-button @click="pickFile('krb5Config')">{{ t('conn.browse') }}</n-button>
              </n-input-group>
            </n-form-item>
          </template>

          <n-form-item :label="t('conn.useSSL')" path="useSSL">
            <n-switch :round="false" v-model:value="currentNode.useSSL"/>
          </n-form-item>

          <n-form-item :label="t('conn.skipSSLVerify')" path="skipSSLVerify">
            <n-switch :round="false" v-model:value="currentNode.skipSSLVerify" :disabled="!currentNode.useSSL"/>
          </n-form-item>

          <n-form-item :label="t('conn.caCert')" path="caCert">
            <n-input v-model:value="currentNode.caCert" type="textarea" :disabled="!currentNode.useSSL" :placeholder="t('conn.inputCaCert')"/>
          </n-form-item>

        </n-form>
        <template #footer>
          <n-space justify="end">
            <n-button @click="test_connect" :loading="test_connect_loading">{{ t('conn.testConnection') }}</n-button>
            <n-button @click="showEditDrawer = false">{{ t('common.cancel') }}</n-button>
            <n-button type="primary" @click="saveNode">{{ t('common.save') }}</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script setup>
import { useI18n } from 'vue-i18n'
import {computed, onMounted, ref, shallowRef} from 'vue'
import {useDialog, useMessage} from 'naive-ui'
import {download_file, renderIcon} from "../utils/common";
import {AddFilled, FileDownloadOutlined, FileUploadOutlined, SearchOutlined} from "@vicons/material";
import emitter from "../utils/eventBus";
import {activeConnection} from "../utils/connection";
import {Disconnect, SetConnect, TestClient} from "../../wailsjs/go/service/ESService";
import {GetConfig, OpenFileDialog, SaveConfig} from "../../wailsjs/go/config/AppConfig";

const { t } = useI18n()

const message = useMessage()

const dialog = useDialog()

const esNodes = ref([])
const searchText = ref('')
const searchTerms = computed(() => searchText.value.trim().toLowerCase().split(/\s+/).filter(Boolean))
const searchableNodes = computed(() => esNodes.value.map(node => ({
  node,
  // Keep full values for matching; visual ellipsis never changes them. Do not index passwords.
  text: [node.name, node.host, node.username, node.caCert,
    node.caCert ? t('conn.caCert') : '',
    node.useSSL ? `ssl tls ${t('conn.useSSL')}` : '',
    node.skipSSLVerify ? t('conn.skipSSLVerify') : '',
  ].join(' ').toLowerCase(),
})))
const filteredNodes = computed(() => searchTerms.value.length
  ? searchableNodes.value.filter(({text}) => searchTerms.value.every(term => text.includes(term))).map(({node}) => node)
  : esNodes.value)

const connectedProfile = shallowRef(null)
const selectedNodeId = computed(() => {
  const profile = connectedProfile.value
  if (!activeConnection.value || !profile) return null
  const saved = esNodes.value.find(node => node.id === profile.id)
  return matchesConnection(saved, profile) ? profile.id : null
})

const showEditDrawer = ref(false)

const defaultNode = () => ({
  name: '',
  host: '',
  username: '',
  password: '',
  useSSL: false,
  skipSSLVerify: false,
  caCert: '',
  authType: 'basic',
  principal: '',
  keytabPath: '',
  krb5Config: ''
})

function connectionArgs(node) {
  return [
    node.host,
    node.username || '',
    node.password || '',
    node.caCert || '',
    !!node.useSSL,
    !!node.skipSSLVerify,
    node.authType || 'basic',
    node.principal || '',
    node.keytabPath || '',
    node.krb5Config || '',
  ]
}

function matchesConnection(saved, connected) {
  if (!saved) return false
  const activeArgs = connectionArgs(connected)
  return connectionArgs(saved).every((value, i) => value === activeArgs[i])
}

const authOptions = computed(() => [
  {label: t('conn.authBasic'), value: 'basic'},
  {label: t('conn.authKerberos'), value: 'kerberos'},
])

const formRules = computed(() => {
  const rules = {
    name: {required: true, message: t('conn.inputNickname'), trigger: 'blur'},
    host: {required: true, message: t('conn.inputHost'), trigger: 'blur'},
  }
  if (currentNode.value.authType === 'kerberos') {
    rules.principal = {
      required: true,
      trigger: 'blur',
      validator(_rule, value) {
        const p = String(value || '').trim()
        const parts = p.split('@')
        if (parts.length !== 2 || !parts[0] || !parts[1] || /\s/.test(p)) {
          return new Error(t('conn.principalInvalid'))
        }
        return true
      }
    }
    rules.keytabPath = {required: true, message: t('conn.inputKeytab'), trigger: 'blur'}
  }
  return rules
})

function authTag(node) {
  if (node.authType === 'kerberos') {
    return t('conn.authKerberos')
  }
  if (!node.authType || node.authType === 'basic') {
    return t('conn.authBasic')
  }
  return node.authType
}

async function pickFile(field) {
  const selected = await OpenFileDialog({
    Title: field === 'keytabPath' ? t('conn.pickKeytab') : t('conn.pickKrb5'),
  })
  if (selected) {
    currentNode.value[field] = selected
  }
}

const currentNode = ref(defaultNode())
const isEditing = ref(false)
const spin_loading = ref(false)
const test_connect_loading = ref(false)

const drawerTitle = computed(() => isEditing.value ? t('conn.editTitle') : t('conn.addTitle'))

const formRef = ref(null)

const fileInputRef = ref(null)

onMounted(() => {
  refreshNodeList()
})

const refreshNodeList = async () => {
  spin_loading.value = true
  try {
    const config = await GetConfig()
    esNodes.value = (config.connects || []).filter(node => node.name)
  } catch (e) {
    message.error(e.message)
  } finally {
    spin_loading.value = false
  }
}

function editNode(node) {
  currentNode.value = {
    ...defaultNode(),
    ...node,
    authType: node.authType || 'basic',
    principal: node.principal || '',
    keytabPath: node.keytabPath || '',
    krb5Config: node.krb5Config || '',
  }
  isEditing.value = true
  showEditDrawer.value = true
}

const addNewNode = async () => {
  currentNode.value = defaultNode()
  isEditing.value = false
  showEditDrawer.value = true
}

const saveConnections = async (next) => {
  if (spin_loading.value) return false
  spin_loading.value = true
  try {
    const err = await SaveConfig({connects: next})
    if (err !== "") {
      message.error(t('common.saveFailed', { msg: err }))
      return false
    }
    const session = activeConnection.value
    const profile = connectedProfile.value
    if (session && profile) {
      const saved = next.find(node => node.id === profile.id)
      if (!matchesConnection(saved, profile)) {
        try {
          await Disconnect(session.id)
          if (activeConnection.value?.id === session.id) {
            activeConnection.value = null
            connectedProfile.value = null
            message.info(t('conn.reconnectAfterChange'))
          }
        } catch (e) {
          // The profile was saved, but don't pretend the live session moved.
          message.warning(t('conn.disconnectUnconfirmed', {msg: e.message}))
        }
      } else if (saved.name !== session.name) {
        activeConnection.value = {...session, name: saved.name}
      }
    }
    esNodes.value = next
    return true
  } catch (e) {
    message.error(t('common.saveFailed', { msg: e.message }))
    return false
  } finally {
    spin_loading.value = false
  }
}

const nextConnectionId = (nodes) => nodes.reduce((max, node) => Math.max(max, node.id), 0) + 1

const saveNode = async () => {
  if (!formRef.value || spin_loading.value) return
  try {
    await formRef.value.validate()
  } catch {
    message.error(t('common.fillRequired'))
    return
  }
  const node = {...currentNode.value}
  const next = isEditing.value
    ? esNodes.value.map(existing => existing.id === node.id ? node : existing)
    : [...esNodes.value, {...node, id: nextConnectionId(esNodes.value)}]
  if (await saveConnections(next)) {
    showEditDrawer.value = false
    message.success(t('common.saveSuccess'))
  }
}

const deleteNode = async (id) => {
  if (!await saveConnections(esNodes.value.filter(node => node.id !== id))) return
  message.success(t('common.saveSuccess'))
}

// ==================== 连接配置导出/导入 ====================

const exportConn = () => {
  if (!esNodes.value.length) {
    message.warning(t('conn.exportEmpty'))
    return
  }
  dialog.warning({
    title: t('conn.exportTitle'),
    content: t('conn.exportPwdAsk'),
    positiveText: t('conn.exportWithPassword'),
    negativeText: t('conn.exportWithoutPassword'),
    onPositiveClick: () => doExport(true),
    onNegativeClick: () => doExport(false),
  })
}

const doExport = (includePassword) => {
  const connects = esNodes.value.map(node => {
    const item = {
      name: node.name,
      host: node.host,
      useSSL: !!node.useSSL,
      skipSSLVerify: !!node.skipSSLVerify,
      caCert: node.caCert || '',
      authType: node.authType || 'basic',
      krb5Config: node.krb5Config || '',
    }
    if (node.username) {
      item.username = node.username
    }
    if (includePassword && node.password) {
      item.password = node.password
    }
    if (node.principal) {
      item.principal = node.principal
    }
    if (includePassword && node.keytabPath) {
      item.keytabPath = node.keytabPath
    }
    return item
  })
  const payload = {
    app: 'ES-King',
    type: 'es-king-connections',
    version: 1,
    exportedAt: new Date().toISOString(),
    connects,
  }
  const fileName = `es-king-connections-${new Date().toISOString().slice(0, 19).replace(/[:T]/g, '-')}.json`
  download_file(JSON.stringify(payload, null, 2), fileName, 'application/json;charset=utf-8;')
  message.success(t('conn.exportSuccess', { count: connects.length }))
}

const triggerImport = () => {
  fileInputRef.value?.click()
}

const readAsText = (file) => new Promise((resolve, reject) => {
  const reader = new FileReader()
  reader.onload = () => resolve(reader.result)
  reader.onerror = () => reject(reader.error)
  reader.readAsText(file, 'utf-8')
})

const onImportFileChange = async (e) => {
  const file = e.target.files?.[0]
  e.target.value = ''
  if (!file) {
    return
  }

  let list
  try {
    const data = JSON.parse(await readAsText(file))
    list = Array.isArray(data) ? data : (Array.isArray(data?.connects) ? data.connects : null)
  } catch (err) {
    list = null
  }
  if (!list) {
    message.error(t('conn.importInvalid'))
    return
  }

  const valid = list.filter(node => node && typeof node === 'object'
      && typeof node.name === 'string' && node.name.trim() !== ''
      && typeof node.host === 'string' && node.host.trim() !== '')
  if (!valid.length) {
    message.warning(t('conn.importEmpty'))
    return
  }

  const normalize = (node) => ({
    name: node.name.trim(),
    host: node.host.trim(),
    username: typeof node.username === 'string' ? node.username : '',
    password: typeof node.password === 'string' ? node.password : '',
    useSSL: !!node.useSSL,
    skipSSLVerify: !!node.skipSSLVerify,
    caCert: typeof node.caCert === 'string' ? node.caCert : '',
    authType: typeof node.authType === 'string' ? node.authType : '',
    principal: typeof node.principal === 'string' ? node.principal : '',
    keytabPath: typeof node.keytabPath === 'string' ? node.keytabPath : '',
    krb5Config: typeof node.krb5Config === 'string' ? node.krb5Config : '',
  })

  // 同名连接直接更新覆盖；空字段保留原值（如"不包含密码"导出的文件不会清掉已保存的密码）
  const next = esNodes.value.map(node => ({...node}))
  const byName = new Map(next.map(node => [node.name, node]))
  const toAdd = []
  let updated = 0
  for (const raw of valid) {
    const node = normalize(raw)
    const exist = byName.get(node.name)
    if (exist) {
      exist.host = node.host
      if (node.username) {
        exist.username = node.username
      }
      if (node.password) {
        exist.password = node.password
      }
      if (node.caCert) {
        exist.caCert = node.caCert
      }
      if ('useSSL' in raw) {
        exist.useSSL = node.useSSL
      }
      if ('skipSSLVerify' in raw) {
        exist.skipSSLVerify = node.skipSSLVerify
      }
      if ('authType' in raw) {
        exist.authType = typeof raw.authType === 'string' ? raw.authType : ''
      }
      if (node.principal) {
        exist.principal = node.principal
      }
      if (node.keytabPath) {
        exist.keytabPath = node.keytabPath
      }
      if ('krb5Config' in raw) {
        exist.krb5Config = typeof raw.krb5Config === 'string' ? raw.krb5Config : ''
      }
      updated += 1
    } else {
      if (!('authType' in raw) || node.authType === '') {
        node.authType = 'basic'
      }
      byName.set(node.name, node)
      toAdd.push(node)
    }
  }

  let nextId = nextConnectionId(next)
  for (const node of toAdd) {
    next.push({...node, id: nextId++})
  }
  if (!await saveConnections(next)) return
  if (toAdd.length) {
    message.success(t('conn.importSuccess', { count: toAdd.length, updated }))
  } else {
    message.success(t('conn.importNoNew', { count: updated }))
  }
}

const test_connect = async () => {
  formRef.value?.validate(async (errors) => {
    if (!errors) {

      test_connect_loading.value = true
      try {
        const res = await TestClient(...connectionArgs(currentNode.value))
        if (res !== "") {
          message.error(t('conn.connectFailed', { msg: res }))
        } else {
          message.success(t('conn.connectSuccess'))
        }
      } catch (e) {
        message.error(e.message)
      }
      test_connect_loading.value = false

    } else {
      message.error(t('common.fillRequired'))
    }
  })
}
const selectNode = async (node) => {
  if (spin_loading.value) return
  spin_loading.value = true
  const args = connectionArgs(node)
  try {
    const result = await SetConnect(node.name, ...args)
    if (result.err !== "") {
      message.error(t('conn.connectFailed', { msg: result.err }))
      return
    }
    connectedProfile.value = {...node}
    activeConnection.value = {id: result.connectionId, name: node.name, host: node.host}
    message.success(t('conn.connectSuccess'))
    emitter.emit('menu_select', "节点")
    emitter.emit('selectNode', node)
  } catch (e) {
    message.error(e.message)
  } finally {
    spin_loading.value = false
  }
}
</script>

<style>

.lightTheme .conn_card {
  background-color: #fafafc
}

/* 连接卡片可点击的视觉反馈 */
.conn_card {
  cursor: pointer;
  transition: border-color .2s ease, box-shadow .2s ease, transform .2s ease;
}

.conn_card:hover {
  border-color: #36ad6a;
  box-shadow: 0 4px 14px rgba(24, 160, 88, .25);
  transform: translateY(-2px);
}

.conn_card:active {
  transform: translateY(0);
}

/* 当前已连接的集群卡片 */
.conn_card.conn_card_selected,
.conn_card.conn_card_selected:hover {
  border-color: #18a058;
  box-shadow: 0 0 0 1px #18a058 inset, 0 4px 14px rgba(24, 160, 88, .3);
}

.lightTheme .conn_card.conn_card_selected {
  background-color: rgba(24, 160, 88, .05);
}

.conn-search-input {
  flex: 1 1 240px;
  min-width: 0;
  max-width: 380px;
}

.conn_card .n-card-header {
  flex-wrap: nowrap;
  column-gap: 8px;
}

.conn_card .n-card-header__main {
  min-width: 0;
}

.conn_card .n-card-header__extra {
  flex: none;
}
</style>
