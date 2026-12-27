<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import Button from 'primevue/button'
import RawViewer from './RawViewer.vue'
import VisualEditor from './VisualEditor.vue'
import StatusPage from './StatusPage.vue'
import { version } from '../package.json'

interface Session {
  id: string
  filename: string
  json: string
}

const fileInput = ref<HTMLInputElement>()
const session = ref<Session>()
const sessionId = ref('')
const statusPage = ref(/^\/status\/?$/.test(location.pathname))
const busy = ref(false)
const dragging = ref(false)
const error = ref('')
const copied = ref(false)
const tab = ref<'raw' | 'visual'>('raw')
const savedJSON = ref('')
const saving = ref(false)
const downloading = ref(false)
const dirty = computed(() => !!session.value && session.value.json !== savedJSON.value)

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(url, options)
  const data = await response.json()
  if (!response.ok) throw new Error(data.error || 'Something went wrong.')
  return data as T
}

async function loadPage() {
  statusPage.value = /^\/status\/?$/.test(location.pathname)
  const id = location.pathname.match(/^\/editor\/([^/]+)\/?$/)?.[1] ?? ''
  sessionId.value = id
  session.value = undefined
  savedJSON.value = ''
  error.value = ''
  copied.value = false
  tab.value = 'raw'
  if (!id) return
  busy.value = true
  try {
    session.value = await request<Session>('/api/sessions/' + encodeURIComponent(id) + '/save')
    savedJSON.value = session.value.json
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Could not load the session.'
  } finally {
    busy.value = false
  }
}

async function upload(file?: File) {
  if (!file || busy.value) return
  error.value = ''
  if (!file.name.toLowerCase().endsWith('.sav')) {
    error.value = 'Please select a .sav file.'
    return
  }
  if (file.size > 16 * 1024 * 1024) {
    error.value = 'The maximum file size is 16 MB.'
    return
  }
  busy.value = true
  try {
    const data = new FormData()
    data.append('file', file)
    const result = await request<{ id: string }>('/api/sessions', { method: 'POST', body: data })
    history.pushState({}, '', '/editor/' + result.id)
    await loadPage()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Could not upload the file.'
  } finally {
    busy.value = false
    if (fileInput.value) fileInput.value.value = ''
  }
}

function selectFile(event: Event) {
  upload((event.target as HTMLInputElement).files?.[0])
}

function dropFile(event: DragEvent) {
  dragging.value = false
  upload(event.dataTransfer?.files[0])
}

function home() {
  if (dirty.value && !window.confirm('Discard unsaved changes?')) return
  history.pushState({}, '', '/')
  loadPage()
}

function changeJSON(source: string) {
  if (session.value) session.value.json = source
}

async function saveChanges(): Promise<boolean> {
  if (!session.value || saving.value) return false
  if (!dirty.value) return true
  const id = session.value.id
  const source = session.value.json
  saving.value = true
  error.value = ''
  try {
    await request('/api/sessions/' + encodeURIComponent(id) + '/save', {
      method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: source,
    })
    if (session.value?.id === id) savedJSON.value = source
    return true
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Could not save changes.'
    return false
  } finally {
    saving.value = false
  }
}

async function downloadSave() {
  if (downloading.value || !session.value) return
  const id = session.value.id
  const filename = session.value.filename
  downloading.value = true
  error.value = ''
  try {
    if (!await saveChanges()) return
    const response = await fetch('/api/sessions/' + encodeURIComponent(id) + '/download')
    if (!response.ok) throw new Error((await response.json()).error || 'Could not download save.')
    const url = URL.createObjectURL(await response.blob())
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    link.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Could not download save.'
  } finally {
    downloading.value = false
  }
}

function beforeUnload(event: BeforeUnloadEvent) {
  if (dirty.value) {
    event.preventDefault()
    event.returnValue = ''
  }
}

async function copyLink() {
  try {
    await navigator.clipboard.writeText(location.href)
    copied.value = true
  } catch {
    error.value = 'Copy the session URL from your browser address bar.'
  }
}

onMounted(() => {
  loadPage()
  window.addEventListener('popstate', loadPage)
  window.addEventListener('beforeunload', beforeUnload)
})
onUnmounted(() => {
  window.removeEventListener('popstate', loadPage)
  window.removeEventListener('beforeunload', beforeUnload)
})
</script>

<template>
  <div class="app dark">
    <header class="topbar">
      <button class="brand" @click="home">
        <span class="brand-mark" aria-hidden="true">✦</span>
        <span>Death Must Die <small>Save editor</small></span>
      </button>
      <div class="header-actions">
        <a href="/status" class="status-link" :aria-current="statusPage ? 'page' : undefined">Status</a>
        <Button v-if="sessionId" label="New upload" severity="secondary" outlined @click="home" />
      </div>
    </header>

    <StatusPage v-if="statusPage" />
    <main v-else-if="!sessionId" class="upload-page">
      <div class="intro">
        <h1>Open your save.</h1>
        <p>Upload your Death Must Die save file to inspect its contents.</p>
      </div>
      <section class="dropzone" :class="{ dragging }"
        @dragover.prevent="dragging = true" @dragleave.prevent="dragging = false" @drop.prevent="dropFile">
        <div class="file-symbol" aria-hidden="true">↥</div>
        <h2>{{ busy ? 'Unpacking save…' : 'Drop your save file here' }}</h2>
        <p>or select a file from your device</p>
        <input ref="fileInput" type="file" accept=".sav" hidden @change="selectFile" />
        <Button label="Choose file" :loading="busy" @click="fileInput?.click()" />
        <small>.sav files · up to 16 MB</small>
      </section>
      <p v-if="error" role="alert" class="error">{{ error }}</p>
      <p class="footnote">Your session is saved for 7 days. Keep its link to return later.</p>
      <section class="save-locations">
        <h2>Where to find your save file</h2>
        <dl>
          <dt>macOS</dt>
          <dd><code>~/Library/Application Support/com.Realm-Archive.Death-Must-Die/Saves/Slot_0.sav</code></dd>
          <dt>Windows</dt>
          <dd><code>\Appdata\LocalLow\Realm Archive\Death Must Die\Saves\Slot_0.sav</code></dd>
        </dl>
      </section>
    </main>

    <main v-else class="editor-page">
      <p v-if="busy" role="status" class="status">Loading save…</p>
      <p v-if="error" role="alert" class="error">{{ error }}</p>
      <template v-if="session">
        <div class="editor-heading">
          <div><p class="eyebrow">Save file</p><h1>{{ session.filename }}</h1></div>
          <div class="editor-actions">
            <span class="save-status" :class="{ 'unsaved-status': dirty }">{{ dirty ? 'Unsaved changes' : 'Saved' }}</span>
            <Button :label="copied ? 'Link copied' : 'Copy session link'" severity="secondary" outlined @click="copyLink" />
            <Button label="Save changes" severity="secondary" outlined :disabled="!dirty || downloading" :loading="saving" @click="saveChanges" />
            <Button label="Download .sav" :loading="downloading" :disabled="saving" @click="downloadSave" />
          </div>
        </div>
        <div class="editor-panel">
          <div class="tabs" role="tablist" aria-label="Editor mode">
            <button role="tab" :aria-selected="tab === 'raw'" :class="{ active: tab === 'raw' }" @click="tab = 'raw'">Raw</button>
            <button role="tab" :aria-selected="tab === 'visual'" :class="{ active: tab === 'visual' }" @click="tab = 'visual'">Visual</button>
          </div>
          <RawViewer v-if="tab === 'raw'" :source="session.json" />
          <VisualEditor v-else :source="session.json" :disabled="saving || downloading" @change="changeJSON" />
        </div>
      </template>
    </main>
    <footer class="app-footer">
      <span>Version {{ version }}</span>
      <a href="https://github.com/nquo/dmd-save-repacker" target="_blank" rel="noopener noreferrer">GitHub</a>
    </footer>
  </div>
</template>
