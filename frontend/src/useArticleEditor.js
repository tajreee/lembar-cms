import { computed, ref } from 'vue'
import { emptyArticle, fieldsOf, validateArticle } from './editor.js'

export function useArticleEditor() {
  const id = ref(null)
  const author = ref('') // name of the AI token that wrote the draft
  const form = ref(emptyArticle())
  const saved = ref(emptyArticle())
  const errors = ref({})
  const success = ref('')
  const saveFailed = ref(false)
  const dirty = computed(() => Object.keys(saved.value).some(key => form.value[key] !== saved.value[key]))
  const notice = computed(() => {
    if (!dirty.value && success.value) return success.value
    if (saved.value.status === 'publish') {
      if (form.value.status === 'draft') return 'Draf dipilih. Artikel masih terbit selama perubahan belum disimpan.'
      return dirty.value ? 'Revisi belum disimpan. Aplikasi masih membaca versi terbit sebelumnya.' : 'Artikel terbit. Aplikasi dapat membaca versi tersimpan.'
    }
    if (form.value.status === 'publish') return 'Terbit dipilih. Artikel akan tersedia di API setelah disimpan.'
    return id.value === null ? 'Draf baru. Hanya Anda yang dapat membacanya.' : 'Artikel ini tersimpan sebagai draf.'
  })

  function load(article) {
    id.value = article?.id ?? null
    author.value = article?.author ?? ''
    form.value = article ? fieldsOf(article) : emptyArticle()
    saved.value = { ...form.value }
    errors.value = {}
    success.value = ''
    saveFailed.value = false
  }

  function validate() {
    errors.value = validateArticle(form.value)
    if (Object.keys(errors.value).length === 0) return true
    saveFailed.value = false
    success.value = ''
    return false
  }

  function acceptSave(article) {
    const withdrawn = saved.value.status === 'publish' && article.status === 'draft'
    load(article)
    if (article.status === 'publish') success.value = 'Revisi tersimpan dan tersedia di semua aplikasi.'
    else if (withdrawn) success.value = 'Draf tersimpan. Artikel telah ditarik dari API.'
    else success.value = 'Draf tersimpan.'
  }

  function rejectSave(error) {
    if (error.status === 422 && error.fields) {
      errors.value = error.fields
      return 'Periksa kolom yang ditandai.'
    }
    saveFailed.value = true
    return 'Simpan gagal. Teks Anda tetap di editor.' + (saved.value.status === 'publish' ? ' Versi terbit masih tersedia di API.' : '')
  }

  return {
    state: { id, author, form, saved, errors, success, saveFailed, dirty, notice },
    load, validate, acceptSave, rejectSave,
  }
}
