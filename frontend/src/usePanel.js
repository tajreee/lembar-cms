import { ref } from 'vue'
import { owner } from './api.js'
import { changesOf } from './editor.js'
import { useArticleEditor } from './useArticleEditor.js'

export function usePanel(api = owner) {
  const screen = ref('loading')
  const busy = ref(false)
  const articles = ref([])
  const editor = useArticleEditor()
  const { id, form, success } = editor.state
  const message = ref('')
  const filter = ref({ text: '', status: '' })
  let resumeEditor = false

  async function perform(action, failure) {
    if (busy.value) return
    busy.value = true
    message.value = ''
    success.value = ''
    try {
      await action()
    } catch (error) {
      if (error.status === 401 && screen.value !== 'login') {
        resumeEditor = screen.value === 'editor'
        articles.value = []
        message.value = resumeEditor ? 'Sesi berakhir. Masuk kembali untuk melanjutkan tulisan.' : ''
        screen.value = 'login'
      } else {
        message.value = typeof failure === 'function' ? failure(error) : failure
      }
    } finally {
      busy.value = false
    }
  }

  function loadArticles(destination) {
    return perform(async () => {
      articles.value = await api.list()
      screen.value = destination
    }, 'Daftar artikel belum dapat dimuat. Coba lagi.')
  }

  const list = () => loadArticles('list')
  const dashboard = () => loadArticles('dashboard')

  function login(password) {
    return perform(async () => {
      await api.login(password)
      articles.value = await api.list()
      screen.value = resumeEditor ? 'editor' : 'dashboard'
      resumeEditor = false
    }, error => error.status === 401 ? 'Sandi salah. Masukkan kembali kata sandi.' : 'Gagal masuk. Periksa koneksi dan coba lagi.')
  }

  function edit(article) {
    editor.load(article)
    message.value = ''
    screen.value = 'editor'
  }

  function open(articleId) {
    return perform(async () => edit(await api.detail(articleId)), 'Artikel belum dapat dibuka. Muat ulang daftar dan coba lagi.')
  }

  function save() {
    if (!editor.validate()) {
      message.value = ''
      return
    }
    return perform(async () => {
      const result = await api.save(id.value, changesOf(form.value, editor.state.saved.value))
      editor.acceptSave(result)
      screen.value = 'editor'
    }, editor.rejectSave)
  }

  function remove() {
    return perform(async () => {
      await api.remove(id.value)
      editor.load(null)
      articles.value = await api.list()
      screen.value = 'list'
    }, 'Artikel belum dapat dihapus. Coba lagi.')
  }

  function logout() {
    return perform(async () => {
      try {
        await api.logout()
      } catch (error) {
        if (error.status !== 401) throw error
      }
      articles.value = []
      filter.value = { text: '', status: '' }
      editor.load(null)
      resumeEditor = false
      screen.value = 'login'
    }, 'Gagal keluar. Coba lagi.')
  }

  return { screen, busy, articles, message, filter, ...editor.state, dashboard, list, login, logout, edit, open, save, remove }
}
