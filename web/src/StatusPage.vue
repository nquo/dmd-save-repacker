<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import Button from 'primevue/button'

interface Counters {
  uploads: number
  downloads: number
  edits: number
  upload_errors: number
  session_opens: number
}

interface DailyStats extends Counters { day: string }
interface VersionStats { version: number; uploads: number }
interface Status {
  totals: Counters
  active_sessions: number
  last_activity: number | null
  tracking_since: number
  database_bytes: number
  uptime_seconds: number
  daily: DailyStats[]
  versions: VersionStats[]
}

const stats = ref<Status>()
const loading = ref(false)
const error = ref('')
const updated = ref<Date>()
let timer: ReturnType<typeof setInterval> | undefined
let controller: AbortController | undefined

const metrics = computed(() => {
  if (!stats.value) return []
  const { totals, active_sessions } = stats.value
  return [
    { label: 'Total uploads', value: totals.uploads },
    { label: 'Downloads', value: totals.downloads },
    { label: 'Saved changes', value: totals.edits },
    { label: 'Active sessions', value: active_sessions },
    { label: 'Session opens', value: totals.session_opens },
    { label: 'Failed uploads', value: totals.upload_errors },
  ]
})

const series = [
  { key: 'uploads', label: 'Uploads' },
  { key: 'downloads', label: 'Downloads' },
  { key: 'edits', label: 'Saved changes' },
] as const
const peak = computed(() => Math.max(1, ...(stats.value?.daily.flatMap(day =>
  series.map(item => day[item.key])) ?? [])))

function formatDate(seconds: number | null) {
  return seconds === null ? 'No activity yet' : new Date(seconds * 1000).toLocaleString()
}

function formatBytes(bytes: number) {
  if (bytes >= 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
  return (bytes / 1024).toFixed(1) + ' KB'
}

function formatUptime(seconds: number) {
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor(seconds / 3600) % 24
  const minutes = Math.floor(seconds / 60) % 60
  return (days ? days + 'd ' : '') + (hours ? hours + 'h ' : '') + minutes + 'm'
}

async function refresh() {
  if (loading.value) return
  loading.value = true
  error.value = ''
  controller = new AbortController()
  try {
    const response = await fetch('/api/status', { signal: controller.signal })
    if (!response.ok) throw new Error('Could not load service statistics.')
    stats.value = await response.json()
    updated.value = new Date()
  } catch (err) {
    if (!(err instanceof DOMException && err.name === 'AbortError')) {
      error.value = err instanceof Error ? err.message : 'Could not load service statistics.'
    }
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  refresh()
  timer = setInterval(refresh, 30_000)
})
onUnmounted(() => {
  clearInterval(timer)
  controller?.abort()
})
</script>

<template>
  <main class="status-page">
    <div class="status-heading">
      <div><h1>Service status</h1><p>Usage and activity of the save editor.</p></div>
      <Button label="Refresh" severity="secondary" outlined :loading="loading" @click="refresh" />
    </div>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <p v-if="loading && !stats" class="status" role="status">Loading statistics…</p>
    <template v-if="stats">
      <div class="status-metrics">
        <section v-for="metric in metrics" :key="metric.label" class="status-card">
          <h2>{{ metric.label }}</h2><strong>{{ metric.value.toLocaleString() }}</strong>
        </section>
      </div>
      <section class="status-card activity-card">
        <div class="activity-heading"><h2>Activity over the last 30 days</h2><span>UTC</span></div>
        <div class="chart-legend">
          <span v-for="item in series" :key="item.key"><i :class="'chart-' + item.key"></i>{{ item.label }}</span>
        </div>
        <div class="activity-scroll">
          <div class="activity-chart" aria-label="Daily uploads, downloads and saved changes">
            <div v-for="day in stats.daily" :key="day.day" class="chart-day"
              :title="day.day + ': ' + series.map(item => item.label + ' ' + day[item.key]).join(', ')">
              <div class="chart-bars">
                <div v-for="item in series" :key="item.key" class="chart-bar" :class="'chart-' + item.key"
                  :style="{ height: day[item.key] / peak * 100 + '%' }"></div>
              </div>
              <span v-if="Number(day.day.slice(-2)) % 5 === 0 || day === stats.daily[0]">{{ day.day.slice(5) }}</span>
            </div>
          </div>
        </div>
        <details class="daily-details">
          <summary>Daily totals</summary>
          <div class="status-table-scroll">
            <table class="status-table">
              <thead><tr><th>Date (UTC)</th><th>Uploads</th><th>Downloads</th><th>Edits</th><th>Errors</th><th>Opens</th></tr></thead>
              <tbody><tr v-for="day in [...stats.daily].reverse()" :key="day.day"><td>{{ day.day }}</td><td>{{ day.uploads }}</td><td>{{ day.downloads }}</td><td>{{ day.edits }}</td><td>{{ day.upload_errors }}</td><td>{{ day.session_opens }}</td></tr></tbody>
            </table>
          </div>
        </details>
      </section>
      <div class="status-bottom">
        <section class="status-card">
          <h2>Service information</h2>
          <dl class="status-info">
            <dt>Status</dt><dd><span class="online-dot"></span> Operational</dd>
            <dt>Uptime</dt><dd>{{ formatUptime(stats.uptime_seconds) }}</dd>
            <dt>Last activity</dt><dd>{{ formatDate(stats.last_activity) }}</dd>
            <dt>Database size</dt><dd>{{ formatBytes(stats.database_bytes) }}</dd>
            <dt>Tracking since</dt><dd>{{ formatDate(stats.tracking_since) }}</dd>
          </dl>
        </section>
        <section class="status-card">
          <h2>Save format versions</h2>
          <p v-if="!stats.versions.length">No save versions recorded yet.</p>
          <dl v-else class="status-info">
            <template v-for="version in stats.versions" :key="version.version">
              <dt>Version {{ version.version }}</dt><dd>{{ version.uploads.toLocaleString() }} uploads</dd>
            </template>
          </dl>
        </section>
      </div>
      <p class="status-footnote">Counts reflect recorded actions since statistics were enabled. Active sessions include existing unexpired saves. <span v-if="updated">Updated {{ updated.toLocaleTimeString() }}.</span></p>
    </template>
  </main>
</template>
