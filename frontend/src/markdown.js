import { articleParser } from './richText.js'

const markdown = articleParser()
const fence = markdown.renderer.rules.fence

// Directives, links, HTML, image nodes and custom styles are outside the preview grammar.
function simpleDiagram(source) {
  const lines = source.trim().split(/\r?\n/)
  const header = lines.shift()
  if (!/^(?:flowchart\s+(?:TD|TB|BT|LR|RL)|erDiagram)\s*;?$/u.test(header)) return false
  if (lines.length > 150 || source.length > 10000 || !lines.some(line => line.trim())) return false
  return lines.every(line =>
    /^[\p{L}\p{N}\s_\-\[\]{}()|"'.:,;>|]*$/u.test(line) &&
    !/(?:^|;)\s*(?:click|style|classDef|class|linkStyle|subgraph|end|direction|href|call)\b/iu.test(line) &&
    !/(?:https?|data|javascript)\s*:/iu.test(line),
  )
}

markdown.renderer.rules.link_open = (tokens, index, options, env, renderer) => {
  tokens[index].attrSet('target', '_blank')
  tokens[index].attrSet('rel', 'noopener noreferrer')
  return renderer.renderToken(tokens, index, options)
}

markdown.renderer.rules.fence = (tokens, index, options, env, renderer) => {
  const token = tokens[index]
  const code = fence(tokens, index, options, env, renderer)
  const language = token.info.trim().split(/\s+/)[0]
  if (language !== 'mermaid' || !simpleDiagram(token.content)) {
    const label = language === 'go' ? 'Go' : language
    return `<div class="code-block" data-language="${markdown.utils.escapeHtml(label)}">${code}</div>`
  }
  const slot = env.diagrams.push(token.content) - 1
  return `<div class="diagram-slot" data-diagram="${slot}">${code}</div>`
}

export function previewMarkdown(source) {
  const env = { diagrams: [] }
  const html = markdown.render(source, env)
  return { html, diagrams: env.diagrams }
}
