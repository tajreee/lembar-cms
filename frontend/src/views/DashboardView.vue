<script setup>
import { computed } from 'vue'
import ArticleRows from '../ArticleRows.vue'
import CoverArt from '../CoverArt.vue'
import { formatDate } from '../editor.js'

const props = defineProps({ articles: { type: Array, required: true }, busy: Boolean, message: String })
const emit = defineEmits(['create', 'open', 'list', 'reload'])
// The owner API returns articles in descending creation ID order.
const recent = computed(() => props.articles.slice(0, 4))
const draft = computed(() => props.articles.filter(article => article.status === 'draft')
  .reduce((latest, article) => !latest || (article.updated_at || '') > (latest.updated_at || '') ? article : latest, null))
</script>

<template>
  <main class="page">
    <header class="page-head">
      <h1 id="page-heading" tabindex="-1">Dashboard</h1>
      <button v-if="articles.length" class="primary" :disabled="busy" @click="emit('create')">Tulis artikel</button>
    </header>
    <div v-if="message" class="notice error" role="alert">{{ message }} <button class="text-button" :disabled="busy" @click="emit('reload')">Muat ulang</button></div>
    <section v-if="draft" class="draft-feature" aria-labelledby="draft-heading">
      <div>
        <h2 id="draft-heading">Lanjutkan draf</h2>
        <p class="draft-title">{{ draft.title }}</p>
        <p v-if="draft.updated_at" class="meta">Diubah {{ formatDate(draft.updated_at) }}</p>
        <button class="secondary" :disabled="busy" @click="emit('open', draft.id)">Buka draf</button>
      </div>
      <CoverArt :src="draft.cover" :seed="draft.id" />
    </section>
    <section v-if="articles.length" aria-labelledby="recent-heading">
      <div class="recent-head">
        <h2 id="recent-heading">Artikel terbaru</h2>
        <button class="text-button" :disabled="busy" @click="emit('list')">Lihat semua ({{ articles.length }})</button>
      </div>
      <ArticleRows :articles="recent" :busy="busy" @open="emit('open', $event)" />
    </section>
    <section v-else class="empty">
      <div>
        <h2>Belum ada artikel</h2>
        <p>Tulis artikel pertama untuk portofolio Anda. Artikel tersimpan sebagai draf sampai Anda menerbitkannya.</p>
        <button class="primary" :disabled="busy" @click="emit('create')">Tulis artikel</button>
      </div>
      <CoverArt :seed="1" />
    </section>
  </main>
</template>
