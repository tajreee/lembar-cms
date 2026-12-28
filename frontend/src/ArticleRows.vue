<script setup>
import { publicationText } from './editor.js'

defineProps({ articles: { type: Array, required: true }, busy: Boolean })
const emit = defineEmits(['open'])
</script>

<template>
  <ul class="article-list">
    <li v-for="article in articles" :key="article.id">
      <button class="article-row" :disabled="busy"
        :aria-label="'Buka ' + article.title + ', ' + (article.status === 'publish' ? 'terbit' : 'draf') + (article.author ? ', dibuat AI' : '')" @click="emit('open', article.id)">
        <span class="row-title">{{ article.title }} <span v-if="article.author" class="chip ai">Dibuat AI</span></span>
        <span class="meta">{{ publicationText(article) }}</span>
        <span class="chip" :class="article.status">{{ article.status === 'publish' ? 'Terbit' : 'Draf' }}</span>
      </button>
    </li>
  </ul>
</template>
