<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted, nextTick } from 'vue'
import { ElMessageBox, ElMessage } from 'element-plus'
import type { SSHServer, ServerDetail, NewServerForm, ServerStats } from '@/types'
import { EventsOn } from '../wailsjs/runtime/runtime'
import { GetServers, AddServer, RemoveServer, GetServerStats, UpdateServer } from '../wailsjs/go/app/App'

const servers = ref<SSHServer[]>([])
const serverStatsMap = ref<Map<string, ServerStats>>(new Map())
const selectedServerForDetail = ref<SSHServer | null>(null)
const showDetailModal = ref(false)
const showAddModal = ref(false)
const showEditModal = ref(false)
const serverDetail = reactive<ServerDetail>({
  server: null,
  stats: null,
  error: ''
})
const detailLoading = ref(false)
const formErrors = reactive<Record<string, string>>({})
const listBodyRef = ref<HTMLElement | null>(null)
const panelBodyRef = ref<HTMLElement | null>(null)
let refreshInterval: ReturnType<typeof setInterval> | null = null
let detailRefreshInterval: ReturnType<typeof setInterval> | null = null
let isScrolling = false

const newServer = reactive<NewServerForm>({
  name: '',
  host: '',
  port: 22,
  user: 'root',
  password: ''
})

const editServer = reactive<NewServerForm & { id: string }>({
  id: '',
  name: '',
  host: '',
  port: 22,
  user: 'root',
  password: ''
})

const getStatusText = (status: string): string => {
  const statusMap: Record<string, string> = {
    online: '在线',
    offline: '离线',
    unknown: '未知'
  }
  return statusMap[status] || status
}

const loadServers = async (): Promise<void> => {
  try {
    const result = await GetServers()
    servers.value = (result || []) as SSHServer[]
  } catch (error) {
    console.error('加载服务器列表失败:', error)
  }
}

const openAddModal = (): void => {
  Object.assign(newServer, {
    name: '',
    host: '',
    port: 22,
    user: 'root',
    password: ''
  })
  Object.keys(formErrors).forEach(key => formErrors[key] = '')
  showAddModal.value = true
}

const closeAddModal = (): void => {
  showAddModal.value = false
}

const validateAddForm = (): boolean => {
  Object.keys(formErrors).forEach(key => formErrors[key] = '')
  let valid = true
  
  if (!newServer.name.trim()) {
    formErrors.name = '请输入服务器名称'
    valid = false
  }
  if (!newServer.host.trim()) {
    formErrors.host = '请输入主机地址'
    valid = false
  }
  if (!newServer.password) {
    formErrors.password = '请输入密码'
    valid = false
  }
  
  return valid
}

const getErrorMessage = (error: unknown): string => {
  if (error instanceof Error) {
    return error.message
  }
  if (typeof error === 'string') {
    return error
  }
  if (error && typeof error === 'object') {
    const e = error as Record<string, unknown>
    if (e.message) return String(e.message)
    if (e.error) return String(e.error)
    if (e.msg) return String(e.msg)
  }
  return '未知错误'
}

const handleAddServer = async (): Promise<void> => {
  if (!validateAddForm()) {
    return
  }

  try {
    await AddServer(
      newServer.name,
      newServer.host,
      newServer.port,
      newServer.user,
      newServer.password
    )
    closeAddModal()
    ElMessage.success('服务器添加成功')
    await loadServers()
  } catch (error: unknown) {
    ElMessage.error('添加服务器失败: ' + getErrorMessage(error))
  }
}

const openEditModal = (server: SSHServer): void => {
  editServer.id = server.id
  editServer.name = server.name
  editServer.host = server.host
  editServer.port = server.port
  editServer.user = server.user
  editServer.password = ''
  Object.keys(formErrors).forEach(key => formErrors[key] = '')
  showEditModal.value = true
}

const closeEditModal = (): void => {
  showEditModal.value = false
}

const validateEditForm = (): boolean => {
  Object.keys(formErrors).forEach(key => formErrors[key] = '')
  let valid = true
  
  if (!editServer.name.trim()) {
    formErrors.name = '请输入服务器名称'
    valid = false
  }
  if (!editServer.host.trim()) {
    formErrors.host = '请输入主机地址'
    valid = false
  }
  
  return valid
}

const handleUpdateServer = async (): Promise<void> => {
  if (!validateEditForm()) {
    return
  }

  try {
    await UpdateServer(
      editServer.id,
      editServer.name,
      editServer.host,
      editServer.port,
      editServer.user,
      editServer.password
    )
    closeEditModal()
    ElMessage.success('服务器更新成功')
    await loadServers()
  } catch (error: unknown) {
    ElMessage.error('更新服务器失败: ' + getErrorMessage(error))
  }
}

const handleRemoveServer = async (id: string): Promise<void> => {
  try {
    await ElMessageBox.confirm('确定要删除这台服务器吗？', '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning'
    })
  } catch {
    return
  }

  try {
    await RemoveServer(id)
    servers.value = servers.value.filter(s => s.id !== id)
    serverStatsMap.value.delete(id)
    ElMessage.success('服务器已删除')
  } catch (error: unknown) {
    ElMessage.error('删除服务器失败: ' + getErrorMessage(error))
  }
}

const refreshAllStats = async (): Promise<void> => {
  for (const server of servers.value) {
    try {
      const detail = await GetServerStats(server.id) as ServerDetail
      if (detail.stats) {
        serverStatsMap.value.set(server.id, detail.stats)
      }
      if (detail.server) {
        const idx = servers.value.findIndex(s => s.id === detail.server!.id)
        if (idx !== -1) {
          servers.value[idx] = { ...detail.server } as SSHServer
        }
      }
    } catch (error) {
      console.error(`获取服务器 ${server.name} 状态失败:`, error)
    }
  }
}

const openDetailModal = async (server: SSHServer): Promise<void> => {
  selectedServerForDetail.value = server
  showDetailModal.value = true
  await refreshDetailStats()
  detailRefreshInterval = setInterval(refreshDetailStats, 2000)
}

const closeDetailModal = (): void => {
  if (detailRefreshInterval) {
    clearInterval(detailRefreshInterval)
    detailRefreshInterval = null
  }
  showDetailModal.value = false
  selectedServerForDetail.value = null
  serverDetail.server = null
  serverDetail.stats = null
  serverDetail.error = ''
}

const refreshDetailStats = async (): Promise<void> => {
  if (!selectedServerForDetail.value) return
  detailLoading.value = true
  try {
    const detail = await GetServerStats(selectedServerForDetail.value.id) as ServerDetail
    serverDetail.server = detail.server
    serverDetail.stats = detail.stats
    serverDetail.error = detail.error || ''
    
    if (detail.server) {
      selectedServerForDetail.value = detail.server as SSHServer
      const idx = servers.value.findIndex(s => s.id === detail.server!.id)
      if (idx !== -1) {
        servers.value[idx] = { ...detail.server } as SSHServer
      }
    }
  } catch (error: unknown) {
    console.error('获取服务器状态失败:', error)
    serverDetail.error = (error as Error).message
    serverDetail.stats = null
  } finally {
    detailLoading.value = false
  }
}

const updateServerInList = (updatedServer: SSHServer): void => {
  const idx = servers.value.findIndex(s => s.id === updatedServer.id)
  if (idx !== -1) {
    servers.value[idx] = { ...updatedServer }
  }
}

const getServerStats = (serverId: string): ServerStats | undefined => {
  return serverStatsMap.value.get(serverId)
}

const getUsageClass = (percent: string): string => {
  const value = parseFloat(percent)
  if (isNaN(value)) return ''
  if (value >= 80) return 'usage-critical'
  if (value >= 60) return 'usage-warning'
  return 'usage-normal'
}

const syncScroll = (source: 'list' | 'panel') => {
  if (isScrolling) return
  isScrolling = true
  
  if (source === 'list' && listBodyRef.value && panelBodyRef.value) {
    const scrollPercent = listBodyRef.value.scrollTop / (listBodyRef.value.scrollHeight - listBodyRef.value.clientHeight)
    panelBodyRef.value.scrollTop = scrollPercent * (panelBodyRef.value.scrollHeight - panelBodyRef.value.clientHeight)
  } else if (source === 'panel' && listBodyRef.value && panelBodyRef.value) {
    const scrollPercent = panelBodyRef.value.scrollTop / (panelBodyRef.value.scrollHeight - panelBodyRef.value.clientHeight)
    listBodyRef.value.scrollTop = scrollPercent * (listBodyRef.value.scrollHeight - listBodyRef.value.clientHeight)
  }
  
  nextTick(() => {
    isScrolling = false
  })
}

onMounted(async () => {
  await loadServers()
  await refreshAllStats()
  
  refreshInterval = setInterval(refreshAllStats, 2000)
  
  EventsOn('server-status-update', (server: unknown) => {
    updateServerInList(server as SSHServer)
  })
  
  EventsOn('server-added', () => {
    loadServers()
  })
  
  EventsOn('server-removed', (id: unknown) => {
    servers.value = servers.value.filter(s => s.id !== id)
    serverStatsMap.value.delete(id as string)
  })

  EventsOn('server-updated', () => {
    loadServers()
  })
})

onUnmounted(() => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
  }
  if (detailRefreshInterval) {
    clearInterval(detailRefreshInterval)
  }
})
</script>

<template>
  <div class="app-container">
    <nav class="navbar">
      <div class="navbar-brand">
        <span class="brand-icon">🖥️</span>
        <span class="brand-text">SSH 状态监控</span>
      </div>
      <div class="navbar-actions">
        <button class="btn btn-primary" @click="openAddModal">
          <span class="btn-icon">+</span> 添加服务器
        </button>
      </div>
    </nav>

    <div class="main-content">
      <div v-if="servers.length === 0" class="empty-state">
        <div class="empty-icon">📡</div>
        <h3>暂无服务器</h3>
        <p>点击上方"添加服务器"按钮开始监控</p>
      </div>

      <div v-else class="monitor-layout">
        <div class="server-list">
          <div class="list-header">
            <span>主机列表</span>
            <span class="server-count">{{ servers.length }} 台</span>
          </div>
          <div class="list-body" ref="listBodyRef" @scroll="syncScroll('list')">
            <div 
              v-for="server in servers" 
              :key="server.id" 
              class="server-item"
            >
              <div class="server-main-info">
                <span class="server-name">{{ server.name }}</span>
                <span class="server-ip">{{ server.host }}:{{ server.port }}</span>
              </div>
              <span :class="['status-dot', `status-${server.status}`]"></span>
            </div>
          </div>
        </div>

        <div class="status-panel">
          <div class="panel-header">
            <div class="panel-col panel-col-status">CPU</div>
            <div class="panel-col panel-col-status">内存</div>
            <div class="panel-col panel-col-status">磁盘</div>
            <div class="panel-col panel-col-status">负载</div>
            <div class="panel-col panel-col-status">状态</div>
            <div class="panel-col panel-col-action">操作</div>
          </div>
          
          <div class="panel-body" ref="panelBodyRef" @scroll="syncScroll('panel')">
            <div 
              v-for="server in servers" 
              :key="server.id" 
              class="panel-row"
              :class="{ 'selected': selectedServerForDetail?.id === server.id }"
              @click="openDetailModal(server)"
            >
              <div class="panel-col panel-col-status">
                <span 
                  v-if="getServerStats(server.id)" 
                  class="stat-cell"
                  :class="getUsageClass(getServerStats(server.id)!.cpuPercent)"
                >
                  {{ getServerStats(server.id)!.cpuPercent }}
                </span>
                <span v-else class="stat-cell stat-loading">-</span>
              </div>
              <div class="panel-col panel-col-status">
                <span 
                  v-if="getServerStats(server.id)" 
                  class="stat-cell"
                  :class="getUsageClass(getServerStats(server.id)!.memPercent)"
                >
                  {{ getServerStats(server.id)!.memPercent }}
                </span>
                <span v-else class="stat-cell stat-loading">-</span>
              </div>
              <div class="panel-col panel-col-status">
                <span 
                  v-if="getServerStats(server.id)" 
                  class="stat-cell"
                  :class="getUsageClass(getServerStats(server.id)!.diskPercent)"
                >
                  {{ getServerStats(server.id)!.diskPercent }}
                </span>
                <span v-else class="stat-cell stat-loading">-</span>
              </div>
              <div class="panel-col panel-col-status">
                <span 
                  v-if="getServerStats(server.id)" 
                  class="stat-cell"
                >
                  {{ getServerStats(server.id)!.loadAvg }}
                </span>
                <span v-else class="stat-cell stat-loading">-</span>
              </div>
              <div class="panel-col panel-col-status">
                <span :class="['status-badge', `status-${server.status}`]">
                  {{ getStatusText(server.status) }}
                </span>
              </div>
              <div class="panel-col panel-col-action" @click.stop>
                <button class="btn btn-sm btn-edit" @click="openEditModal(server)">编辑</button>
                <button class="btn btn-sm btn-danger" @click="handleRemoveServer(server.id)">删除</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="showAddModal" class="modal-overlay" @click.self="closeAddModal">
      <div class="modal-content modal-small">
        <div class="modal-header">
          <h2>添加服务器</h2>
          <button class="modal-close" @click="closeAddModal">&times;</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label class="required">服务器名称</label>
            <input 
              v-model="newServer.name" 
              type="text" 
              placeholder="例如: 生产服务器"
              :class="{ 'error': formErrors.name }"
            />
            <div v-if="formErrors.name" class="form-error">{{ formErrors.name }}</div>
          </div>
          <div class="form-group">
            <label class="required">主机地址</label>
            <input 
              v-model="newServer.host" 
              type="text" 
              placeholder="例如: 192.168.1.100"
              :class="{ 'error': formErrors.host }"
            />
            <div v-if="formErrors.host" class="form-error">{{ formErrors.host }}</div>
          </div>
          <div class="form-row-inline">
            <div class="form-group">
              <label>SSH 端口</label>
              <input v-model.number="newServer.port" type="number" placeholder="22" />
            </div>
            <div class="form-group">
              <label>用户名</label>
              <input v-model="newServer.user" type="text" placeholder="root" />
            </div>
          </div>
          <div class="form-group">
            <label class="required">密码</label>
            <input 
              v-model="newServer.password" 
              type="password" 
              placeholder="SSH 登录密码"
              :class="{ 'error': formErrors.password }"
            />
            <div v-if="formErrors.password" class="form-error">{{ formErrors.password }}</div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-secondary" @click="closeAddModal">取消</button>
          <button class="btn btn-primary" @click="handleAddServer">添加</button>
        </div>
      </div>
    </div>

    <div v-if="showEditModal" class="modal-overlay" @click.self="closeEditModal">
      <div class="modal-content modal-small">
        <div class="modal-header">
          <h2>编辑服务器</h2>
          <button class="modal-close" @click="closeEditModal">&times;</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label class="required">服务器名称</label>
            <input 
              v-model="editServer.name" 
              type="text" 
              placeholder="例如: 生产服务器"
              :class="{ 'error': formErrors.name }"
            />
            <div v-if="formErrors.name" class="form-error">{{ formErrors.name }}</div>
          </div>
          <div class="form-group">
            <label class="required">主机地址</label>
            <input 
              v-model="editServer.host" 
              type="text" 
              placeholder="例如: 192.168.1.100"
              :class="{ 'error': formErrors.host }"
            />
            <div v-if="formErrors.host" class="form-error">{{ formErrors.host }}</div>
          </div>
          <div class="form-row-inline">
            <div class="form-group">
              <label>SSH 端口</label>
              <input v-model.number="editServer.port" type="number" placeholder="22" />
            </div>
            <div class="form-group">
              <label>用户名</label>
              <input v-model="editServer.user" type="text" placeholder="root" />
            </div>
          </div>
          <div class="form-group">
            <label>密码（留空则不修改）</label>
            <input v-model="editServer.password" type="password" placeholder="输入新密码" />
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-secondary" @click="closeEditModal">取消</button>
          <button class="btn btn-primary" @click="handleUpdateServer">保存</button>
        </div>
      </div>
    </div>

    <div v-if="showDetailModal" class="modal-overlay" @click.self="closeDetailModal">
      <div class="modal-content">
        <div class="modal-header">
          <h2>{{ selectedServerForDetail?.name }}</h2>
          <span :class="['status-badge', `status-${selectedServerForDetail?.status}`]">
            {{ getStatusText(selectedServerForDetail?.status || 'unknown') }}
          </span>
          <button class="modal-close" @click="closeDetailModal">&times;</button>
        </div>

        <div class="modal-subtitle">
          {{ selectedServerForDetail?.host }}:{{ selectedServerForDetail?.port }} | 用户: {{ selectedServerForDetail?.user }}
        </div>

        <div v-if="detailLoading && !serverDetail.stats" class="loading">
          <div class="spinner"></div>
          <p>正在获取服务器状态...</p>
        </div>

        <div v-else-if="serverDetail.error && !serverDetail.stats" class="error-state">
          <h3>连接失败</h3>
          <p>{{ serverDetail.error }}</p>
          <button class="btn btn-primary" @click="refreshDetailStats">重试</button>
        </div>

        <div v-else class="detail-grid">
          <div class="detail-item">
            <div class="detail-icon">🖥️</div>
            <div class="detail-info">
              <div class="detail-label">CPU 使用率</div>
              <div class="detail-value" :class="getUsageClass(serverDetail.stats?.cpuPercent || '')">
                {{ serverDetail.stats?.cpuPercent || 'N/A' }}
              </div>
            </div>
          </div>

          <div class="detail-item">
            <div class="detail-icon">💾</div>
            <div class="detail-info">
              <div class="detail-label">内存使用</div>
              <div class="detail-value" :class="getUsageClass(serverDetail.stats?.memPercent || '')">
                {{ serverDetail.stats?.memPercent || 'N/A' }}
              </div>
              <div class="detail-sub">{{ serverDetail.stats?.memUsed }} / {{ serverDetail.stats?.memTotal }}</div>
            </div>
          </div>

          <div class="detail-item">
            <div class="detail-icon">💿</div>
            <div class="detail-info">
              <div class="detail-label">磁盘使用</div>
              <div class="detail-value" :class="getUsageClass(serverDetail.stats?.diskPercent || '')">
                {{ serverDetail.stats?.diskPercent || 'N/A' }}
              </div>
              <div class="detail-sub">{{ serverDetail.stats?.diskUsed }} / {{ serverDetail.stats?.diskTotal }}</div>
            </div>
          </div>

          <div class="detail-item">
            <div class="detail-icon">⚡</div>
            <div class="detail-info">
              <div class="detail-label">系统负载</div>
              <div class="detail-value">{{ serverDetail.stats?.loadAvg || 'N/A' }}</div>
            </div>
          </div>

          <div class="detail-item">
            <div class="detail-icon">⏱️</div>
            <div class="detail-info">
              <div class="detail-label">运行时间</div>
              <div class="detail-value detail-value-small">{{ serverDetail.stats?.uptime || 'N/A' }}</div>
            </div>
          </div>

          <div class="detail-item">
            <div class="detail-icon">🌐</div>
            <div class="detail-info">
              <div class="detail-label">网络流量</div>
              <div class="detail-sub">
                <span>↓ {{ serverDetail.stats?.netRx || 'N/A' }}</span>
                <span>↑ {{ serverDetail.stats?.netTx || 'N/A' }}</span>
              </div>
            </div>
          </div>
        </div>

        <div class="modal-footer">
          <button class="btn btn-primary" @click="refreshDetailStats" :disabled="detailLoading">
            {{ detailLoading ? '刷新中...' : '刷新状态' }}
          </button>
          <button class="btn btn-secondary" @click="closeDetailModal">关闭</button>
        </div>
      </div>
    </div>
  </div>
</template>
