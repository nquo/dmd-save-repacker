<script setup lang="ts">
import { computed, ref } from 'vue'
import Button from 'primevue/button'
import { addAffix, characters, field, items, profileSource, progressionSource, removeAffix, setField, updateProfile, updateProgression, type Field } from './visualSave'
import affixDocumentation from '../../doc/Affixes.md?raw'

const props = defineProps<{ source: string; disabled: boolean }>()
const emit = defineEmits<{ change: [source: string] }>()
const profile = computed(() => profileSource(props.source))
const progression = computed(() => profile.value && progressionSource(profile.value))
const gold = computed(() => profile.value && field(profile.value, ['Gold'], 'Gold'))
const characterList = computed(() => characters(profile.value ?? ''))
const allItems = computed(() => items(profile.value ?? ''))
const selectedCharacter = ref(progression.value
  ? field(progression.value, ['_selectedCharacterId'], 'Selected character')?.value ?? ''
  : '')
const selectedItem = ref('')
const error = ref('')
const newAffixCode = ref('')
const itemTypes = ['Weapon', 'Head', 'Chest', 'Hands', 'Waist', 'Feet', 'Ring', 'Amulet', 'Relic', 'Jewelry', 'Library']
const itemFilter = computed(() => {
  const character = characterList.value.find(c => c.name === selectedCharacter.value)
  return character ? allItems.value.filter(item => character.equipped.has(item.id)) : allItems.value
})
const activeItem = computed(() => itemFilter.value.find(item => item.id === selectedItem.value) ?? itemFilter.value[0])
const progressionFields = computed(() => {
  if (!progression.value) return []
  const names = [
    ['_selectedCharacterId', 'Selected character'],
    ['_selectedActId', 'Selected act'],
    ['_runCount', 'Runs'],
    ['_successfulRuns', 'Successful runs'],
    ['_currentStreak', 'Current streak'],
    ['_bestStreak', 'Best streak'],
    ['_timeSpentInRunSec', 'Time in runs (seconds)'],
    ['_timeSpentInAppSec', 'Time in game (seconds)'],
  ]
  return names.flatMap(([key, label]) => {
    const value = field(progression.value!, [key], label)
    return value ? [value] : []
  })
})
const affixOptions = affixDocumentation.split('\n').flatMap(line => {
  const parts = line.split('|').map(part => part.trim())
  return parts.length >= 4 && parts[1] && parts[1] !== 'Code' && !/^[-:]+$/.test(parts[1])
    ? [{ code: parts[1], description: parts[2] }] : []
})
const affixLabels = new Map(affixOptions.map(option => [option.code, option.description]))

function change(update: (source: string) => string) {
  error.value = ''
  try {
    const next = updateProfile(props.source, update)
    emit('change', next)
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Could not update the save.'
  }
}

function edit(target: Field, event: Event, inProgression = false) {
  const input = event.target as HTMLInputElement | HTMLSelectElement
  const value = input instanceof HTMLInputElement && input.type === 'checkbox' ? String(input.checked) : input.value
  change(source => inProgression
    ? updateProgression(source, nested => setField(nested, target, value))
    : setField(source, target, value))
  if (error.value) input.value = target.value
}

function insertAffix() {
  if (!activeItem.value) return
  change(source => addAffix(source, activeItem.value!.path, newAffixCode.value))
  if (!error.value) newAffixCode.value = ''
}
</script>

<template>
  <section class="visual-editor" role="tabpanel" aria-label="Visual editor">
    <p v-if="!profile" class="status">This save has no supported profile state. Its contents are available in Raw.</p>
    <template v-else>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <div class="visual-grid">
        <section class="visual-card">
          <h2>Resources</h2>
          <label v-if="gold" class="visual-field">
            <span>Gold</span>
            <input :value="gold.value" inputmode="numeric" :disabled="disabled" @change="edit(gold, $event)" />
          </label>
          <p v-else>Gold is unavailable in this save.</p>
        </section>
        <section class="visual-card">
          <h2>Progression</h2>
          <div class="field-grid">
            <label v-for="target in progressionFields" :key="target.label" class="visual-field">
              <span>{{ target.label }}</span>
              <select v-if="target.path[0] === '_selectedCharacterId' && characterList.length" :value="target.value" :disabled="disabled" @change="edit(target, $event, true)">
                <option v-if="!characterList.some(c => c.name === target.value)" :value="target.value">{{ target.value }}</option>
                <option v-for="character in characterList" :key="character.name" :value="character.name">{{ character.name }}</option>
              </select>
              <input v-else :value="target.value" :inputmode="target.kind === 'integer' ? 'numeric' : 'text'" :disabled="disabled" @change="edit(target, $event, true)" />
            </label>
          </div>
        </section>
      </div>
      <section class="visual-card equipment-card">
        <div class="equipment-heading">
          <div><h2>Equipment &amp; inventory</h2><p>{{ allItems.length }} items in player inventory</p></div>
          <label class="visual-field filter-field">
            <span>Character</span>
            <select v-model="selectedCharacter" @change="selectedItem = ''">
              <option value="">All player items</option>
              <option v-for="character in characterList" :key="character.name" :value="character.name">{{ character.name }} · {{ character.equipped.size }} equipped</option>
            </select>
          </label>
        </div>
        <div v-if="itemFilter.length" class="equipment-grid">
          <nav class="item-list" aria-label="Player items">
            <button v-for="item in itemFilter" :key="item.id" :class="{ 'selected-item': activeItem?.id === item.id }" @click="selectedItem = item.id">
              <strong>{{ item.name }}</strong>
              <small>{{ itemTypes[Number(item.type)] || 'Item type ' + (item.type ?? '?') }} · ID {{ item.id }}</small>
            </button>
          </nav>
          <div v-if="activeItem" class="item-details">
            <h3>{{ activeItem.name }}</h3>
            <div class="field-grid">
              <label v-for="target in [activeItem.rarity, activeItem.tier]" :key="target?.label" class="visual-field">
                <template v-if="target"><span>{{ target.label }}</span><input :value="target.value" inputmode="numeric" :disabled="disabled" @change="edit(target, $event)" /></template>
              </label>
            </div>
            <h3>Affixes</h3>
            <div v-for="(affix, index) in activeItem.affixes" :key="index" class="affix-row">
              <label v-if="affix.code" class="visual-field">
                <span>{{ affixLabels.get(affix.code.value) || 'Code' }}</span>
                <input :value="affix.code.value" list="affix-codes" :disabled="disabled" @change="edit(affix.code, $event)" />
              </label>
              <label v-if="affix.levels" class="visual-field">
                <span>Levels</span><input :value="affix.levels.value" inputmode="numeric" :disabled="disabled" @change="edit(affix.levels, $event)" />
              </label>
              <label v-if="affix.enhanced" class="enhanced-field">
                <input type="checkbox" :checked="affix.enhanced.value === 'true'" :disabled="disabled" @change="edit(affix.enhanced, $event)" /> Enhanced
              </label>
              <Button label="Remove" size="small" severity="secondary" outlined :disabled="disabled" @click="change(source => removeAffix(source, affix.path))" />
            </div>
            <p v-if="!activeItem.affixes.length">No affixes.</p>
            <div v-if="activeItem.hasAffixes" class="add-affix">
              <input v-model="newAffixCode" list="affix-codes" placeholder="Affix code" aria-label="New affix code" :disabled="disabled" />
              <Button label="Add affix" size="small" :disabled="disabled || !newAffixCode.trim()" @click="insertAffix" />
            </div>
            <datalist id="affix-codes"><option v-for="option in affixOptions" :key="option.code" :value="option.code">{{ option.description }}</option></datalist>
          </div>
        </div>
        <p v-else class="status">No items in this selection.</p>
      </section>
    </template>
  </section>
</template>
