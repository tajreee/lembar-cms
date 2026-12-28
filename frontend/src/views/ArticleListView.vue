<script setup>
import { computed } from 'vue'
import { PhMagnifyingGlass } from '@phosphor-icons/vue'
import CoverArt from '../CoverArt.vue'
import { matchesArticle, publicationText } from '../editor.js'

const props = defineProps({
  articles: { type: Array, required: true },
  busy: Boolean,
  message: String,
})
const filter = defineModel('filter', { type: Object, required: true })
const emit = defineEmits(['create', 'open', 'reload'])

const found = computed(() => props.articles.filter(article => matchesArticle(article, filter.value.text)))
const shown = computed(() => found.value.filter(article => !filter.value.status || article.status === filter.value.status))
const statuses = computed(() => [['', 'Semua'], ['publish', 'Terbit'], ['draft', 'Draf']].map(([value, label]) => ({
  value, label, count: found.value.filter(article => !value || article.status === value).length,
})))

function reset() {
  filter.value = { text: '', status: '' }
}
</script>

<template>
  <main class="page">
    <header class="page-head">
      <h1 id="page-heading" tabindex="-1">Artikel</h1>
      <button v-if="articles.length" class="primary" :disabled="busy" @click="emit('create')">Tulis artikel</button>
    </header>
    <div v-if="message" class="notice error" role="alert">{{ message }} <button class="text-button" :disabled="busy" @click="emit('reload')">Muat ulang</button></div>
    <template v-if="articles.length">
      <search class="filters">
        <div class="search-field">
          <PhMagnifyingGlass :size="20" aria-hidden="true" />
          <input v-model="filter.text" type="search" name="q" aria-label="Cari artikel" placeholder="Cari judul, ringkasan, atau tag"
            autocomplete="off" autocorrect="off" autocapitalize="none" spellcheck="false">
        </div>
        <fieldset class="tabs">
          <legend class="visually-hidden">Saring menurut status</legend>
          <label v-for="item in statuses" :key="item.value">
            <input v-model="filter.status" type="radio" name="filter-status" :value="item.value">
            <span>{{ item.label }} <span class="meta">{{ item.count }}</span></span>
          </label>
        </fieldset>
      </search>
      <p class="visually-hidden" role="status">{{ shown.length }} artikel ditampilkan</p>
      <ul v-if="shown.length" class="collection-grid" aria-label="Koleksi artikel">
        <li v-for="article in shown" :key="article.id">
          <button class="article-card" :disabled="busy" :aria-label="'Buka ' + article.title + ', ' + (article.status === 'publish' ? 'terbit' : 'draf') + (article.author ? ', dibuat AI' : '')" @click="emit('open', article.id)">
            <CoverArt :src="article.cover" :seed="article.id" />
            <span class="card-body">
              <strong>{{ article.title }}</strong>
              <span class="card-summary">{{ article.summary || 'Belum ada ringkasan.' }}</span>
              <span class="card-foot">
                <span class="meta">{{ publicationText(article) }}</span>
                <span class="chips"><span v-if="article.author" class="chip ai">Dibuat AI</span><span class="chip" :class="article.status">{{ article.status === 'publish' ? 'Terbit' : 'Draf' }}</span></span>
              </span>
            </span>
          </button>
        </li>
      </ul>
      <section v-else class="no-match">
        <h2>Tidak ada artikel yang cocok</h2>
        <button class="secondary" @click="reset">Hapus saringan</button>
      </section>
    </template>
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
