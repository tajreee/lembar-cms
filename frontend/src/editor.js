// Text fields as the form holds them. Tags are edited as one comma-separated line.
const metadata = ['cover', 'slug', 'summary', 'tags', 'published_at']

export function emptyArticle() {
  return { title: '', body_md: '', status: 'draft', cover: '', slug: '', summary: '', tags: '', published_at: '' }
}

export function fieldsOf({ title, body_md, status, cover = '', slug = '', summary = '', tags = '', published_at = '' }) {
  return { title, body_md, status, cover, slug, summary, tags: Array.isArray(tags) ? tags.join(', ') : tags, published_at }
}

// The server keeps metadata that a request leaves out, so only edits are sent.
export function changesOf(form, saved) {
  const fields = fieldsOf(form)
  for (const key of metadata) if (fields[key] === saved[key]) delete fields[key]
  if ('tags' in fields) fields.tags = parseTags(fields.tags)
  return fields
}

export function parseTags(text) {
  return text.split(',').map(tag => tag.trim()).filter(Boolean)
}

export function formatArticleId(id) {
  return '#' + String(id).padStart(3, '0')
}

const months = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']

export function formatDate(value) {
  const [year, month, day] = value.slice(0, 10).split('-')
  return `${day} ${months[month - 1]} ${year}`
}

export function publicationText(article) {
  if (article.status !== 'publish') return 'Belum terbit'
  return article.published_at ? formatDate(article.published_at) : 'Tanpa tanggal'
}

// Mirrors the generated slug of the Go service for the hint under an empty field.
export function slugify(title) {
  let slug = title.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '')
  if (slug.length > 100) slug = slug.slice(0, 100).replace(/-[^-]*$/, '')
  if (!slug) return 'artikel'
  return /^\d+$/.test(slug) ? 'artikel-' + slug : slug
}

export function matchesArticle(article, text) {
  const words = text.toLowerCase().split(/\s+/).filter(Boolean)
  const content = [article.title, article.summary, ...(article.tags || [])].join(' ').toLowerCase()
  return words.every(word => content.includes(word))
}

export function textLength(text) {
  return Array.from(text.trim()).length
}

export function validateArticle({ title, body_md, status, slug = '', summary = '', tags = '' }) {
  const errors = {}
  if (!title.trim() || textLength(title) > 200) errors.title = 'Masukkan judul antara 1 dan 200 karakter.'
  if (!body_md.trim()) errors.body_md = 'Isi artikel wajib diisi.'
  if (status !== 'draft' && status !== 'publish') errors.status = 'Pilih Draf atau Terbit.'
  if (slug.trim() && (!/^[a-z0-9]+(-[a-z0-9]+)*$/.test(slug.trim()) || /^\d+$/.test(slug.trim()) || slug.trim().length > 100)) {
    errors.slug = 'Gunakan huruf kecil, angka, dan tanda hubung, dengan minimal satu huruf.'
  }
  if (textLength(summary) > 300) errors.summary = 'Ringkasan maksimal 300 karakter.'
  const list = parseTags(tags)
  if (list.length > 10 || list.some(tag => textLength(tag) > 40)) errors.tags = 'Gunakan maksimal 10 tag, masing-masing hingga 40 karakter.'
  return errors
}
