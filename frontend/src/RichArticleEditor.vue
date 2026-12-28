<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { imageSize, prepareImage } from './articleImage.js'
import { codeText, isArticleLink, loadDocument, writeDocument } from './richText.js'
import EditorToolbar from './EditorToolbar.vue'

const props = defineProps({ disabled: Boolean, error: String })
const body = defineModel({ type: String, required: true })
const emit = defineEmits(['processing', 'edit'])
const canvas = ref(null)
const picker = ref(null)
const linkDialog = ref(null)
const link = ref('')
const linkError = ref('')
const processing = ref(false)
const feedback = ref('')
const imageError = ref(false)
const marks = ref({})
let originals, lastValue, savedRange

function sync(value) {
  lastValue = value
  originals = loadDocument(canvas.value, value)
}
function closest(selector) {
  const node = window.getSelection()?.anchorNode
  if (!node || !canvas.value?.contains(node)) return null
  const found = (node.nodeType === Node.ELEMENT_NODE ? node : node.parentElement).closest(selector)
  return found && found !== canvas.value && canvas.value.contains(found) ? found : null
}
function readSelection() {
  if (!canvas.value?.contains(window.getSelection()?.anchorNode)) return
  marks.value = {
    bold: document.queryCommandState('bold'), italic: document.queryCommandState('italic'),
    list: document.queryCommandState('insertUnorderedList'), numbers: document.queryCommandState('insertOrderedList'),
    h2: !!closest('h2'), h3: !!closest('h3'), quote: !!closest('blockquote'), code: !!closest('pre'),
  }
}
onMounted(() => {
  document.execCommand('defaultParagraphSeparator', false, 'p')
  sync(body.value)
  document.addEventListener('selectionchange', readSelection)
})
onBeforeUnmount(() => document.removeEventListener('selectionchange', readSelection))
watch(body, value => { if (canvas.value && value !== lastValue) sync(value) })

function input() {
  lastValue = writeDocument(canvas.value, originals)
  body.value = lastValue
  emit('edit')
}
defineExpose({ focus: () => canvas.value?.focus() })

function command(name, value = null) {
  canvas.value.focus()
  document.execCommand(name, false, value)
  input()
  readSelection()
}
const toggleBlock = (tag, active) => active && tag === 'blockquote' ? command('outdent') : command('formatBlock', active ? 'p' : tag)
const tools = {
  h2: () => toggleBlock('h2', marks.value.h2),
  h3: () => toggleBlock('h3', marks.value.h3),
  bold: () => command('bold'),
  italic: () => command('italic'),
  link: openLink,
  list: () => command('insertUnorderedList'),
  numbers: () => command('insertOrderedList'),
  quote: () => toggleBlock('blockquote', marks.value.quote),
  code: () => toggleBlock('pre', marks.value.code),
  diagram: () => command('insertHTML', '<pre><code class="language-mermaid">flowchart LR\nA --&gt; B</code></pre><p><br></p>'),
  image() {
    remember()
    picker.value.click()
  },
}

function remember() {
  const selection = window.getSelection()
  savedRange = selection.rangeCount && canvas.value.contains(selection.anchorNode) ? selection.getRangeAt(0).cloneRange() : null
}
function restore() {
  canvas.value.focus()
  const range = savedRange && canvas.value.contains(savedRange.commonAncestorContainer) ? savedRange : document.createRange()
  if (range !== savedRange) { range.selectNodeContents(canvas.value); range.collapse(false) }
  const selection = window.getSelection()
  selection.removeAllRanges()
  selection.addRange(range)
  return range
}

function openLink() {
  const anchor = closest('a')
  if (anchor) window.getSelection().selectAllChildren(anchor)
  remember()
  link.value = anchor?.getAttribute('href') || ''
  linkError.value = ''
  linkDialog.value.returnValue = ''
  linkDialog.value.showModal()
}
function checkLink(event) {
  let url = link.value.trim()
  if (/^[\w-]+(\.[\w-]+)+(\/|$)/.test(url)) url = 'https://' + url
  link.value = url
  if (event.submitter?.value === 'remove' || isArticleLink(url)) return
  event.preventDefault()
  linkError.value = 'Masukkan alamat yang diawali https://, mailto:, atau /.'
}
function applyLink() {
  const choice = linkDialog.value.returnValue
  if (choice !== 'apply' && choice !== 'remove') return
  const range = restore()
  if (choice === 'remove') return command('unlink')
  if (!range.collapsed) return command('createLink', link.value)
  const anchor = document.createElement('a')
  anchor.href = link.value
  anchor.textContent = link.value
  command('insertHTML', anchor.outerHTML)
}

async function insert(file) {
  if (!file || processing.value || props.disabled) return
  processing.value = true
  emit('processing', true)
  feedback.value = 'Memproses gambar…'
  imageError.value = false
  try {
    const image = await prepareImage(file)
    if (!canvas.value?.isConnected) return
    processing.value = false
    await nextTick()
    restore()
    const img = new Image()
    img.alt = image.alt
    img.src = image.url
    command('insertHTML', img.outerHTML)
    feedback.value = 'Ukuran gambar dikompres dari ' + imageSize(file.size) + ' menjadi ' + imageSize(image.bytes) + '.'
  } catch (error) {
    imageError.value = true
    feedback.value = error.message || 'Gambar gagal dimasukkan.'
  } finally {
    savedRange = null
    processing.value = false
    emit('processing', false)
    if (picker.value) picker.value.value = ''
  }
}
function paste(event) {
  const file = event.clipboardData.files[0]
  if (file) { remember(); return insert(file) }
  const text = event.clipboardData.getData('text/plain')
  if (!closest('pre')) return command('insertText', text)
  text.replace(/\r\n?/g, '\n').split('\n').forEach((line, index) => {
    if (index) document.execCommand('insertLineBreak')
    if (line) document.execCommand('insertText', false, line)
  })
  input()
}

// Enter stays inside a code block. On an empty last line it leaves the block.
function enter(event) {
  const block = closest('pre')
  if (!block || event.isComposing || event.shiftKey) return
  event.preventDefault()
  const range = window.getSelection().getRangeAt(0)
  const rest = document.createRange()
  rest.selectNodeContents(block)
  rest.setStart(range.endContainer, range.endOffset)
  const before = document.createRange()
  before.selectNodeContents(block)
  before.setEnd(range.startContainer, range.startOffset)
  const after = codeText(rest.cloneContents())
  if (!range.collapsed || after.trim() || !codeText(before.cloneContents()).endsWith('\n')) return command('insertLineBreak')
  while (/^\n*$/.test(block.lastChild?.textContent ?? 'x') && block.childNodes.length > 1) block.lastChild.remove()
  const paragraph = document.createElement('p')
  paragraph.append(document.createElement('br'))
  block.after(paragraph)
  window.getSelection().collapse(paragraph, 0)
  input()
}
</script>

<template>
  <section class="composer" aria-label="Editor artikel">
    <EditorToolbar :marks="marks" :disabled="disabled || processing" @run="tools[$event]()" />
    <div class="sheet">
      <slot />
      <p v-if="error" id="body-error" class="field-error">{{ error }}</p>
      <div id="body" ref="canvas" role="textbox" aria-label="Isi artikel" aria-multiline="true"
        :aria-invalid="!!error" :aria-describedby="error ? 'body-error' : undefined"
        :contenteditable="!disabled && !processing" class="prose writing-surface" data-placeholder="Tulis isi artikel…"
        @input="input" @paste.prevent="paste" @drop.prevent @keydown.enter="enter" @keydown.ctrl.k.prevent="openLink" @keydown.meta.k.prevent="openLink" />
      <p v-if="feedback" class="hint image-feedback" aria-live="polite" :class="{ 'field-error': imageError }">{{ feedback }}</p>
    </div>
    <input ref="picker" class="image-picker" type="file" accept="image/jpeg,image/png,image/webp"
      aria-label="Pilih berkas gambar" @change="insert($event.target.files[0])">
    <Teleport to="body">
      <dialog ref="linkDialog" class="dialog" aria-labelledby="link-title" @close="applyLink">
        <form method="dialog" novalidate @submit="checkLink">
          <h2 id="link-title">Tautan</h2>
          <div class="field">
            <label for="link-url">Alamat</label>
            <input id="link-url" v-model="link" type="url" inputmode="url" autocomplete="off" autocapitalize="none" spellcheck="false" autofocus
              :aria-invalid="!!linkError" :aria-describedby="linkError ? 'link-error' : undefined" @input="linkError = ''">
            <p v-if="linkError" id="link-error" class="field-error" role="alert">{{ linkError }}</p>
          </div>
          <div class="dialog-actions">
            <button type="submit" class="primary" value="apply">Terapkan</button>
            <button type="submit" class="secondary" value="remove">Hapus tautan</button>
            <button type="button" class="text-button" @click="linkDialog.close()">Batal</button>
          </div>
        </form>
      </dialog>
    </Teleport>
  </section>
</template>
