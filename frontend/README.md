# Lembar — panel Vue

Panel pemilik CMS untuk menulis artikel dengan editor visual. Tombol **Simpan** menyimpan judul, isi, perubahan sampul, dan status dalam satu permintaan. Memilih **Draf** atau **Terbit** hanya mengubah pilihan di editor. Jika penyimpanan gagal, **Coba simpan lagi** mengirim ulang masukan yang masih terbuka.

## Menjalankan panel

Gunakan Node.js 22.12 atau lebih baru dan npm. Siapkan pemilik dan jalankan layanan Go di direktori `backend/`. Jalankan perintah berikut dari **`frontend/`**.

```sh
npm ci
npm run dev
```

Buka alamat lokal yang ditampilkan Vite. Target bawaan proksi `/api` adalah `http://127.0.0.1:8080`. Untuk target lain, atur `CMS_API_TARGET` di lingkungan proses Vite. Contoh PowerShell untuk layanan yang berjalan di port 8081:

```powershell
$env:CMS_API_TARGET = 'http://127.0.0.1:8081'
npm run dev
```

Panel memakai cookie sesi dari origin yang sama. Semua permintaan pengelolaan menggunakan `/api/owner`. Setelah sesi berakhir saat menyimpan, masuk kembali memulihkan masukan selama halaman tetap terbuka.

Setelah masuk, dashboard menampilkan draf yang terakhir diubah dan hingga empat artikel terbaru. Halaman **Artikel** menampilkan semua artikel sebagai kartu. Cari berdasarkan judul, ringkasan, atau tag, lalu saring menurut status. Tampilan terang atau gelap mengikuti pengaturan sistem.

Halaman **Akses AI** membuat dan mencabut token untuk asisten AI. Token hanya tampil sampai halaman ditinggalkan. Artikel dari AI bertanda **Dibuat AI** di daftar, dan editor menyebut nama tokennya.

## Build

```sh
npm run build
npm run preview
```

Build menghasilkan berkas statis di `frontend/dist/`. Pada hosting, sajikan berkas tersebut dari akar origin panel dan teruskan `/api/` ke layanan Go. Server preview lokal memakai pengaturan proksi yang sama dengan server pengembangan.

## Sampul, gambar, dan pratinjau

Panel **Detail artikel** memuat data yang dibaca situs portofolio: sampul, ringkasan, tag, slug, dan tanggal terbit. Semuanya opsional. Artikel tanpa sampul memakai pola raster di panel. Untuk ilustrasi di dalam tulisan, gunakan **Gambar** di bilah editor atau tempel gambar dari clipboard. Panel menerima JPG, PNG, dan WebP hingga 20 MiB, membatasi sisi terpanjang menjadi 1.600 piksel dan hasil hingga 2 MiB per gambar. Berkas kecil dipertahankan jika lebih hemat daripada WebP.

Bilah editor menyediakan judul bagian, subjudul, tebal, miring, tautan, dua jenis daftar, kutipan, kode, diagram, dan gambar. Di dalam blok kode, **Enter** membuat baris baru. Tekan **Enter** sekali lagi pada baris terakhir yang kosong untuk keluar dari blok. Pintasan yang tersedia adalah **Ctrl+S** untuk menyimpan, **Ctrl+B**, **Ctrl+I**, dan **Ctrl+K** untuk tautan.

**Pratinjau** menampilkan isi yang akan dibaca. API tetap mengirim isi dalam `body_md`. Blok berpagar dengan bahasa `mermaid` dapat menampilkan `flowchart` atau `erDiagram` sederhana. Contoh:

````markdown
```go
if terbit {
    kirim()
}
```

```mermaid
flowchart LR
    CMS --> API
    API --> Aplikasi
```

```mermaid
erDiagram
    OWNER ||--o{ ARTICLE : memiliki
```
````

Renderer Mermaid dimuat dari bundel lokal di frame terisolasi, lalu hasil ditampilkan sebagai gambar statis. Kode, HTML mentah, diagram yang gagal diproses, dan diagram dengan perintah interaktif tampil sebagai teks. Gambar yang disisipkan pemilik dapat ditampilkan dari data artikel. Sumber gambar eksternal diblokir. Tautan aktif hanya untuk alamat `http`, `https`, `mailto`, dan alamat di situs yang sama.

## Pengujian

```sh
npm test
npx playwright install chromium
npm run test:e2e
```

Jika Microsoft Edge sudah terpasang, gunakan `$env:PLAYWRIGHT_CHANNEL = 'msedge'` di PowerShell sebelum menjalankan `npm run test:e2e` sebagai pengganti pemasangan Chromium. Uji peramban membangun aplikasi, membuka server preview di port 4179, dan menyimulasikan API pemilik terisolasi untuk setiap kasus. Tangkapan layar hasil uji ada di `frontend/test-results/`.

Lima uji unit memeriksa batas masukan, keutuhan masukan saat simpan gagal atau sesi berakhir, perubahan yang dikirim, pencarian, tautan, dan pemrosesan Markdown. Dua puluh empat uji peramban menjalankan dua belas skenario pada desktop 1280 × 840 dan ponsel emulasi 390 × 844.

Verifikasi 28 Desember 2026 menggunakan Node.js 24 dan Edge: 5/5 uji unit dan 24/24 uji peramban lulus. Siklus T7 juga lulus melalui panel, layanan Go, dan PostgreSQL sementara.

## Desain

Tampilan mengikuti halaman `v2` pada [desain Lembar](../design/README.md). Token warna dan sudut ada di awal `src/style.css`.
