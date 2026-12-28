# PRD Personal CMS

## Ringkasan Produk

Personal CMS adalah panel pribadi untuk menulis dan mengelola artikel layaknya blog. Pemilik menyimpan satu artikel di CMS; semua aplikasi dapat membaca artikel yang sama melalui API saat statusnya `publish`. Artikel `draft` tetap dapat disunting di panel, tetapi tidak tersedia bagi aplikasi.

Ringkasan proyek telah dikonfirmasi sekali melalui aplikasi. Detail desain yang tersisa didelegasikan kepada AI dan disajikan sebagai rekomendasi, bukan sebagai kebutuhan tambahan yang telah disetujui.

## Masalah dan Tujuan

Menyalin artikel ke beberapa aplikasi membuat pemilik perlu memperbarui setiap salinan saat tulisan berubah. Tujuan versi pertama adalah menyediakan satu sumber artikel: pemilik cukup menyimpan perubahan di CMS, sementara aplikasi membaca konten dari sumber yang sama. Pemilik juga perlu bisa menyimpan tulisan yang belum siap ditampilkan tanpa menerbitkannya.

## Target Pengguna

- **Pemilik CMS** adalah satu-satunya pengguna panel. Ia menulis, menyimpan, membuka kembali, menyunting, dan menentukan status artikel.
- **Aplikasi konsumen** membaca artikel melalui API. Semua aplikasi memperoleh pilihan artikel terbit yang sama; tidak ada penentuan tujuan per artikel.

## Kebutuhan Terkonfirmasi

- Pemilik dapat membuat dan menyimpan artikel tentang suatu topik, lalu membukanya kembali untuk disunting.
- Artikel memiliki status `draft` atau `publish` dan dapat disunting dalam kedua status tersebut.
- Artikel `draft` tidak ditampilkan ke aplikasi. Artikel `publish` dapat diambil melalui API oleh semua aplikasi tanpa menyalin artikel per aplikasi.
- Editor mendukung penulisan kode dalam artikel. Dukungan untuk meletakkan diagram diinginkan jika memungkinkan.
- Backend menggunakan Go dan frontend panel CMS menggunakan Vue.

## Scope dan Non-Goals

Versi pertama mencakup panel pemilik, penyimpanan artikel, pengaturan status, editor konten, dan akses baca untuk aplikasi. Pengelolaan oleh banyak pengguna serta pemilihan aplikasi tujuan per artikel berada di luar cakupan.

Pemilik menulis di editor visual dengan format tebal, miring, daftar, kode, diagram, dan gambar sisipan. Sampul opsional tampil pada kartu di grid artikel. Panel mengompres gambar sebelum menyimpan. API mempertahankan format Markdown untuk aplikasi pembaca.

Aplikasi pembaca pertama adalah situs portofolio pemilik. Setiap artikel memiliki slug, ringkasan, tag, tanggal terbit, dan perkiraan waktu baca agar situs dapat membuat daftar dan halaman detail tanpa mengolah isi. Pemilik dapat mencari, menyaring, dan menghapus artikel.

## Alur Pengguna

**Delegated AI decision** — Gunakan alur berikut agar tindakan *menyimpan* tidak tanpa sengaja berarti *menerbitkan*. Batasnya satu pemilik dan satu versi tersimpan per artikel, tanpa alur persetujuan editorial.

1. Saat ingin menulis atau merevisi artikel, pemilik masuk ke panel. Jika autentikasi gagal, editor tidak dibuka dan pemilik dapat mencoba masuk kembali.
2. Pemilik membuat artikel baru dengan status awal `draft`, atau memilih artikel tersimpan. Untuk artikel lama, editor memuat isi dan status terakhir.
3. Pemilik menyunting tulisan, lalu mempertahankan atau mengganti status sebelum menyimpan. Untuk menarik artikel dari API, pemilik memilih `draft` dan menyimpan.
4. Jika judul atau isi kosong, panel menunjukkan bagian yang perlu diperbaiki. Jika penyimpanan gagal, editor mempertahankan masukan selama masih terbuka dan menawarkan percobaan ulang. Dalam kedua kasus, perubahan belum berlaku di API.
5. Setelah penyimpanan berhasil, artikel dapat dibuka kembali di panel. Saat aplikasi meminta artikel, API menyertakan artikel `publish` dan mengecualikan `draft`. Permintaan detail untuk artikel `draft` diperlakukan sama dengan permintaan untuk artikel yang tidak ada.

```mermaid
flowchart TD
    A[Pemilik masuk] --> B{Akses sah}
    B -->|Tidak| A
    B -->|Ya| C{Artikel baru}
    C -->|Ya| D[Mulai sebagai draft]
    C -->|Tidak| E[Muat isi dan status]
    D --> F[Sunting isi dan pilih status]
    E --> F
    F --> G{Judul dan isi valid}
    G -->|Tidak| F
    G -->|Ya| H[Simpan artikel]
    H --> I{Berhasil}
    I -->|Tidak| J[Pertahankan masukan]
    J --> H
    I -->|Ya| K[Artikel tersimpan di panel]
    K --> L[Aplikasi meminta artikel]
    L --> M{Status publish}
    M -->|Ya| N[Sertakan dalam daftar atau kirim detail]
    M -->|Tidak| O[Keluarkan dari daftar atau balas tidak ditemukan]
```

## Kebutuhan Fungsional

**Delegated AI decision** — Gunakan perilaku berikut sebagai kriteria penerimaan. Tujuannya agar panel dan API memiliki aturan visibilitas yang sama; jaminan ini berlaku pada permintaan API setelah penyimpanan berhasil, bukan pada salinan yang sudah diterima aplikasi.

| Operasi | Perilaku yang diuji |
|---|---|
| Simpan pertama kali | Jika pemilik tidak mengubah status awal, artikel tersimpan sebagai `draft`, muncul di panel, dan tidak tersedia melalui API baca. |
| Sunting artikel | Membuka artikel memuat judul, isi, dan status tersimpan. Menyimpan revisi tidak mengubah status kecuali pemilik memilih status lain. |
| Terbitkan | Setelah perubahan ke `publish` tersimpan, daftar API memuat artikel dan permintaan detail mengembalikan isi terbaru dengan ID yang sama. |
| Revisi saat terbit | Selama perubahan belum disimpan, API tetap menyajikan versi tersimpan. Setelah berhasil disimpan, API menyajikan revisi tanpa perlu menerbitkan ulang. |
| Tarik dari publikasi | Setelah perubahan ke `draft` tersimpan, artikel hilang dari daftar API dan pembacaan detail berdasarkan ID menghasilkan `404`. Artikel tetap dapat dibuka di panel. |
| Tulis kode dan diagram | Blok kode mempertahankan baris dan indentasi setelah dibuka kembali. Sumber diagram disimpan sebagai teks meskipun pratinjau diagram tidak dapat ditampilkan. |

## Kebutuhan Nonfungsional

**Delegated AI decision** — Prioritaskan pemisahan akses dan keutuhan data daripada menetapkan target kapasitas yang belum diketahui:

- Backend Go memeriksa autentikasi pemilik pada setiap operasi panel, termasuk membaca draf. Menyembunyikan tombol di Vue tidak dianggap sebagai kontrol akses. API aplikasi hanya menyediakan operasi baca.
- Judul, isi, dan status disimpan dalam satu transaksi. Kegagalan tidak boleh menghasilkan artikel terbit dengan isi yang baru tersimpan sebagian.
- Pratinjau memperlakukan kode sebagai teks dan menolak HTML aktif, tautan interaktif dalam diagram, serta sumber daya luar. Rendering diagram hanya dilakukan secara lokal; kegagalan pratinjau tidak menghalangi penyimpanan teks.
- Tidak ada layanan berbayar atau fallback eksternal yang diperlukan untuk menulis, menyimpan, atau menampilkan pratinjau artikel.

## Metrik Keberhasilan

**Delegated AI decision** — Nilai keberhasilan versi pertama dengan uji penerimaan, bukan target lalu lintas atau adopsi tanpa data dasar.

| Indikator | Kriteria lulus |
|---|---|
| Penggunaan ulang | Dua klien uji yang berbeda memperoleh ID dan isi yang sama dari satu artikel `publish` tanpa membuat salinan di CMS. |
| Pemisahan status | Tidak satu pun artikel `draft` pada data uji muncul di daftar atau dapat dibaca melalui detail API, termasuk artikel yang sebelumnya `publish`. |
| Keutuhan penyuntingan | Pada kedua status, artikel yang dibuka kembali memuat teks terakhir yang berhasil disimpan, termasuk indentasi kode dan sumber diagram. |
| Konsistensi revisi | Setelah satu revisi artikel `publish` tersimpan, permintaan detail berikutnya dari kedua klien menghasilkan revisi tersebut. |

## Asumsi

Belum ada estimasi terverifikasi mengenai jumlah artikel, ukuran tulisan, atau frekuensi permintaan dari aplikasi. PRD ini tidak mengasumsikan angka tersebut sebagai dasar untuk menjanjikan kapasitas atau waktu respons tertentu.

## Rekomendasi Teknis

**Delegated AI decision** — Gunakan satu layanan Go dengan penyimpanan SQLite pada volume persisten dan satu panel Vue. Pilihan ini membatasi komponen operasional untuk versi satu pemilik; rancangan awal tidak ditujukan untuk beberapa instans penulis yang berbagi berkas basis data.

**Delegated AI decision** — Pisahkan rute panel yang memerlukan sesi pemilik dari `GET /api/articles` dan `GET /api/articles/{id}`. Daftar mengembalikan ID, judul, dan detail portofolio; permintaan detail menambahkan isi Markdown dan menerima ID atau slug. Rute baca mengizinkan semua origin karena hanya memuat artikel terbit. Terapkan filter `status = 'publish'` pada kedua kueri agar ID yang diketahui tidak membuka akses ke draf. Kirim respons baca dengan `Cache-Control: no-store` agar cache HTTP tidak terus menyajikan artikel yang ditarik; ini tidak dapat menghapus konten yang telah disalin sendiri oleh klien.

**Delegated AI decision** — Untuk editor, simpan blok kode berpagar sebagai Markdown. Batasi pratinjau diagram pada blok Mermaid lokal berjenis `flowchart` dan `erDiagram` dengan sintaks sederhana. Jika blok tidak didukung, tampilkan sumbernya sebagai teks. API tetap mengirim Markdown, bukan gambar atau HTML siap eksekusi.

### Rancangan data dan entitas

**Delegated AI decision** — Gunakan entitas `owner` tunggal untuk identitas panel dan `article` untuk artikel. Relasi ini memperjelas kepemilikan tanpa menambahkan pendaftaran, peran, atau tabel aplikasi tujuan. Semua kolom wajib terisi.

| Entitas | Kolom | Tipe SQLite | Kunci / relasi | Nullability | Constraint |
|---|---|---|---|---|---|
| `owner` | `id` | `INTEGER` | PK | NOT NULL | `CHECK (id = 1)`; maksimal satu pemilik |
| `owner` | `password_hash` | `TEXT` | — | NOT NULL | Hash sandi adaptif, bukan sandi asli; tidak kosong |
| `article` | `id` | `INTEGER` | PK | NOT NULL | ID dibuat saat penyimpanan pertama dan dipertahankan saat disunting |
| `article` | `owner_id` | `INTEGER` | FK → `owner.id` | NOT NULL | Integritas FK aktif; `ON DELETE RESTRICT` |
| `article` | `title` | `TEXT` | — | NOT NULL | Panjang setelah trim 1–200 karakter |
| `article` | `body_md` | `TEXT` | — | NOT NULL | Tidak kosong setelah trim; indentasi teks asli dipertahankan |
| `article` | `status` | `TEXT` | — | NOT NULL | `DEFAULT 'draft'`; hanya `draft` atau `publish` |
| `article` | `slug` | `TEXT` | Unik | NULL hanya sebelum migrasi | Huruf kecil, angka, dan tanda hubung; minimal satu huruf |
| `article` | `summary` | `TEXT` | — | NOT NULL | Maksimal 300 karakter |
| `article` | `tags` | `TEXT` | — | NOT NULL | Array JSON, maksimal 10 tag |
| `article` | `published_at` | `TEXT` | — | NOT NULL | `YYYY-MM-DD`, atau kosong sebelum pertama terbit |
| `article` | `updated_at` | `TEXT` | — | NOT NULL | Waktu simpan terakhir dalam UTC |
| `article` | `reading_minutes` | `INTEGER` | — | NOT NULL | Dihitung saat menyimpan, 200 kata per menit |
| `article_cover` | `article_id` | `INTEGER` | PK, FK → `article.id` | NOT NULL | `ON DELETE CASCADE` |
| `article_cover` | `mime`, `image` | `TEXT`, `BLOB` | — | NOT NULL | JPG, PNG, atau WebP hingga 2 MiB |
| `deleted_article` | `id` | `INTEGER` | PK | NOT NULL | ID yang sudah dihapus dan tidak dipakai lagi |

```mermaid
erDiagram
    OWNER ||--o{ ARTICLE : memiliki
    OWNER {
        INTEGER id PK
        TEXT password_hash
    }
    ARTICLE {
        INTEGER id PK
        INTEGER owner_id FK
        TEXT title
        TEXT body_md
        TEXT status
    }
```

## Risiko

- **Draf bocor melalui detail.** Penyaringan hanya pada daftar tidak cukup. Uji permintaan berdasarkan ID sebelum terbit dan sesudah artikel ditarik kembali.
- **Revisi langsung terlihat.** Menyimpan perubahan pada artikel `publish` memperbarui konten yang dapat dibaca semua aplikasi. **Delegated AI decision** — Tampilkan status aktif di dekat tombol simpan agar konsekuensinya jelas tanpa menambah dialog persetujuan.
- **Tampilan berbeda antar-aplikasi.** Sumber Markdown yang sama belum tentu dirender identik oleh tiap klien. Kontrak versi pertama menjamin kesamaan isi yang dikirim, bukan kesamaan tampilan. Teks sumber tetap tersedia jika diagram tidak didukung.

## Pertanyaan Terbuka

Belum diketahui berapa volume artikel dan beban baca aktual dari aplikasi konsumen. Data tersebut diperlukan untuk menilai kapasitas penyimpanan dan kinerja setelah ada penggunaan nyata, tetapi tidak menghalangi implementasi alur versi pertama.