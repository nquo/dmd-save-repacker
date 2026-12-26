import { applyEdits, findNodeAtLocation, format, parseTree, type Node, type ParseError } from 'jsonc-parser'

export interface JsonSection {
  key: string
  label: string
  path: string
  source: string
  children: JsonSection[]
}

type Path = (string | number)[]

function displayPath(path: Path): string {
  return path.map((part, index) => typeof part === 'number'
    ? '[' + part + ']'
    : (index ? '.' : '') + part).join('')
}

export function prettify(source: string): string {
  return applyEdits(source, format(source, undefined, { tabSize: 2, insertSpaces: true, eol: '\n' }))
}

function parse(source: string): Node | undefined {
  const errors: ParseError[] = []
  const root = parseTree(source, errors, { disallowComments: true })
  return errors.length ? undefined : root
}

export function discoverSections(source: string): JsonSection {
  const root: JsonSection = { key: 'root', label: 'Full JSON', path: '$', source, children: [] }
  const pending = [root]
  let nextKey = 0

  while (pending.length) {
    const section = pending.pop()!
    const document = parse(section.source)
    if (!document) continue

    const nodes: { node: Node; path: Path }[] = [{ node: document, path: [] }]
    while (nodes.length) {
      const { node, path } = nodes.pop()!
      if (node.type === 'object') {
        for (const property of [...(node.children ?? [])].reverse()) {
          const [key, value] = property.children ?? []
          if (key && value) nodes.push({ node: value, path: [...path, String(key.value)] })
        }
      } else if (node.type === 'array') {
        const children = node.children ?? []
        for (let index = children.length - 1; index >= 0; index--) {
          nodes.push({ node: children[index], path: [...path, index] })
        }
      } else if (node.type === 'string') {
        const value = String(node.value)
        const first = value.trimStart()[0]
        if (first !== '{' && first !== '[') continue
        const nested = parse(value)
        if (!nested || (nested.type !== 'object' && nested.type !== 'array')) continue

        let label = displayPath(path)
        // Unity serializes dictionaries as parallel keys and values arrays.
        const index = path[path.length - 1]
        if (typeof index === 'number' && path[path.length - 2] === 'values') {
          const key = findNodeAtLocation(document, [...path.slice(0, -2), 'keys', index])
          if (key?.type === 'string') {
            const typeName = String(key.value).split(',')[0]
            label = typeName.split('+').pop() ?? typeName
          }
        }

        const child: JsonSection = {
          key: 'section-' + nextKey++,
          label,
          path: section.path + ' → ' + displayPath(path),
          source: value,
          children: [],
        }
        section.children.push(child)
        pending.push(child)
      }
    }
  }
  return root
}
