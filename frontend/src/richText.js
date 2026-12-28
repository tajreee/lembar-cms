import MarkdownIt from 'markdown-it'

export const isArticleImage = url => /^data:image\/(?:png|jpeg|webp);base64,[a-z0-9+/]+={0,2}$/i.test(url)

// Links are limited to pages and mail; script and data URLs never become a link.
export const isArticleLink = url => /^(?:https?:\/\/|mailto:|\/(?!\/)|#)/i.test(url)

export function articleParser() {
  const parser = localImages(new MarkdownIt({ html: false, linkify: false }).disable('autolink'))
  const validate = parser.validateLink
  parser.validateLink = url => validate(url) && (isArticleLink(url) || isArticleImage(url))
  return parser
}

function localImages(parser) {
  const fallback = parser.renderer.rules.image
  parser.renderer.rules.image = (tokens, index, ...args) => {
    const token = tokens[index]
    if (isArticleImage(token.attrGet('src') || '')) return fallback(tokens, index, ...args)
    return parser.utils.escapeHtml('![' + token.content + '](' + token.attrGet('src') + ')')
  }
  return parser
}

const parser = articleParser()

// Keep the original spelling of untouched blocks (including fenced code and diagrams).
export function loadDocument(root, source) {
  const lines = source.match(/[^\n]*\n|[^\n]+$/g) || []
  const tokens = parser.parse(source, {})
  const blocks = tokens.filter(token => token.level === 0 && token.map)
  const blocksByNode = new WeakMap()
  const sections = []
  let nextLine = 0
  root.innerHTML = parser.renderer.render(tokens, parser.options, {})
  for (const child of Array.from(root.childNodes)) {
    if (child.nodeType === Node.TEXT_NODE && !child.textContent.trim()) child.remove()
  }
  Array.from(root.children).forEach((element, i) => {
    const block = blocks[i]
    if (!block) return
    const raw = lines.slice(...block.map).join('')
    const ending = raw.match(/\r?\n$/)?.[0] || ''
    const original = { html: element.outerHTML, source: raw.slice(0, raw.length - ending.length),
      prefix: lines.slice(nextLine, block.map[0]).join(''), ending, element }
    blocksByNode.set(element, original)
    sections.push(original)
    nextLine = block.map[1]
  })
  return { blocksByNode, sections, tail: lines.slice(nextLine).join('') }
}

function escapeText(text) {
  return text.replace(/([\\`*_~\[\]<>#!|])/g, '\\$1').replace(/^(\s*)([-+]|\d+[.)])(?=\s)/gm, '$1\\$2')
}

// Browsers write new lines in a code block as <br> or nested blocks.
export function codeText(node) {
  let text = ''
  for (const child of node.childNodes) {
    if (child.nodeType === Node.TEXT_NODE) text += child.data
    else if (child.nodeName === 'BR') text += '\n'
    else text += (/^(DIV|P)$/.test(child.nodeName) && text && !text.endsWith('\n') ? '\n' : '') + codeText(child)
  }
  return text
}

function marked(content, marker) {
  if (!content.trim()) return content
  return content.replace(/^(\s*)([\s\S]*?)(\s*)$/, (_, start, inner, end) => start + marker + inner + marker + end)
}

export function writeDocument(root, originals) {
  function serialize(n) {
    if (n.nodeType === Node.TEXT_NODE) return escapeText(n.textContent.replace(/\u00a0/g, ' '))
    if (n.nodeType !== Node.ELEMENT_NODE) return ''
    const old = originals.blocksByNode.get(n)
    if (old && old.html === n.outerHTML) return old.source + '\n\n'
    const content = () => Array.from(n.childNodes, serialize).join('')
    switch (n.tagName) {
      case 'IMG': return isArticleImage(n.getAttribute('src') || '') ? '![' + escapeText(n.alt) + '](' + n.getAttribute('src') + ')' : ''
      case 'STRONG': case 'B': return marked(content(), '**')
      case 'EM': case 'I': return marked(content(), '*')
      case 'A': {
        const href = n.getAttribute('href') || ''
        if (!isArticleLink(href) || !content().trim()) return content()
        return '[' + content() + '](' + href.replace(/[\s()<>\\]/g, character => '%' + character.charCodeAt(0).toString(16).padStart(2, '0')) + ')'
      }
      case 'BR': return '  \n'
      case 'PRE': {
        const code = codeText(n).replace(/\n$/, '')
        const fence = '`'.repeat(Math.max(3, ...(code.match(/`+/g) || []).map(run => run.length + 1)))
        const language = n.firstElementChild?.className.match(/language-([\w-]+)/)?.[1] || ''
        return fence + language + '\n' + code + '\n' + fence + '\n\n'
      }
      case 'CODE': {
        const fence = '`'.repeat(Math.max(1, ...(n.textContent.match(/`+/g) || []).map(run => run.length + 1)))
        return fence + ' ' + n.textContent + ' ' + fence
      }
      case 'UL': case 'OL':
        return Array.from(n.children).map((li, index) => {
          const marker = n.tagName === 'UL' ? '- ' : (Number(n.start || 1) + index) + '. '
          return marker + Array.from(li.childNodes, serialize).join('').trimEnd().replace(/\n/g, '\n' + ' '.repeat(marker.length))
        }).join('\n') + '\n\n'
      case 'BLOCKQUOTE': return content().trimEnd().split('\n').map(line => '> ' + line).join('\n') + '\n\n'
      case 'TABLE': {
        const rows = Array.from(n.rows, row => Array.from(row.cells, cell => Array.from(cell.childNodes, serialize).join('').trim().replace(/\n+/g, ' ')))
        if (!rows.length) return ''
        rows.splice(1, 0, rows[0].map(() => '---'))
        return rows.map(row => '| ' + row.join(' | ') + ' |').join('\n') + '\n\n'
      }
      case 'HR': return '---\n\n'
      case 'S': case 'DEL': return marked(content(), '~~')
      case 'P': case 'DIV': return content() + '\n\n'
      default:
        if (/^H[1-6]$/.test(n.tagName)) return '#'.repeat(Number(n.tagName[1])) + ' ' + content() + '\n\n'
        return content()
    }
  }
  if (originals.sections.length && root.childNodes.length === originals.sections.length &&
      originals.sections.every((section, i) => root.childNodes[i] === section.element)) {
    return originals.sections.map(({ element, html, source, prefix, ending }) =>
      prefix + (element.outerHTML === html ? source : serialize(element).replace(/(?: {2}\n|\n)+$/, '')) + ending
    ).join('') + originals.tail
  }
  // Browsers may put text directly at the root before a block on Enter.
  let result = ''
  for (const child of root.childNodes) {
    if (child.nodeType === 1 && /^(P|DIV|UL|OL|PRE|H[1-6]|BLOCKQUOTE)$/.test(child.tagName) && result && !result.endsWith('\n')) result += '\n\n'
    result += serialize(child)
  }
  return result.trim() ? result.replace(/(?: {2}\n|\n)+$/, '') : ''
}
