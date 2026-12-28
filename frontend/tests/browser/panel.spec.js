import { test, expect } from '@playwright/test'

const articleSource = [
  'API menyajikan artikel yang sudah terbit.', '',
  '```go', 'if terbit {', '    kirim()', '}', '```', '',
  '```mermaid', 'flowchart LR', '    CMS --> API', '    API --> Aplikasi', '```',
].join('\n')

async function mockOwner(page, initial = []) {
  const records = new Map(initial.map(record => [record.id, record]))
  const state = { records, fail: false, writes: 0 }
  await page.route('**/api/owner/**', async route => {
    const req = route.request()
    const path = new URL(req.url()).pathname.replace('/api/owner', '')
    const method = req.method()
    if (path === '/session' && method === 'POST') {
      if (req.postDataJSON().password !== 'contoh') return route.fulfill({ status: 401 })
      return route.fulfill({ status: 204, headers: { 'Set-Cookie': 'owner=contoh; Path=/api/owner; HttpOnly; SameSite=Strict' } })
    }
    if (!(await req.headerValue('cookie'))?.includes('owner=contoh')) return route.fulfill({ status: 401 })
    if (path === '/session' && method === 'DELETE') {
      return route.fulfill({ status: 204, headers: { 'Set-Cookie': 'owner=; Path=/api/owner; Max-Age=0' } })
    }
    if (path === '/articles' && method === 'GET') {
      return route.fulfill({ json: [...records.values()].map(({ id, title, status, cover }) => ({ id, title, status, cover })) })
    }
    const id = Number(path.split('/').at(-1))
    if (id && method === 'GET') return route.fulfill({ json: records.get(id) })
    if (method === 'POST' || method === 'PUT') {
      state.writes++
      if (state.fail) return route.fulfill({ status: 503 })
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
  const thumbnail = page.locator('.card-cover img')
  await expect(thumbnail).toBeVisible()
  expect(await thumbnail.evaluate(img => img.naturalWidth)).toBe(1600)
  await page.locator('.article-card').click()
  await expect(editor.locator('strong em, em strong')).toHaveText('Keterangan')
  await expect(editor.getByRole('img', { name: 'Ilustrasi' })).toBeVisible()
  expect(await editor.locator('img').evaluate(img => img.naturalWidth)).toBe(1600)
  await page.getByRole('button', { name: 'Pratinjau', exact: true }).click()
  await expect(page.getByRole('region', { name: 'Pratinjau artikel' }).getByRole('img', { name: 'Ilustrasi' })).toBeVisible()
  await page.getByRole('button', { name: 'Hapus sampul' }).click()
  await page.getByRole('button', { name: 'Simpan', exact: true }).click()
  await expect(page.getByRole('status')).toHaveText('Draf tersimpan.')
  await page.getByRole('button', { name: 'Daftar artikel' }).click()
  await expect(page.locator('.card-cover svg')).toBeVisible()
})

test('masuk, validasi, membuat draf, membuka ulang, keluar', async ({ page }, info) => {
  const state = await mockOwner(page)
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Masuk ke panel' })).toBeVisible()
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
  await expect(page.locator('.dash-totals dd')).toHaveText(['5', '2', '3'])
  await expect(page.locator('.dashboard .article-row')).toHaveCount(4)
  await page.getByRole('button', { name: 'Buka draf' }).click()
  await expect(page.locator('#title')).toHaveValue('Menyusun indeks SQLite')
  await page.locator('#title').fill('Masukan lokal')
  page.once('dialog', dialog => dialog.dismiss())
  const dashboard = page.getByRole('navigation').getByRole('button', { name: 'Dashboard' })
  await dashboard.click()
  await expect(page.locator('#title')).toHaveValue('Masukan lokal')
  page.once('dialog', dialog => dialog.accept())
  await dashboard.click()
  await page.getByRole('button', { name: 'Lihat semua' }).click()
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
  await dashboard.click()
  await expect(page.locator('.dash-totals dd')).toHaveText(['5', '3', '2'])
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
