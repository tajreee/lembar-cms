export function emptyArticle() {
  return { title: '', body_md: '', status: 'draft', cover: '' }
}

export function fieldsOf({ title, body_md, status, cover = '' }) {
  return { title, body_md, status, cover }
}

export function formatArticleId(id) {
  return '#' + String(id).padStart(3, '0')
}

export function titleLength(title) {
  return Array.from(title.trim()).length
}

export function validateArticle({ title, body_md, status }) {
  const errors = {}
  if (!title.trim() || titleLength(title) > 200) errors.title = 'Masukkan judul antara 1 dan 200 karakter.'
  if (!body_md.trim()) errors.body_md = 'Isi artikel wajib diisi.'
  if (status !== 'draft' && status !== 'publish') errors.status = 'Pilih Draf atau Terbit.'
  return errors
}
