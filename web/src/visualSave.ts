import { applyEdits, findNodeAtLocation, modify, parseTree, type Node } from 'jsonc-parser'

export type Path = (string | number)[]
export type Field = { label: string; path: Path; value: string; kind: 'integer' | 'text' | 'boolean' }

const formattingOptions = { tabSize: 2, insertSpaces: true }

function nodeAt(source: string, path: Path): Node | undefined {
  const root = parseTree(source)
  return root && findNodeAtLocation(root, path)
}

function textAt(source: string, path: Path): string | undefined {
  const node = nodeAt(source, path)
  return node?.type === 'string' ? node.value : undefined
}

function rawAt(source: string, path: Path): string | undefined {
  const node = nodeAt(source, path)
  return node ? source.slice(node.offset, node.offset + node.length) : undefined
}

function arrayAt(source: string, path: Path): Node[] {
  const node = nodeAt(source, path)
  return node?.type === 'array' ? node.children ?? [] : []
}

function replace(source: string, path: Path, raw: string): string {
  const node = nodeAt(source, path)
  if (!node) throw new Error('The selected field is no longer available.')
  return source.slice(0, node.offset) + raw + source.slice(node.offset + node.length)
}

export function profilePath(source: string): Path | undefined {
  const keys = arrayAt(source, ['serializedSaveData', 'keys'])
  const index = keys.findIndex(key => key.type === 'string' &&
    String(key.value).split(',')[0].endsWith('+ProfileState'))
  if (index < 0) return
  const path = ['serializedSaveData', 'values', index]
  if (textAt(source, path) !== undefined) return path
}

export function profileSource(source: string): string | undefined {
  const path = profilePath(source)
  return path && textAt(source, path)
}

export function updateProfile(source: string, update: (profile: string) => string): string {
  const path = profilePath(source)
  const profile = path && textAt(source, path)
  if (!path || profile === undefined) throw new Error('Profile state was not found.')
  return replace(source, path, JSON.stringify(update(profile)))
}

export function progressionSource(profile: string): string | undefined {
  return textAt(profile, ['ProgressionJson'])
}

export function updateProgression(profile: string, update: (progression: string) => string): string {
  const progression = progressionSource(profile)
  if (progression === undefined) throw new Error('Progression data was not found.')
  return replace(profile, ['ProgressionJson'], JSON.stringify(update(progression)))
}

export function field(source: string, path: Path, label: string): Field | undefined {
  const node = nodeAt(source, path)
  if (!node) return
  if (node.type === 'number') {
    const raw = source.slice(node.offset, node.offset + node.length)
    if (/^-?\d+$/.test(raw)) return { label, path, value: raw, kind: 'integer' }
  }
  if (node.type === 'string') return { label, path, value: node.value, kind: 'text' }
  if (node.type === 'boolean') return { label, path, value: String(node.value), kind: 'boolean' }
}

export function setField(source: string, target: Field, value: string): string {
  if (target.kind === 'integer' && !/^-?(0|[1-9]\d*)$/.test(value)) {
    throw new Error(target.label + ' must be a whole number.')
  }
  const raw = target.kind === 'text' ? JSON.stringify(value) : value
  if (target.kind === 'boolean' && value !== 'true' && value !== 'false') {
    throw new Error('Invalid boolean value.')
  }
  return replace(source, target.path, raw)
}

export function characters(profile: string) {
  return arrayAt(profile, ['InventoryData']).flatMap((_, index) => {
    const base = ['InventoryData', index]
    const name = textAt(profile, [...base, 'CharacterCode'])
    const inventory = textAt(profile, [...base, 'Json'])
    if (!name || inventory === undefined) return []
    const equipped = new Set<string>()
    const selected = Number(rawAt(inventory, ['SelectedLoadout']))
    const paths: Path[] = [['EquipmentState', 'ItemSlots']]
    if (Number.isSafeInteger(selected) && selected >= 0) paths.push(['LoadoutStates', selected, 'ItemSlots'])
    for (const path of paths) {
      arrayAt(inventory, path).forEach((_, slotIndex) => {
        const slot = [...path, slotIndex]
        if (rawAt(inventory, [...slot, 'IsEmpty']) === 'false') {
          const id = rawAt(inventory, [...slot, 'Id', '_value'])
          if (id !== undefined) equipped.add(id)
        }
      })
    }
    return [{ name, equipped }]
  })
}

export function items(profile: string) {
  return arrayAt(profile, ['PlayerRepoState', 'Entries']).flatMap((_, index) => {
    const entry = ['PlayerRepoState', 'Entries', index]
    const path = [...entry, 'Item']
    const id = rawAt(profile, [...entry, 'Id', '_value'])
    if (id === undefined || nodeAt(profile, path)?.type !== 'object') return []
    const affixes = arrayAt(profile, [...path, 'Affixes']).map((_, i) => {
      const affixPath = [...path, 'Affixes', i]
      return {
        path: affixPath,
        code: field(profile, [...affixPath, 'Code'], 'Code'),
        levels: field(profile, [...affixPath, 'Levels'], 'Levels'),
        enhanced: field(profile, [...affixPath, 'Enhanced'], 'Enhanced'),
      }
    })
    return [{
      id, path, name: textAt(profile, [...path, 'SubtypeCode']) || textAt(profile, [...path, 'Code']) || 'Item',
      type: rawAt(profile, [...path, 'Type']),
      rarity: field(profile, [...path, 'Rarity'], 'Rarity'),
      tier: field(profile, [...path, 'TierIndex'], 'Tier'),
      affixes,
      hasAffixes: nodeAt(profile, [...path, 'Affixes'])?.type === 'array',
    }]
  })
}

export function addAffix(profile: string, itemPath: Path, code: string): string {
  const path = [...itemPath, 'Affixes']
  if (nodeAt(profile, path)?.type !== 'array' || !code.trim()) throw new Error('Choose an affix code.')
  return applyEdits(profile, modify(profile, [...path, -1], { Code: code.trim(), Levels: 1, Enhanced: false }, { formattingOptions, isArrayInsertion: true }))
}

export function removeAffix(profile: string, path: Path): string {
  return applyEdits(profile, modify(profile, path, undefined, { formattingOptions }))
}
