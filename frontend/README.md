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

Setelah masuk, dashboard menampilkan jumlah artikel, draf, dan artikel terbit. **Buka draf** membuka draf dengan ID terbaru. Bagian **Artikel terbaru** menampilkan hingga empat artikel berdasarkan urutan pembuatan. Gunakan **Artikel** untuk membuka grid kartu. Setiap kartu menampilkan sampul atau ikon dokumen, judul, ID, dan status. Navigasi tampil di sidebar pada layar lebar dan di bilah atas pada layar di bawah 960 px.

## Build

```sh
npm run build
npm run preview
```

Build menghasilkan berkas statis di `frontend/dist/`. Pada hosting, sajikan berkas tersebut dari akar origin panel dan teruskan `/api/` ke layanan Go. Server preview lokal memakai pengaturan proksi yang sama dengan server pengembangan.

## Sampul, gambar, dan pratinjau

Pilih **Pilih sampul** di bawah judul untuk menampilkan gambar pada kartu artikel. Sampul bersifat opsional dan dapat diganti atau dihapus. Untuk ilustrasi di dalam tulisan, gunakan **Gambar** di bilah editor atau tempel gambar dari clipboard. Panel menerima JPG, PNG, dan WebP hingga 20 MiB, membatasi sisi terpanjang menjadi 1.600 piksel dan hasil hingga 2 MiB per gambar. Berkas kecil dipertahankan jika lebih hemat daripada WebP.

Pilih teks untuk menerapkan tebal atau miring. **Pratinjau** menampilkan isi yang akan dibaca. API tetap mengirim isi dalam `body_md`. Blok berpagar dengan bahasa `mermaid` dapat menampilkan `flowchart` atau `erDiagram` sederhana. Contoh:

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

Renderer Mermaid dimuat dari bundel lokal di frame terisolasi, lalu hasil ditampilkan sebagai gambar statis. Kode, HTML mentah, diagram yang gagal diproses, dan diagram dengan perintah interaktif tampil sebagai teks. Gambar yang disisipkan pemilik dapat ditampilkan dari data artikel. Sumber gambar eksternal dan tautan aktif diblokir.

## Pengujian

```sh
npm test
npx playwright install chromium
npm run test:e2e
```

Jika Microsoft Edge sudah terpasang, gunakan `$env:PLAYWRIGHT_CHANNEL = 'msedge'` di PowerShell sebelum menjalankan `npm run test:e2e` sebagai pengganti pemasangan Chromium. Uji peramban membangun aplikasi, membuka server preview di port 4179, dan menyimulasikan API pemilik terisolasi untuk setiap kasus. Tangkapan layar hasil uji ada di `frontend/test-results/`.

Tiga uji unit memeriksa batas judul Unicode, keutuhan masukan saat simpan gagal atau sesi berakhir, serta pemrosesan Markdown. Delapan uji peramban menjalankan empat skenario pada desktop 1280 × 840 dan ponsel emulasi 390 × 844. Cakupan meliputi kompresi sampul dan ilustrasi, kartu dengan dan tanpa sampul, format tebal dan miring, masuk ulang, daftar campuran dan kosong, validasi, penyimpanan dan penarikan, percobaan ulang, indentasi, dua jenis diagram lokal, serta fallback sumber tanpa permintaan HTTP eksternal.

Verifikasi 26 November 2026 menggunakan Node.js 24 dan Edge. Build berhasil, 3/3 uji unit dan 6/6 uji peramban lulus. Pada pemeriksaan terpisah melalui peramban Orca dan layanan Go dengan SQLite sementara, artikel #001 berhasil disimpan, diterbitkan, ditarik, dan dibuka kembali sebagai draf dengan indentasi utuh. Endpoint detail publik mengembalikan 404 setelah penarikan. Keluar mengembalikan pemilik ke formulir masuk.

## Perbandingan dengan FigCraft

Tampilan mengikuti [desain Lembar](../design/README.md) untuk warna, tipografi, logo, posisi kontrol, serta kedua ukuran acuan. Artikel dan nomor ID berasal dari backend. Ukuran simpul, panah, dan jarak antarsimpul mengikuti perhitungan Mermaid untuk teks pengguna. Desain FigCraft memakai diagram yang digambar manual. Kartu artikel diimplementasikan sebagai tombol berlabel yang dapat dibuka dengan papan ketik. Pesan validasi isi berada di dalam editor visual dan tetap dapat dibaca saat isi panjang.
