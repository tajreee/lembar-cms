<script setup>
import { computed } from 'vue'
import { formatArticleId } from '../editor.js'

const props = defineProps({
  articles: { type: Array, required: true },
  busy: Boolean,
  message: String,
})
const emit = defineEmits(['create', 'open', 'reload'])
const publishCount = computed(() => props.articles.filter(article => article.status === 'publish').length)
</script>

<template>
  <main class="list-page">
    <div class="list-head">
      <div>
        <h1 id="page-heading" tabindex="-1">Daftar artikel</h1>
        <p class="count">{{ articles.length }} artikel <template v-if="articles.length"><span>·</span> {{ publishCount }} terbit <span>·</span> {{ articles.length - publishCount }} draf</template></p>
      </div>
      <button v-if="articles.length" class="primary new-article" :disabled="busy" @click="emit('create')"><span aria-hidden="true">+</span> Artikel baru</button>
    </div>
    <div v-if="message" class="notice error" role="alert">{{ message }} <button :disabled="busy" @click="emit('reload')">Muat ulang</button></div>
    <ul v-if="articles.length" class="collection-grid" aria-label="Koleksi artikel">
      <li v-for="article in articles" :key="article.id">
        <button class="article-card" :disabled="busy" :aria-label="'Buka ' + article.title + ', ' + (article.status === 'publish' ? 'terbit' : 'draf')" @click="emit('open', article.id)">
          <span class="card-cover">
            <img v-if="article.cover" :src="article.cover" loading="lazy" alt="">
            <svg v-else width="31" height="31" viewBox="0 0 24 24" fill="none" stroke="currentColor" aria-hidden="true"><path d="M5 2h10l4 4v16H5z M14 2v5h5 M8 11h8 M8 15h6"/></svg>
          </span>
          <span class="card-id">{{ formatArticleId(article.id) }}</span>
          <strong>{{ article.title }}</strong>
          <span class="card-foot"><span class="chip" :class="article.status">{{ article.status === 'publish' ? 'Terbit' : 'Draf' }}</span>
            <svg class="arrow" viewBox="0 0 18 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M1 8h14M9 2l6 6-6 6"/></svg></span>
        </button>
      </li>
    </ul>
    <section v-else class="empty-list">
      <span class="empty-mark" aria-hidden="true"></span>
      <h2>Belum ada artikel</h2>
      <p>Mulai dengan menulis draf pertama Anda.</p>
      <button class="primary" :disabled="busy" @click="emit('create')"><span aria-hidden="true">+</span> Tulis artikel</button>
    </section>
  </main>
</template>
