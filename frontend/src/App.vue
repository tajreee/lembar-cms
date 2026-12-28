<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import Brand from './Brand.vue'
import PanelNav from './PanelNav.vue'
import DashboardView from './views/DashboardView.vue'
import LoginView from './views/LoginView.vue'
import ArticleListView from './views/ArticleListView.vue'
import ArticleEditorView from './views/ArticleEditorView.vue'
import AssistantView from './views/AssistantView.vue'
import { usePanel } from './usePanel.js'

const {
  screen, busy, articles, message, id, author, form, dirty, errors, notice, saveFailed,
  filter, dashboard, list, login, logout, edit, open, save, remove, tokens, newToken, assistants, addToken, removeToken,
} = usePanel()

const processingImage = ref(false)

watch([screen, id], ([page, articleId]) => {
  const titles = { login: 'Masuk', dashboard: 'Dashboard', list: 'Daftar artikel', assistants: 'Akses AI', editor: articleId === null ? 'Artikel baru' : 'Sunting artikel' }
  document.title = (titles[page] || 'Panel pribadi') + ' · Lembar'
})
watch(screen, async () => {
  await nextTick()
  window.scrollTo(0, 0)
  document.getElementById('page-heading')?.focus({ preventScroll: true })
})
function warnBeforeUnload(event) {
  if (screen.value === 'editor' && dirty.value) event.preventDefault()
}
onMounted(() => {
  window.addEventListener('beforeunload', warnBeforeUnload)
  dashboard()
})
onBeforeUnmount(() => window.removeEventListener('beforeunload', warnBeforeUnload))

function leave(action) {
  if (screen.value !== 'editor' || !dirty.value || window.confirm('Tinggalkan perubahan yang belum disimpan?')) action()
}
</script>

<template>
  <LoginView v-if="screen === 'login'" :busy="busy" :message="message" :login="login" />
  <template v-else-if="screen === 'loading'">
    <header class="topbar"><Brand /></header>
    <main class="page">
      <p role="status">{{ message || 'Memuat daftar artikel…' }}</p>
      <button v-if="message" class="primary" :disabled="busy" @click="dashboard">Coba lagi</button>
    </main>
  </template>
  <div v-else class="panel-shell">
    <PanelNav :screen="screen" :busy="busy || processingImage" @dashboard="leave(dashboard)" @list="leave(list)" @assistants="leave(assistants)" @logout="leave(logout)" />
    <DashboardView v-if="screen === 'dashboard'" :articles="articles" :busy="busy" :message="message"
      @create="edit(null)" @open="open" @list="list" @reload="dashboard" />
    <ArticleListView v-else-if="screen === 'list'" v-model:filter="filter" :articles="articles" :busy="busy" :message="message"
      @create="edit(null)" @open="open" @reload="list" />
    <AssistantView v-else-if="screen === 'assistants'" :tokens="tokens" :created="newToken" :busy="busy" :message="message" :add="addToken" @remove="removeToken" />
    <ArticleEditorView v-else v-model:form="form"
      :id="id" :author="author" :busy="busy" :message="message"
      :notice="notice" :errors="errors" :save-failed="saveFailed" :save="save"
      @remove="remove" @processing="processingImage = $event" @back="leave(list)" @clear-error="field => delete errors[field]" />
  </div>
</template>
