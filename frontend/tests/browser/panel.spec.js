import { test, expect } from '@playwright/test'

const articleSource = [
  'API menyajikan artikel yang sudah terbit.', '',
  '```go', 'if terbit {', '    kirim()', '}', '```', '',
  '```mermaid', 'flowchart LR', '    CMS --> API', '    API --> Aplikasi', '```',
].join('\n')

async function mockOwner(page, initial = []) {
  const records = new Map(initial.map(record => [record.id, record]))
  const state = { records, fail: false, writes: 0, tokens: [], locked: false }
  await page.route('**/api/owner/**', async route => {
    const req = route.request()
    const path = new URL(req.url()).pathname.replace('/api/owner', '')
    const method = req.method()
    if (path === '/session' && method === 'POST') {
      if (state.locked) return route.fulfill({ status: 429, json: { error: 'Terlalu banyak percobaan masuk. Coba lagi dalam 15 menit.' } })
      if (req.postDataJSON().password !== 'contoh') return route.fulfill({ status: 401 })
      return route.fulfill({ status: 204, headers: { 'Set-Cookie': 'owner=contoh; Path=/api/owner; HttpOnly; SameSite=Strict' } })
    }
    if (!(await req.headerValue('cookie'))?.includes('owner=contoh')) return route.fulfill({ status: 401 })
    if (path === '/session' && method === 'DELETE') {
      return route.fulfill({ status: 204, headers: { 'Set-Cookie': 'owner=; Path=/api/owner; Max-Age=0' } })
    }
    if (path === '/tokens' && method === 'GET') return route.fulfill({ json: state.tokens })
    if (path === '/tokens' && method === 'POST') {
      const token = { id: state.tokens.length + 1, name: req.postDataJSON().name, created_at: '2026-12-28T10:00:00+07:00' }
      state.tokens = [token, ...state.tokens]
      return route.fulfill({ status: 201, json: { ...token, token: 'lembar_RAHASIA' } })
    }
    if (path.startsWith('/tokens/')) {
      if (state.fail) return route.fulfill({ status: 503 })
      state.tokens = state.tokens.filter(token => token.id !== Number(path.split('/').at(-1)))
      return route.fulfill({ status: 204 })
    }
    if (path === '/articles' && method === 'GET') {
      return route.fulfill({ json: [...records.values()].map(({ body_md, ...item }) => item) })
    }
    const id = Number(path.split('/').at(-1))
    if (id && method === 'GET') return route.fulfill({ json: records.get(id) })
    if (method === 'DELETE') {
      if (state.fail) return route.fulfill({ status: 503 })
      records.delete(id)
      return route.fulfill({ status: 204 })
    }
    if (method === 'POST' || method === 'PUT') {
      state.writes++
      if (state.fail) return route.fulfill({ status: 503 })
      if ([...records.values()].some(record => record.id !== id && record.slug && record.slug === req.postDataJSON().slug)) {
        return route.fulfill({ status: 422, json: { fields: { slug: 'Slug ini sudah dipakai artikel lain.' } } })
      }
      const record = { ...records.get(id), id: id || Math.max(0, ...records.keys()) + 1, ...req.postDataJSON() }
      records.set(record.id, record)
      return route.fulfill({ status: id ? 200 : 201, json: record })
    }
    return route.fulfill({ status: 405 })
  })
  return state
}

async function login(page) {
  await page.getByLabel('Kata sandi').fill('contoh')
  await page.getByRole('button', { name: 'Masuk', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()
}

async function capture(page, info, name) {
  await page.evaluate(() => document.fonts.ready)
  await page.screenshot({ path: info.outputPath(name + '.png') })
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
}

test('format dan gambar terkompresi bertahan setelah simpan dan buka ulang', async ({ page }) => {
  const state = await mockOwner(page)
  await page.goto('/')
  await login(page)
  await page.getByRole('button', { name: 'Tulis artikel' }).click()
  await page.locator('#title').fill('Ilustrasi')
  const editor = page.getByRole('textbox', { name: 'Isi artikel', exact: true })
  await editor.fill('Keterangan')
  await editor.press('Control+a')
  await page.getByRole('button', { name: 'Tebal', exact: true }).click()
  await page.getByRole('button', { name: 'Miring', exact: true }).click()
  await editor.press('End')
  await editor.press('Enter')
  const png = await page.evaluate(() => {
    const canvas = document.createElement('canvas')
    canvas.width = 2400
    canvas.height = 1000
    const ctx = canvas.getContext('2d')
    const gradient = ctx.createLinearGradient(0, 0, 2400, 1000)
    gradient.addColorStop(0, '#5046e5')
    gradient.addColorStop(1, '#70e0ab')
    ctx.fillStyle = gradient
    ctx.fillRect(0, 0, 2400, 1000)
    return canvas.toDataURL().split(',')[1]
  })
  const upload = { name: 'Ilustrasi.png', mimeType: 'image/png', buffer: Buffer.from(png, 'base64') }
  await page.getByLabel('Berkas sampul').setInputFiles(upload)
  await expect(page.getByRole('img', { name: 'Pratinjau sampul' })).toBeVisible()
  await page.getByLabel('Pilih berkas gambar').setInputFiles(upload)
  await expect(editor.locator('img')).toBeVisible()
  await expect(page.locator('.image-feedback')).toContainText('Ukuran gambar')
  await page.getByRole('button', { name: 'Simpan', exact: true }).click()
  await expect(page.getByRole('status')).toHaveText('Draf tersimpan.')
  const source = state.records.get(1).body_md
  expect(source).toContain('data:image/webp;base64,')
  expect(source.length).toBeLessThan(png.length)
  await page.getByRole('button', { name: 'Daftar artikel' }).click()
  const thumbnail = page.locator('.article-card .cover-art img')
  await expect(thumbnail).toBeVisible()
  expect(await thumbnail.evaluate(img => img.naturalWidth)).toBe(1600)
  await page.locator('.article-card').click()
  await expect(editor.locator('strong em, em strong')).toHaveText('Keterangan')
  await expect(editor.getByRole('img', { name: 'Ilustrasi' })).toBeVisible()
  expect(await editor.locator('img').evaluate(img => img.naturalWidth)).toBe(1600)
  await page.getByRole('button', { name: 'Pratinjau', exact: true }).click()
  await expect(page.getByRole('region', { name: 'Pratinjau artikel' }).getByRole('img', { name: 'Ilustrasi' })).toBeVisible()
  await page.getByRole('button', { name: 'Kembali menulis' }).click()
  await page.getByRole('button', { name: 'Hapus sampul' }).click()
  await page.getByRole('button', { name: 'Simpan', exact: true }).click()
  await expect(page.getByRole('status')).toHaveText('Draf tersimpan.')
  await page.getByRole('button', { name: 'Daftar artikel' }).click()
  await expect(page.locator('.article-card .raster')).toBeVisible()
})

test('masuk, validasi, membuat draf, membuka ulang, keluar', async ({ page }, info) => {
  const state = await mockOwner(page)
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Masuk ke Lembar' })).toBeVisible()
  await capture(page, info, 'masuk')
  await page.getByLabel('Kata sandi').fill('keliru')
  await page.getByRole('button', { name: 'Masuk', exact: true }).click()
  await expect(page.getByRole('alert')).toContainText('Sandi salah')
  await expect(page.getByLabel('Kata sandi')).toBeFocused()
  await login(page)
  await expect(page.getByRole('heading', { name: 'Belum ada artikel' })).toBeVisible()
  await page.getByRole('navigation').getByRole('button', { name: 'Artikel', exact: true }).click()
  await capture(page, info, 'kosong')
  await page.getByRole('button', { name: 'Tulis artikel' }).click()
  await expect(page.getByRole('radio', { name: 'Draf' })).toBeChecked()
  await page.getByRole('button', { name: 'Simpan', exact: true }).click()
  await expect(page.getByLabel('Judul artikel', { exact: true })).toBeFocused()
  await expect(page.locator('#body-error')).toBeVisible()
  expect(state.writes).toBe(0)
  await capture(page, info, 'validasi')
  const body = 'Tulisan untuk pembaca.'
  await page.getByLabel('Judul artikel', { exact: true }).fill('Artikel uji')
  await page.getByRole('textbox', { name: 'Isi artikel', exact: true }).fill(body)
  await page.getByRole('button', { name: 'Simpan', exact: true }).click()
  await expect(page.getByRole('status')).toHaveText('Draf tersimpan.')
  await page.getByRole('button', { name: 'Daftar artikel' }).click()
  await page.getByRole('button', { name: 'Buka Artikel uji, draf' }).click()
  await expect(page.locator('#body')).toHaveText(body)
  await page.getByRole('button', { name: 'Keluar' }).click()
  await expect(page.getByLabel('Kata sandi')).toBeVisible()
  expect(state.records.size).toBe(1)
  expect(state.records.get(1).body_md).toBe(body)
})

test('daftar campuran, revisi terbit, gagal menarik lalu simpan ulang di ID semula', async ({ page }, info) => {
  const initial = [
    [24, 'Jalur baca artikel', 'publish'], [23, 'Menyusun indeks SQLite', 'draft'],
    [22, 'Membaca log layanan', 'publish'], [21, 'Catatan tentang Markdown', 'draft'],
    [20, 'Menyimpan konfigurasi', 'publish'],
  ].map(([id, title, status]) => ({ id, title, status, body_md: articleSource }))
  const state = await mockOwner(page, initial)
  await page.goto('/')
  await login(page)
  await expect(page.locator('.article-row')).toHaveCount(4)
  await page.getByRole('button', { name: 'Buka draf' }).click()
  await expect(page.locator('#title')).toHaveValue('Menyusun indeks SQLite')
  await page.locator('#title').fill('Masukan lokal')
  page.once('dialog', dialog => dialog.dismiss())
  const dashboard = page.getByRole('navigation').getByRole('button', { name: 'Dashboard' })
  await dashboard.click()
  await expect(page.locator('#title')).toHaveValue('Masukan lokal')
  page.once('dialog', dialog => dialog.accept())
  await dashboard.click()
  await page.getByRole('button', { name: 'Lihat semua (5)' }).click()
  await expect(page.locator('.tabs label')).toHaveText(['Semua 5', 'Terbit 3', 'Draf 2'])
  await capture(page, info, 'daftar')
  await page.getByRole('button', { name: 'Buka Jalur baca artikel, terbit' }).click()
  await expect(page.getByRole('radio', { name: 'Terbit' })).toBeChecked()
  const content = 'Revisi: ' + articleSource
  await page.locator('#body').press('Control+Home')
  await page.keyboard.insertText('Revisi: ')
  await page.getByRole('button', { name: 'Pratinjau', exact: true }).click()
  await expect(page.getByRole('img', { name: 'Diagram alur' })).toBeVisible()
  await page.getByRole('button', { name: 'Kembali menulis' }).click()
  await capture(page, info, 'editor')
  await page.getByRole('button', { name: 'Simpan', exact: true }).click()
  await expect(page.getByRole('status')).toContainText('Revisi tersimpan')
  expect(state.records.get(24)).toEqual({ ...initial[0], body_md: content })
  await page.getByLabel('Judul artikel', { exact: true }).fill('Revisi judul')
  await page.getByRole('radio', { name: 'Draf' }).check()
  expect(state.writes).toBe(1)
  state.fail = true
  await page.getByRole('button', { name: 'Simpan', exact: true }).click()
  await expect(page.getByRole('alert')).toContainText('Versi terbit masih tersedia di API')
  expect(state.records.get(24).status).toBe('publish')
  await expect(page.locator('#title')).toHaveValue('Revisi judul')
  await expect(page.locator('#body')).toContainText('Revisi: API')
  await expect(page.getByRole('radio', { name: 'Draf' })).toBeChecked()
  await capture(page, info, 'simpan-gagal')
  state.fail = false
  await page.getByRole('button', { name: 'Coba simpan lagi' }).click()
  await expect(page.getByRole('status')).toContainText('Draf tersimpan')
  expect(state.records.size).toBe(5)
  expect(state.records.get(24)).toEqual({ id: 24, title: 'Revisi judul', body_md: content, status: 'draft' })
  await page.getByRole('button', { name: 'Daftar artikel' }).click()
  await expect(page.locator('.tabs label')).toHaveText(['Semua 5', 'Terbit 2', 'Draf 3'])
})

test('dua diagram lokal, fallback sumber, HTML dan tautan pasif', async ({ page }, info) => {
  const outgoing = []
  page.on('request', request => {
    if (/^https?:/.test(request.url()) && new URL(request.url()).hostname !== '127.0.0.1') outgoing.push(request.url())
  })
  const body = [articleSource, '```mermaid', 'erDiagram', ' OWNER ||--o{ ARTICLE : memiliki', '```',
    '```mermaid', 'flowchart TD', ' A -->', '```',
    '```mermaid', 'sequenceDiagram', ' A->>B: Hai', '```',
    '```mermaid', 'flowchart LR', ' A --> B', ' click B "https://example.invalid/page"', '```',
    '<b>HTML contoh</b>', '![contoh](https://example.invalid/image.png)'].join('\n')
  const record = { id: 24, title: 'Jalur baca artikel', status: 'draft', body_md: body }
  const state = await mockOwner(page, [record])
  await page.goto('/')
  await login(page)
  await page.getByRole('button', { name: 'Buka draf' }).click()
  await page.getByRole('button', { name: 'Pratinjau', exact: true }).click()
  const preview = page.getByRole('region', { name: 'Pratinjau artikel' })
  await expect(preview.getByRole('img', { name: 'Diagram alur' })).toBeVisible()
  await expect(preview.getByRole('img', { name: 'Diagram relasi entitas' })).toBeVisible()
  await expect(preview.locator('pre').filter({ hasText: 'flowchart TD' })).toContainText('A -->')
  await expect(preview.locator('pre').filter({ hasText: 'sequenceDiagram' })).toBeVisible()
  await expect(preview.locator('pre').filter({ hasText: 'click B' })).toBeVisible()
  await expect(preview).toContainText('<b>HTML contoh</b>')
  await expect(preview.locator('a, script, b:not(.pane-head b)')).toHaveCount(0)
  expect(outgoing).toEqual([])
  await page.getByRole('button', { name: 'Simpan', exact: true }).click()
  await page.getByRole('button', { name: 'Daftar artikel' }).click()
  await page.getByRole('button', { name: 'Buka Jalur baca artikel, draf' }).click()
  await expect(page.locator('#body pre').first()).toContainText('    kirim()')
  expect(state.records.get(24).body_md).toBe(body)
})

test('detail portofolio tersimpan dan slug ganda ditandai', async ({ page }, info) => {
  const state = await mockOwner(page, [{ id: 1, title: 'Lama', slug: 'belajar-go', status: 'publish', body_md: 'Isi', tags: ['Go'], summary: '' }])
  await page.goto('/')
  await login(page)
  await page.getByRole('button', { name: 'Tulis artikel' }).click()
  await page.getByLabel('Judul artikel', { exact: true }).fill('Belajar Go: dasar')
  await page.getByLabel('Judul artikel', { exact: true }).press('Enter')
  await expect(page.locator('#body')).toBeFocused()
  await page.keyboard.insertText('Isi artikel')
  await expect(page.locator('#slug-hint')).toHaveText('Dibuat dari judul: belajar-go-dasar')
  await page.getByLabel('Ringkasan').fill('Catatan singkat')
  await page.getByLabel('Tag', { exact: true }).fill(' Go,  REST API , ')
  await page.getByLabel('Slug alamat').fill('belajar-go')
  await page.getByLabel('Tanggal terbit').fill('2026-06-10')
  await page.getByRole('button', { name: 'Simpan', exact: true }).click()
  await expect(page.locator('#slug-error')).toContainText('sudah dipakai')
  await expect(page.getByLabel('Slug alamat')).toBeFocused()
  await capture(page, info, 'slug-ganda')
  await page.getByLabel('Slug alamat').fill('go-dasar')
  await expect(page.locator('#slug-error')).toHaveCount(0)
  await page.keyboard.press('Control+s')
  await expect(page.getByRole('status')).toHaveText('Draf tersimpan.')
  expect(state.records.get(2)).toEqual({ id: 2, title: 'Belajar Go: dasar', body_md: 'Isi artikel', status: 'draft',
    slug: 'go-dasar', summary: 'Catatan singkat', tags: ['Go', 'REST API'], published_at: '2026-06-10' })
  await expect(page.getByLabel('Tag', { exact: true })).toHaveValue('Go, REST API')
  await page.getByRole('button', { name: 'Pratinjau', exact: true }).click()
  const preview = page.getByRole('region', { name: 'Pratinjau artikel' })
  await expect(preview).toContainText('10 Jun 2026')
  await expect(preview).toContainText('Catatan singkat')
  await capture(page, info, 'pratinjau')
})

test('cari, saring, dan hapus artikel setelah konfirmasi', async ({ page }, info) => {
  const state = await mockOwner(page, [
    { id: 3, title: 'Menata layanan Go', status: 'publish', body_md: 'A', tags: ['Backend'], published_at: '2026-06-10' },
    { id: 2, title: 'Indeks SQLite', status: 'draft', body_md: 'B', summary: 'Kueri daftar pada backend' },
    { id: 1, title: 'Komponen Vue', status: 'publish', body_md: 'C' },
  ])
  await page.goto('/')
  await login(page)
  await page.getByRole('navigation').getByRole('button', { name: 'Artikel', exact: true }).click()
  await page.getByLabel('Cari artikel').fill('backend')
  await expect(page.locator('.article-card strong')).toHaveText(['Menata layanan Go', 'Indeks SQLite'])
  await page.getByRole('radio', { name: 'Terbit' }).check()
  await expect(page.locator('.article-card strong')).toHaveText(['Menata layanan Go'])
  await page.getByLabel('Cari artikel').fill('tidak ada')
  await page.getByRole('button', { name: 'Hapus saringan' }).click()
  await expect(page.locator('.article-card')).toHaveCount(3)
  await page.getByRole('button', { name: 'Buka Menata layanan Go, terbit' }).click()
  const ask = page.getByRole('button', { name: 'Hapus artikel' })
  const dialog = page.getByRole('dialog', { name: 'Hapus artikel ini?' })
  await ask.click()
  await expect(dialog.getByRole('button', { name: 'Batal' })).toBeFocused()
  await capture(page, info, 'hapus')
  await page.keyboard.press('Escape')
  await expect(dialog).toBeHidden()
  expect(state.records.size).toBe(3)
  state.fail = true
  await ask.click()
  await dialog.getByRole('button', { name: 'Hapus artikel' }).click()
  await expect(page.getByRole('alert')).toContainText('belum dapat dihapus')
  await expect(page.locator('#title')).toHaveValue('Menata layanan Go')
  state.fail = false
  await ask.click()
  await dialog.getByRole('button', { name: 'Hapus artikel' }).click()
  await expect(page.locator('.article-card strong')).toHaveText(['Indeks SQLite', 'Komponen Vue'])
  expect([...state.records.keys()]).toEqual([2, 1])
})

test('judul bagian, daftar, kutipan, dan tautan tersimpan sebagai Markdown', async ({ page }) => {
  const state = await mockOwner(page)
  await page.goto('/')
  await login(page)
  await page.getByRole('button', { name: 'Tulis artikel' }).click()
  await page.getByLabel('Judul artikel', { exact: true }).fill('Format')
  const editor = page.locator('#body')
  const tool = name => page.getByRole('toolbar').getByRole('button', { name, exact: true })
  await editor.click()
  await tool('Judul bagian').click()
  await page.keyboard.type('Struktur')
  await expect(tool('Judul bagian')).toHaveAttribute('aria-pressed', 'true')
  await page.keyboard.press('Enter')
  await page.keyboard.type('situs')
  await page.keyboard.press('Shift+Home')
  await tool('Tautan').click()
  const dialog = page.getByRole('dialog', { name: 'Tautan' })
  await dialog.getByLabel('Alamat').fill('javascript:alert(1)')
  await dialog.getByRole('button', { name: 'Terapkan' }).click()
  await expect(dialog.getByRole('alert')).toBeVisible()
  await dialog.getByLabel('Alamat').fill('example.com/a_(b)')
  await page.keyboard.press('Enter')
  await expect(editor.locator('a')).toHaveAttribute('href', 'https://example.com/a_(b)')
  await page.keyboard.press('End')
  await page.keyboard.press('Enter')
  await tool('Kutipan').click()
  await page.keyboard.type('dikutip')
  await page.getByRole('button', { name: 'Simpan', exact: true }).click()
  await expect(page.getByRole('status')).toHaveText('Draf tersimpan.')
  expect(state.records.get(1).body_md).toBe('## Struktur\n\n[situs](https://example.com/a_%28b%29)\n\n> dikutip')
  await page.getByRole('button', { name: 'Daftar artikel' }).click()
  await page.locator('.article-card').click()
  await expect(editor.locator('h2')).toHaveText('Struktur')
  await expect(editor.locator('blockquote')).toHaveText('dikutip')
  await page.getByRole('button', { name: 'Pratinjau', exact: true }).click()
  const link = page.getByRole('region', { name: 'Pratinjau artikel' }).getByRole('link', { name: 'situs' })
  await expect(link).toHaveAttribute('rel', 'noopener noreferrer')
})

test('tampilan gelap mengikuti pengaturan sistem', async ({ page }, info) => {
  await page.emulateMedia({ colorScheme: 'dark' })
  await mockOwner(page, [{ id: 24, title: 'Jalur baca artikel', status: 'publish', body_md: articleSource, published_at: '2026-06-10' }])
  await page.goto('/')
  await login(page)
  await capture(page, info, 'gelap-dashboard')
  await page.getByRole('button', { name: 'Buka Jalur baca artikel, terbit' }).click()
  await capture(page, info, 'gelap-editor')
  expect(await page.evaluate(() => getComputedStyle(document.documentElement).backgroundColor)).toBe('rgb(23, 32, 27)')
})

test('kode yang diketik dan ditempel mempertahankan baris serta indentasi', async ({ page }) => {
  const state = await mockOwner(page)
  await page.goto('/')
  await login(page)
  await page.getByRole('button', { name: 'Tulis artikel' }).click()
  await page.getByLabel('Judul artikel', { exact: true }).fill('Kode')
  const editor = page.locator('#body')
  const paste = text => editor.evaluate((element, value) => {
    const data = new DataTransfer()
    data.setData('text/plain', value)
    element.dispatchEvent(new ClipboardEvent('paste', { clipboardData: data, bubbles: true, cancelable: true }))
  }, text)
  const save = async () => {
    await page.getByRole('button', { name: 'Simpan', exact: true }).click()
    await expect(page.getByRole('status')).toHaveText('Draf tersimpan.')
    return state.records.get(1).body_md
  }
  await editor.click()
  await page.getByRole('button', { name: 'Kode', exact: true }).click()
  await page.keyboard.type('if terbit {')
  await page.keyboard.press('Enter')
  await page.keyboard.type('    kirim()')
  await page.keyboard.press('Enter')
  await paste('}\r\n\nfunc lain() {\n\treturn\n}')
  await expect(editor.locator('pre')).toHaveCount(1)
  const code = 'if terbit {\n    kirim()\n}\n\nfunc lain() {\n\treturn\n}'
  expect(await save()).toBe('```\n' + code + '\n```')
  await editor.press('Control+End')
  await page.keyboard.press('Enter')
  await page.keyboard.press('Enter')
  await page.keyboard.type('Penutup')
  await expect(editor.locator('> p')).toHaveText('Penutup')
  expect(await save()).toBe('```\n' + code + '\n```\n\nPenutup')
  await page.getByRole('button', { name: 'Daftar artikel' }).click()
  await page.locator('.article-card').click()
  await editor.locator('pre').click()
  await page.keyboard.press('Control+Home')
  await page.keyboard.type('// awal')
  await page.keyboard.press('Enter')
  expect(await save()).toBe('```\n// awal\n' + code + '\n```\n\nPenutup')
})

test('token AI dibuat sekali tampil, disalin, dan dicabut setelah konfirmasi', async ({ page, context }, info) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  const state = await mockOwner(page)
  state.locked = true
  await page.goto('/')
  await page.getByLabel('Kata sandi').fill('contoh')
  await page.getByRole('button', { name: 'Masuk', exact: true }).click()
  await expect(page.getByRole('alert')).toContainText('Coba lagi dalam 15 menit')
  state.locked = false
  await login(page)
  const nav = page.getByRole('navigation').getByRole('button', { name: 'Akses AI' })
  await nav.click()
  await expect(page.getByRole('heading', { name: 'Akses AI' })).toBeFocused()
  await page.getByLabel('Nama token').fill('Claude Duet')
  await page.getByRole('button', { name: 'Buat token' }).click()
  await expect(page.getByRole('heading', { name: 'Hubungkan Claude Duet' })).toBeFocused()
  await page.getByRole('button', { name: 'Salin nilai header authorization' }).click()
  await expect(page.getByText('Tersalin')).toBeVisible()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('Bearer lembar_RAHASIA')
  await expect(page.getByText('http://127.0.0.1:4179/mcp', { exact: true })).toBeVisible()
  await capture(page, info, 'token-baru')
  await page.getByRole('navigation').getByRole('button', { name: 'Dashboard' }).click()
  await nav.click()
  await expect(page.getByText('lembar_RAHASIA')).toHaveCount(0)
  await expect(page.getByText('Belum dipakai')).toBeVisible()
  const revoke = page.getByRole('button', { name: 'Cabut Claude Duet' })
  const dialog = page.getByRole('dialog', { name: 'Cabut token ini?' })
  await revoke.click()
  await expect(dialog.getByRole('button', { name: 'Batal' })).toBeFocused()
  await page.keyboard.press('Escape')
  expect(state.tokens).toHaveLength(1)
  state.fail = true
  await revoke.click()
  await dialog.getByRole('button', { name: 'Cabut token' }).click()
  await expect(page.getByRole('alert')).toContainText('belum dapat dicabut')
  state.fail = false
  await revoke.click()
  await dialog.getByRole('button', { name: 'Cabut token' }).click()
  await expect(revoke).toHaveCount(0)
})

test('draf dari AI ditandai di daftar dan editor', async ({ page }, info) => {
  await mockOwner(page, [
    { id: 2, title: 'Menata log layanan Go', status: 'draft', body_md: 'Isi [ISI: contoh proyek]', author: 'Claude Duet', updated_at: '2026-12-28T03:00:00Z' },
    { id: 1, title: 'Milik sendiri', status: 'publish', body_md: 'Isi' },
  ])
  await page.goto('/')
  await login(page)
  await expect(page.locator('.article-row .chip.ai')).toHaveCount(1)
  await capture(page, info, 'dashboard-ai')
  await page.getByRole('navigation').getByRole('button', { name: 'Artikel', exact: true }).click()
  await capture(page, info, 'daftar-ai')
  await page.getByRole('button', { name: 'Buka Menata log layanan Go, draf, dibuat AI' }).click()
  await expect(page.locator('.author-note')).toContainText('Dibuat oleh Claude Duet.')
  await capture(page, info, 'editor-ai')
})

test('kode, tabel, dan kata panjang tetap di dalam lembar editor', async ({ page }, info) => {
  const line = 'const hasil = await layanan.kirimPermintaan(alamat, pilihan, tajuk, isi, batasWaktu, percobaanUlang, pencatat, penutup)'
  const body = ['```js', line, '```', '', '- butir', '', '  ```js', '  ' + line, '  ```', '',
    '| ' + 'Kolom lebar | '.repeat(14), '|' + '---|'.repeat(14), '| ' + 'isi_panjang | '.repeat(14), '', 'a'.repeat(300)].join('\n')
  await mockOwner(page, [{ id: 1, title: 'T'.repeat(120), status: 'draft', body_md: body }])
  await page.goto('/')
  await login(page)
  await page.getByRole('button', { name: 'Buka draf' }).click()
  await page.locator('#body').press('Control+End')
  await page.keyboard.press('Enter')
  await page.getByRole('button', { name: 'Kode', exact: true }).click()
  await page.keyboard.insertText(line)
  const sheet = await page.locator('.composer').boundingBox()
  for (const block of await page.locator('#body, #body > *, #body li > pre').all()) {
    const box = await block.boundingBox()
    expect(box.x + box.width).toBeLessThanOrEqual(sheet.x + sheet.width)
  }
  await capture(page, info, 'isi-panjang')
})
