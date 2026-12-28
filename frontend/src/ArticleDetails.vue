<script setup>
import { computed } from 'vue'
import ArticleCover from './ArticleCover.vue'
import { slugify, textLength } from './editor.js'

const props = defineProps({ id: Number, author: String, title: String, status: String, disabled: Boolean, processing: Boolean, errors: { type: Object, required: true } })
const cover = defineModel('cover', { type: String, default: '' })
const summary = defineModel('summary', { type: String, default: '' })
const tags = defineModel('tags', { type: String, default: '' })
const slug = defineModel('slug', { type: String, default: '' })
const publishedAt = defineModel('publishedAt', { type: String, default: '' })
const emit = defineEmits(['clear-error', 'processing', 'remove'])

const summaryLength = computed(() => textLength(summary.value))
const describe = (field, hint) => [props.errors[field] && field + '-error', hint].filter(Boolean).join(' ') || undefined
</script>

<template>
  <aside class="details" aria-label="Detail artikel">
    <p v-if="author" class="author-note"><strong>Dibuat oleh {{ author }}.</strong> Periksa fakta dan bagian bertanda [ISI: …] sebelum menerbitkan.</p>
    <ArticleCover v-model="cover" :seed="id ?? 1" :error="errors.cover" :disabled="disabled || processing"
      @edit="emit('clear-error', 'cover')" @processing="emit('processing', $event)" />
    <div class="field">
      <div class="label-row"><label for="summary">Ringkasan</label><span id="summary-count" class="meta">{{ summaryLength }}/300</span></div>
      <textarea id="summary" v-model="summary" name="summary" rows="3" :disabled="disabled" :aria-invalid="!!errors.summary"
        :aria-describedby="describe('summary', 'summary-count')" @input="emit('clear-error', 'summary')"></textarea>
      <p v-if="errors.summary" id="summary-error" class="field-error">{{ errors.summary }}</p>
    </div>
    <div class="field">
      <label for="tags">Tag</label>
      <input id="tags" v-model="tags" name="tags" autocomplete="off" :disabled="disabled" :aria-invalid="!!errors.tags"
        :aria-describedby="describe('tags', 'tags-hint')" @input="emit('clear-error', 'tags')">
      <p v-if="errors.tags" id="tags-error" class="field-error">{{ errors.tags }}</p>
      <p id="tags-hint" class="hint">Pisahkan dengan koma.</p>
    </div>
    <div class="field">
      <label for="slug">Slug alamat</label>
      <input id="slug" v-model="slug" class="mono" name="slug" autocomplete="off" autocorrect="off" autocapitalize="none" spellcheck="false"
        :disabled="disabled" :aria-invalid="!!errors.slug" :aria-describedby="describe('slug', 'slug-hint')" @input="emit('clear-error', 'slug')">
      <p v-if="errors.slug" id="slug-error" class="field-error">{{ errors.slug }}</p>
      <p id="slug-hint" class="hint">
        <template v-if="slug.trim()">Mengubah slug memutus tautan lama ke artikel ini.</template>
        <template v-else-if="title.trim()">Dibuat dari judul: {{ slugify(title) }}</template>
        <template v-else>Dibuat dari judul jika dikosongkan.</template>
      </p>
    </div>
    <div class="field">
      <label for="published-at">Tanggal terbit</label>
      <input id="published-at" v-model="publishedAt" class="mono" name="published_at" type="date" :disabled="disabled" :aria-invalid="!!errors.published_at"
        :aria-describedby="describe('published_at', 'published-hint')" @input="emit('clear-error', 'published_at')">
      <p v-if="errors.published_at" id="published_at-error" class="field-error">{{ errors.published_at }}</p>
      <p id="published-hint" class="hint">Diisi otomatis saat pertama terbit.</p>
    </div>
    <button v-if="id !== null" type="button" class="text-button danger" :disabled="disabled || processing" @click="emit('remove')">Hapus artikel</button>
  </aside>
</template>
