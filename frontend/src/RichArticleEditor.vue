<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { imageSize, prepareImage } from './articleImage.js'
import { loadDocument, writeDocument } from './richText.js'
import Preview from './Preview.vue'

const props = defineProps({ disabled: Boolean, error: String })
const body = defineModel({ type: String, required: true })
const emit = defineEmits(['processing', 'edit'])
const canvas = ref(null)
const picker = ref(null)
const preview = ref(false)
const processing = ref(false)
const feedback = ref('')
const imageError = ref(false)
const marks = ref({ bold: false, italic: false, list: false })
let originals, lastValue, savedRange

function sync(value) {
  lastValue = value
  originals = loadDocument(canvas.value, value)
}
function readSelection() {
  if (!canvas.value?.contains(window.getSelection()?.anchorNode)) return
  marks.value = { bold: document.queryCommandState('bold'), italic: document.queryCommandState('italic'),
    list: document.queryCommandState('insertUnorderedList') }
}
onMounted(() => {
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
async function focus() {
  preview.value = false
  await nextTick()
  canvas.value?.focus()
}
defineExpose({ focus })

function command(name, value = null) {
  canvas.value.focus()
  document.execCommand(name, false, value)
  input()
  readSelection()
}
function remember() {
  const selection = window.getSelection()
  savedRange = selection.rangeCount && canvas.value.contains(selection.anchorNode) ? selection.getRangeAt(0).cloneRange() : null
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
    canvas.value.focus()
    const range = savedRange && canvas.value.contains(savedRange.commonAncestorContainer) ? savedRange : document.createRange()
    if (range !== savedRange) { range.selectNodeContents(canvas.value); range.collapse(false) }
    const selection = window.getSelection()
    selection.removeAllRanges()
    selection.addRange(range)
    const img = new Image()
    img.alt = image.alt
    img.src = image.url
    command('insertHTML', img.outerHTML)
    feedback.value = 'Ukuran gambar: ' + imageSize(file.size) + ' → ' + imageSize(image.bytes) + '.'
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
  if (file) { remember(); insert(file) }
  else command('insertText', event.clipboardData.getData('text/plain'))
}
function chooseImage() {
  remember()
  picker.value.click()
}
</script>

<template>
  <section class="composer" aria-label="Editor artikel" :class="{ invalid: error }">
    <header class="compose-head"><strong>Isi artikel</strong>
      <button type="button" :disabled="disabled || processing" :aria-pressed="preview" @click="preview = !preview">{{ preview ? 'Kembali menulis' : 'Pratinjau' }}</button>
    </header>
    <template v-if="!preview">
      <fieldset class="compose-tools" :disabled="disabled || processing" aria-label="Format tulisan">
        <button type="button" title="Tebal (Ctrl+B)" aria-label="Tebal" :aria-pressed="marks.bold" @mousedown.prevent @click="command('bold')"><b>B</b></button>
        <button type="button" title="Miring (Ctrl+I)" aria-label="Miring" :aria-pressed="marks.italic" @mousedown.prevent @click="command('italic')"><i>I</i></button>
        <button type="button" :aria-pressed="marks.list" @mousedown.prevent @click="command('insertUnorderedList')">Daftar</button>
        <button type="button" @mousedown.prevent @click="command('formatBlock', 'pre')">Kode</button>
        <button type="button" @mousedown.prevent @click="command('insertHTML', '<pre><code class=&quot;language-mermaid&quot;>flowchart LR\nA --&gt; B</code></pre><p><br></p>')">Diagram</button>
        <button type="button" @mousedown.prevent @click="chooseImage">Gambar</button>
      </fieldset>
    </template>
    <input ref="picker" class="image-picker" type="file" accept="image/jpeg,image/png,image/webp"
      aria-label="Pilih berkas gambar" @change="insert($event.target.files[0])">
    <div v-show="!preview" id="body" ref="canvas" role="textbox" aria-label="Isi artikel" aria-multiline="true"
      :aria-invalid="!!error" :aria-describedby="error ? 'body-error' : undefined"
      :contenteditable="!disabled && !processing" class="writing-surface" data-placeholder="Tulis isi artikel…"
      @input="input" @paste.prevent="paste" @drop.prevent />
    <section v-if="preview" class="writing-surface" aria-label="Pratinjau artikel"><Preview :body="body" /></section>
    <p v-if="error" id="body-error" class="field-error">{{ error }}</p>
    <p class="image-feedback" aria-live="polite" :class="{ 'field-error': imageError }">{{ feedback || 'Gambar JPG, PNG, dan WebP dikompres otomatis.' }}</p>
  </section>
</template>
