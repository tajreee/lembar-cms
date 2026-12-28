import test from 'node:test'
import assert from 'node:assert/strict'
import { changesOf, emptyArticle, fieldsOf, matchesArticle, slugify, validateArticle } from '../src/editor.js'
import { previewMarkdown } from '../src/markdown.js'
import { usePanel } from '../src/usePanel.js'
import { ApiError } from '../src/api.js'

test('T5 — judul 1–200 karakter Unicode dan isi asli', () => {
  const body_md = '   contoh\n    dengan indentasi\n\n'
  for (const title of [' A ', '  ' + '🍋'.repeat(200) + '  ']) {
    const form = { title, body_md, status: 'draft' }
    assert.deepEqual(validateArticle(form), {})
    assert.equal(fieldsOf(form).body_md, body_md)
  }
  assert.ok(validateArticle({ ...emptyArticle(), title: '🪴'.repeat(201) }).title)
  assert.deepEqual(Object.keys(validateArticle({ title: ' ', body_md: '\n\t', status: 'lain' })), ['title', 'body_md', 'status'])
})

test('T5 — perubahan bersifat lokal, gagal simpan dan sesi habis mempertahankan masukan', async () => {
  const article = { id: 25, title: 'Pertama', status: 'publish', body_md: 'Isi awal' }
  const calls = []
  let failure = new ApiError(500)
  const panel = usePanel({
    detail: async () => article, login: async () => {}, list: async () => [article],
    save: async (id, fields) => { calls.push([id, fields]); if (failure) throw failure; return { id, ...fields } },
  })
  await panel.open(25)
  const form = { title: 'Revisi', body_md: '  contoh\n    isi\n', status: 'draft' }
  panel.form.value = { ...form }
  assert.equal(calls.length, 0)
  await panel.save()
  assert.deepEqual(panel.saved.value, fieldsOf(article))
  assert.deepEqual(panel.form.value, form)
  assert.ok(panel.saveFailed.value)
  failure = new ApiError(401)
  await panel.save()
  assert.equal(panel.screen.value, 'login')
  await panel.login('sandi')
  assert.equal(panel.screen.value, 'editor')
  assert.deepEqual(panel.form.value, form)
  failure = null
  await panel.save()
  assert.deepEqual(calls, Array(3).fill([25, form]))
  assert.equal(panel.id.value, 25)
  assert.equal(panel.dirty.value, false)
})

test('T6 — pratinjau Markdown menjaga kode sebagai teks dan memblokir sumber luar', () => {
  const body = ['# Judul', '', '![gambar](https://example.invalid/asset)', '<b>teks</b>',
    '```js', '    contoh()', '```', '```mermaid', 'flowchart LR', 'A --> B', '```',
    '```mermaid', 'erDiagram', 'USER ||--o{ DOC : memiliki', '```',
    '```mermaid', 'sequenceDiagram', 'A->>B: Hai', '```',
    '```mermaid', 'flowchart TD', 'click A "https://example.invalid"', '```'].join('\n')
  const { html, diagrams } = previewMarkdown(body)
  assert.equal(diagrams.length, 2)
  assert.doesNotMatch(html, /<img|<a |<b>/)
  assert.match(html, /&lt;b&gt;teks/)
  assert.match(html, /    contoh\(\)\n/)
  assert.match(html, /sequenceDiagram/)
  assert.match(html, /click A/)
})

test('detail portofolio — hanya perubahan yang dikirim dan masukan diperiksa', () => {
  const saved = fieldsOf({ title: 'Go', body_md: 'Isi', status: 'publish', slug: 'go', tags: ['Go', 'API'], published_at: '2026-06-10' })
  assert.equal(saved.tags, 'Go, API')
  assert.deepEqual(changesOf(saved, saved), { title: 'Go', body_md: 'Isi', status: 'publish' })
  assert.deepEqual(changesOf({ ...saved, tags: '', summary: 'Baru' }, saved), { title: 'Go', body_md: 'Isi', status: 'publish', tags: [], summary: 'Baru' })
  const wrong = { ...saved, slug: '2026', summary: 'a'.repeat(301), tags: 'x'.repeat(41) }
  assert.deepEqual(Object.keys(validateArticle(wrong)), ['slug', 'summary', 'tags'])
  assert.deepEqual(validateArticle(saved), {})
  assert.deepEqual(['Belajar Go!', '字', '2026'].map(slugify), ['belajar-go', 'artikel', 'artikel-2026'])
  assert.ok(matchesArticle({ title: 'Menata Go', tags: ['Backend'] }, ' go BACK'))
  assert.ok(!matchesArticle({ title: 'Menata Go' }, 'vue'))
})

test('tautan — hanya alamat halaman dan surel yang aktif', () => {
  const { html } = previewMarkdown('[a](https://contoh.id) [b](javascript:alert(1)) [c](data:text/html,x) [d](//contoh.id) [e](/tentang) https://contoh.id')
  assert.deepEqual([...html.matchAll(/href="([^"]+)"/g)].map(match => match[1]), ['https://contoh.id', '/tentang'])
  assert.match(html, /target="_blank" rel="noopener noreferrer"/)
})
