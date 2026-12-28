<script setup>
import { formatArticleId } from './editor.js'

defineProps({ articles: { type: Array, required: true }, busy: Boolean })
const emit = defineEmits(['open'])
</script>

<template>
  <div class="article-list">
    <div class="columns" aria-hidden="true"><span>ID</span><span>Judul artikel</span><span>Status</span></div>
    <button v-for="article in articles" :key="article.id" class="article-row" :disabled="busy"
      :aria-label="'Buka ' + article.title + ', ' + (article.status === 'publish' ? 'terbit' : 'draf')" @click="emit('open', article.id)">
      <span class="row-id">{{ formatArticleId(article.id) }}</span>
      <span class="row-title">{{ article.title }}</span>
      <span class="chip" :class="article.status">{{ article.status === 'publish' ? 'Terbit' : 'Draf' }}</span>
      <svg class="arrow" viewBox="0 0 18 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M1 8h14M9 2l6 6-6 6"/></svg>
    </button>
  </div>
</template>
