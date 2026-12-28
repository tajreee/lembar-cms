<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { PhArrowLeft } from '@phosphor-icons/vue'
import ArticleDetails from '../ArticleDetails.vue'
import Preview from '../Preview.vue'
import RichArticleEditor from '../RichArticleEditor.vue'
import { formatDate } from '../editor.js'

const props = defineProps({
  id: Number,
  author: String,
  busy: Boolean,
  message: String,
  notice: String,
  errors: { type: Object, required: true },
  saveFailed: Boolean,
  save: { type: Function, required: true },
})
const form = defineModel('form', { type: Object, required: true })
const emit = defineEmits(['back', 'clear-error', 'processing', 'remove'])
const processing = ref('')
const preview = ref(false)
const titleInput = ref(null)
const bodyInput = ref(null)
const deleteDialog = ref(null)

function imageProcessing(kind, value) {
  processing.value = value ? kind : ''
  emit('processing', !!processing.value)
}

async function submit() {
  if (processing.value || props.busy) return
  await props.save()
  await nextTick()
  const [first] = ['title', 'body_md', 'summary', 'tags', 'slug', 'published_at'].filter(field => props.errors[field])
  if (!first) return
  preview.value = false
  await nextTick()
  if (first === 'title') titleInput.value?.focus()
  else if (first === 'body_md') bodyInput.value?.focus()
  else document.getElementById(first.replace('_', '-'))?.focus()
}

function shortcut(event) {
  if ((event.ctrlKey || event.metaKey) && !event.shiftKey && !event.altKey && event.key.toLowerCase() === 's') {
    event.preventDefault()
    submit()
  }
}
onMounted(() => window.addEventListener('keydown', shortcut))
onBeforeUnmount(() => window.removeEventListener('keydown', shortcut))

// The title wraps visually but stays one line of text.
function editTitle(event) {
  form.value.title = event.target.value.replace(/\s*\n\s*/g, ' ')
  emit('clear-error', 'title')
}
function finishTitle(event) {
  if (event.isComposing) return
  event.preventDefault()
  bodyInput.value?.focus()
}

function askDelete() {
  deleteDialog.value.returnValue = ''
  deleteDialog.value.showModal()
}
function confirmDelete() {
  if (deleteDialog.value.returnValue === 'delete') emit('remove')
}
</script>

<template>
  <main class="editor-page">
    <div class="save-bar">
      <button class="back" aria-label="Daftar artikel" :disabled="busy || !!processing" @click="emit('back')"><PhArrowLeft :size="18" aria-hidden="true" /> Artikel</button>
      <h1 id="page-heading" class="visually-hidden" tabindex="-1">{{ id === null ? 'Artikel baru' : 'Sunting artikel' }}</h1>
      <p class="notice" :class="{ error: message }" :role="message ? 'alert' : 'status'">{{ message || notice }}</p>
      <button type="button" class="secondary" :disabled="busy || !!processing" @click="preview = !preview">{{ preview ? 'Kembali menulis' : 'Pratinjau' }}</button>
      <div class="commit">
        <fieldset class="switch" :disabled="busy">
          <legend class="visually-hidden">Status setelah disimpan</legend>
          <label v-for="[value, label] in [['draft', 'Draf'], ['publish', 'Terbit']]" :key="value">
            <input v-model="form.status" type="radio" name="status" :value="value"><span>{{ label }}</span>
          </label>
        </fieldset>
        <button form="editor" type="submit" class="primary" :disabled="busy || !!processing">{{ busy ? 'Menyimpan…' : saveFailed ? 'Coba simpan lagi' : 'Simpan' }}</button>
      </div>
    </div>

    <form v-show="!preview" id="editor" class="workspace" novalidate @submit.prevent="submit">
      <RichArticleEditor ref="bodyInput" v-model="form.body_md" :disabled="busy || processing === 'cover'" :error="errors.body_md"
        @edit="emit('clear-error', 'body_md')" @processing="imageProcessing('body', $event)">
        <textarea id="title" ref="titleInput" class="title-input" name="title" rows="1" :value="form.title" aria-label="Judul artikel" placeholder="Judul artikel"
          :disabled="busy" :aria-invalid="!!errors.title" :aria-describedby="errors.title ? 'title-error' : undefined"
          @input="editTitle" @keydown.enter="finishTitle"></textarea>
        <p v-if="errors.title" id="title-error" class="field-error">{{ errors.title }}</p>
      </RichArticleEditor>
      <ArticleDetails :id="id" :author="author" v-model:cover="form.cover" v-model:summary="form.summary" v-model:tags="form.tags" v-model:slug="form.slug"
        v-model:published-at="form.published_at" :title="form.title" :errors="errors" :disabled="busy" :processing="processing === 'body'"
        @clear-error="emit('clear-error', $event)" @processing="imageProcessing('cover', $event)" @remove="askDelete" />
    </form>

    <section v-if="preview" class="article-preview" aria-label="Pratinjau artikel">
      <img v-if="form.cover" class="preview-cover" :src="form.cover" alt="">
      <p v-if="form.published_at" class="meta">{{ formatDate(form.published_at) }}</p>
      <h2 class="preview-title">{{ form.title.trim() || 'Tanpa judul' }}</h2>
      <p v-if="form.summary.trim()" class="preview-summary">{{ form.summary }}</p>
      <Preview :body="form.body_md" />
    </section>

    <Teleport to="body">
      <dialog ref="deleteDialog" class="dialog" aria-labelledby="delete-title" aria-describedby="delete-text" @close="confirmDelete">
        <form method="dialog">
          <h2 id="delete-title">Hapus artikel ini?</h2>
          <p id="delete-text">“{{ form.title.trim() || 'Tanpa judul' }}” akan hilang dari CMS dan portofolio. Tindakan ini tidak dapat dibatalkan.</p>
          <div class="dialog-actions">
            <button class="danger-action" value="delete">Hapus artikel</button>
            <button class="secondary" value="cancel" autofocus>Batal</button>
          </div>
        </form>
      </dialog>
    </Teleport>
  </main>
</template>
