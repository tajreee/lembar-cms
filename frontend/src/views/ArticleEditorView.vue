<script setup>
import { nextTick, ref } from 'vue'
import RichArticleEditor from '../RichArticleEditor.vue'
import ArticleCover from '../ArticleCover.vue'
import { formatArticleId } from '../editor.js'

const props = defineProps({
  id: Number,
  busy: Boolean,
  message: String,
  notice: String,
  errors: { type: Object, required: true },
  saveFailed: Boolean,
  save: { type: Function, required: true },
})
const title = defineModel('title', { type: String, required: true })
const body = defineModel('body', { type: String, required: true })
const status = defineModel('status', { type: String, required: true })
const cover = defineModel('cover', { type: String, default: '' })
const emit = defineEmits(['back', 'clear-error', 'processing'])
const processing = ref('')
function imageProcessing(kind, value) {
  processing.value = value ? kind : ''
  emit('processing', !!processing.value)
}
const titleInput = ref(null)
const bodyInput = ref(null)

async function submit() {
  if (processing.value || props.busy) return
  await props.save()
  await nextTick()
  if (props.errors.title) {
    titleInput.value?.focus()
  } else if (props.errors.body_md) {
    bodyInput.value?.focus()
  }
}
</script>

<template>
  <main class="editor-page">
    <button class="back" :disabled="busy || !!processing" @click="emit('back')"><span aria-hidden="true">‹</span> Daftar artikel</button>
    <div class="editor-heading">
      <h1 id="page-heading" tabindex="-1">{{ id === null ? 'Artikel baru' : 'Sunting artikel' }}</h1>
      <span v-if="id !== null" class="row-id">{{ formatArticleId(id) }}</span>
    </div>
    <div class="notice" :class="{ error: message }" :role="message ? 'alert' : 'status'">{{ message || notice }}</div>
    <form id="editor" novalidate @submit.prevent="submit">
      <label for="title">Judul artikel</label>
      <input id="title" ref="titleInput" v-model="title" class="title-input" :disabled="busy"
        placeholder="Tulis judul artikel" :aria-invalid="!!errors.title" :aria-describedby="errors.title ? 'title-error' : undefined"
        @input="emit('clear-error', 'title')">
      <p v-if="errors.title" id="title-error" class="field-error">{{ errors.title }}</p>
      <ArticleCover v-model="cover" :error="errors.cover" :disabled="busy || processing === 'body'"
        @edit="emit('clear-error', 'cover')" @processing="imageProcessing('cover', $event)" />
      <RichArticleEditor ref="bodyInput" v-model="body" :disabled="busy || processing === 'cover'" :error="errors.body_md"
        @edit="emit('clear-error', 'body_md')" @processing="imageProcessing('body', $event)" />
    </form>
    <footer class="save-bar">
      <fieldset :disabled="busy"><legend>Status setelah disimpan</legend>
        <label v-for="[value, label] in [['draft', 'Draf'], ['publish', 'Terbit']]" :key="value" class="status-option">
          <input v-model="status" type="radio" name="status" :value="value"><span>{{ label }}</span>
        </label>
      </fieldset>
      <button form="editor" type="submit" class="save" :disabled="busy || !!processing">{{ busy ? 'Menyimpan…' : saveFailed ? 'Coba simpan lagi' : 'Simpan' }}</button>
    </footer>
  </main>
</template>
