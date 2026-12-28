<script setup>
import { computed } from 'vue'
import ArticleRows from '../ArticleRows.vue'

const props = defineProps({ articles: { type: Array, required: true }, busy: Boolean, message: String })
const emit = defineEmits(['create', 'open', 'list', 'reload'])
// The owner API returns articles in descending creation ID order.
const drafts = computed(() => props.articles.filter(article => article.status === 'draft'))
const recent = computed(() => props.articles.slice(0, 4))
</script>

<template>
  <main class="dashboard">
    <header class="dash-head">
      <h1 id="page-heading" tabindex="-1">Dashboard</h1>
      <button v-if="articles.length" class="primary" :disabled="busy" @click="emit('create')"><span aria-hidden="true">+</span> Tulis artikel</button>
    </header>
    <div v-if="message" class="notice error" role="alert">{{ message }} <button :disabled="busy" @click="emit('reload')">Muat ulang</button></div>
    <dl class="dash-totals" aria-label="Ringkasan koleksi">
      <div><dt>Total artikel</dt><dd>{{ articles.length }}</dd></div>
      <div><dt>Draf</dt><dd>{{ drafts.length }}</dd></div>
      <div><dt>Terbit</dt><dd>{{ articles.length - drafts.length }}</dd></div>
    </dl>
    <section v-if="drafts.length" class="draft-feature" aria-labelledby="draft-heading">
      <div><h2 id="draft-heading">Lanjutkan draf</h2><p>{{ drafts[0].title }}</p></div>
      <button class="feature-action" :disabled="busy" @click="emit('open', drafts[0].id)">Buka draf <span aria-hidden="true">→</span></button>
    </section>
    <section v-if="articles.length" aria-labelledby="recent-heading">
      <div class="recent-head">
        <h2 id="recent-heading">Artikel terbaru</h2>
        <button :disabled="busy" @click="emit('list')">Lihat semua <span aria-hidden="true">→</span></button>
      </div>
      <ArticleRows :articles="recent" :busy="busy" @open="emit('open', $event)" />
    </section>
    <section v-else class="dash-empty">
      <div><h2>Belum ada artikel</h2><p>Mulai koleksi Anda dengan draf pertama.</p>
        <button class="primary" :disabled="busy" @click="emit('create')">Tulis artikel</button></div>
      <img src="/lembar.svg" alt="">
    </section>
  </main>
</template>
