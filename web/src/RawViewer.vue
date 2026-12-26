<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import Tree from 'primevue/tree'
import { discoverSections, prettify, type JsonSection } from './jsonSections'

const props = defineProps<{ source: string }>()
const root = computed(() => discoverSections(props.source))
const selectedKey = ref('root')
const selectionKeys = ref<Record<string, boolean>>({ root: true })
const expandedKeys = ref<Record<string, boolean>>({ root: true })
const sections = computed(() => {
  const result = new Map<string, JsonSection>()
  const pending = [root.value]
  while (pending.length) {
    const section = pending.pop()!
    result.set(section.key, section)
    pending.push(...section.children)
  }
  return result
})
const selected = computed(() => sections.value.get(selectedKey.value) ?? root.value)
const formatted = computed(() => prettify(selected.value.source))
const lineCount = computed(() => formatted.value.split('\n').length)
const copyStatus = ref('')
const search = ref('')
const activeMatch = ref(0)
const jsonContent = ref<HTMLPreElement>()
const matches = computed(() => {
  if (!search.value) return []
  const literal = search.value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  return Array.from(formatted.value.matchAll(new RegExp(literal, 'giu')), match => ({
    start: match.index!,
    end: match.index! + match[0].length,
  }))
})
const searchParts = computed(() => {
  const parts: { text: string; match: number | null }[] = []
  let offset = 0
  for (const [index, match] of matches.value.entries()) {
    if (offset < match.start) {
      parts.push({ text: formatted.value.slice(offset, match.start), match: null })
    }
    parts.push({ text: formatted.value.slice(match.start, match.end), match: index })
    offset = match.end
  }
  parts.push({ text: formatted.value.slice(offset), match: null })
  return parts
})

async function scrollToMatch() {
  await nextTick()
  const container = jsonContent.value
  const marker = container?.querySelector<HTMLElement>('.search-current')
  if (!container || !marker) return
  const bounds = container.getBoundingClientRect()
  const target = marker.getBoundingClientRect()
  container.scrollTop += target.top - bounds.top - container.clientHeight / 2
  if (target.left < bounds.left || target.right > bounds.right) {
    container.scrollLeft += target.left - bounds.left - container.clientWidth / 3
  }
}

function moveMatch(direction: number) {
  if (!matches.value.length) return
  activeMatch.value = (activeMatch.value + direction + matches.value.length) % matches.value.length
  scrollToMatch()
}

watch(matches, () => {
  activeMatch.value = 0
  scrollToMatch()
})

watch(root, (value) => {
  selectedKey.value = value.key
  selectionKeys.value = { [value.key]: true }
  expandedKeys.value = { [value.key]: true }
  for (const child of value.children) {
    if (child.children.length) expandedKeys.value[child.key] = true
  }
  copyStatus.value = ''
}, { immediate: true })

function select(key: string) {
  selectedKey.value = key
  selectionKeys.value = { [key]: true }
  copyStatus.value = ''
}

async function copyJSON() {
  try {
    await navigator.clipboard.writeText(formatted.value)
    copyStatus.value = 'Copied'
  } catch {
    copyStatus.value = 'Select the JSON to copy it'
  }
}
</script>

<template>
  <div class="raw-viewer" role="tabpanel" aria-label="Raw JSON viewer">
    <aside class="section-sidebar">
      <h2>JSON sections</h2>
      <Tree :value="[root]" v-model:expandedKeys="expandedKeys"
        :selectionKeys="selectionKeys" selectionMode="single"
        @node-select="node => select(node.key)" aria-label="JSON sections">
        <template #default="{ node }">
          <span class="section-label" :title="node.path">{{ node.label }}</span>
        </template>
      </Tree>
    </aside>
    <section class="section-content">
      <div class="section-heading">
        <h2>{{ selected.label }}</h2>
        <p class="section-path">{{ selected.path }}</p>
      </div>
      <div class="toolbar">
        <span>JSON · Prettified · {{ lineCount.toLocaleString() }} lines</span>
        <button class="copy-json" @click="copyJSON">{{ copyStatus || 'Copy JSON' }}</button>
      </div>
      <div class="json-search" role="search">
        <input v-model="search" type="search" placeholder="Search JSON…"
          aria-label="Search JSON (case insensitive)"
          @keydown.enter.prevent="moveMatch($event.shiftKey ? -1 : 1)"
          @keydown.esc="search = ''" />
        <span class="search-count" aria-live="polite">
          {{ search ? (matches.length ? (activeMatch + 1) + ' / ' + matches.length : 'No matches') : '' }}
        </span>
        <button class="search-navigation" :disabled="!matches.length" aria-label="Previous match" title="Previous match (Shift+Enter)" @click="moveMatch(-1)">↑</button>
        <button class="search-navigation" :disabled="!matches.length" aria-label="Next match" title="Next match (Enter)" @click="moveMatch(1)">↓</button>
      </div>
      <pre :key="selected.key" ref="jsonContent" class="json-content" tabindex="0" :aria-label="selected.label"><template v-for="(part, index) in searchParts" :key="index"><mark v-if="part.match !== null" :class="{ 'search-current': part.match === activeMatch }">{{ part.text }}</mark><span v-else>{{ part.text }}</span></template></pre>
    </section>
  </div>
</template>
