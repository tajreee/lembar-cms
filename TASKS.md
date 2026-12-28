# Task Implementasi

## Fase Implementasi

- PH1 - Penyimpanan dan batas akses
- PH2 - Operasi pengelolaan dan API baca
- PH3 - Alur pemilik dan editor Vue
- PH4 - Verifikasi lintas panel dan aplikasi

## T1 - Siapkan penyimpanan persisten untuk pemilik dan artikel

Prioritas: **P0**

Fase: PH1

Fitur SPEC: Tidak dipetakan.

Dependensi: Tidak ada dependensi yang dicatat.

### Langkah Implementasi

- [ ] Hubungkan layanan Go ke PostgreSQL pada volume persisten dan terapkan foreign key pada skema\.
- [ ] Buat skema owner dengan ID tunggal bernilai 1 dan password\_hash wajib terisi\. Buat skema article dengan ID stabil, owner\_id, title, body\_md, dan status; semua kolom wajib terisi\.
- [ ] Terapkan relasi ke owner dengan ON DELETE RESTRICT, batas judul 1–200 karakter setelah trim, isi tidak kosong setelah trim, dan status draft atau publish dengan default draft\. Pertahankan teks asli body\_md\.

### Acceptance Criteria

- Basis data menolak pemilik kedua, artikel tanpa pemilik yang valid, dan penghapusan pemilik yang masih memiliki artikel\.
- Artikel valid yang disimpan tanpa nilai status memperoleh status draft; nilai status di luar draft dan publish ditolak\.
- Setelah layanan dibuka kembali dengan volume yang sama, artikel uji dapat dibaca dengan ID, judul, isi, dan status yang sama\.

## T2 - Lindungi rute pengelolaan Go dengan sesi pemilik

Prioritas: **P0**

Fase: PH1

Fitur SPEC: F1

Dependensi: T1

### Langkah Implementasi

- [ ] Implementasikan proses masuk untuk satu pemilik menggunakan verifikasi hash sandi adaptif, tanpa pendaftaran atau peran tambahan\.
- [ ] Pisahkan rute pengelolaan dari rute baca aplikasi\. Periksa sesi di backend sebelum menjalankan setiap operasi pengelolaan, termasuk daftar dan detail\.
- [ ] Jangan berikan sesi sah jika verifikasi gagal; izinkan percobaan masuk berikutnya\.

### Acceptance Criteria

- Penyimpanan identitas hanya memuat hash sandi adaptif, bukan sandi asli\.
- Percobaan masuk yang gagal tidak memberikan akses ke operasi panel; percobaan berikutnya dengan autentikasi yang sah dapat membuka akses\.
- Permintaan pengelolaan tanpa sesi atau dengan sesi tidak sah ditolak sebelum data artikel dibaca atau diubah\.

## T3 - Sediakan operasi pengelolaan artikel yang menyimpan revisi secara atomik

Prioritas: **P0**

Fase: PH2

Fitur SPEC: F2, F4

Dependensi: T1, T2

### Langkah Implementasi

- [ ] Tambahkan operasi daftar, detail, pembuatan, dan penyuntingan artikel di rute pengelolaan\. Sertakan kedua status di daftar pemilik\.
- [ ] Validasi judul, isi, dan status di Go\. Periksa kekosongan isi tanpa memangkas teks Markdown yang disimpan\.
- [ ] Simpan judul, isi, dan status dalam satu transaksi\. Gunakan ID artikel semula saat merevisi, dan pertahankan status tersimpan jika pemilik tidak menggantinya\.

### Acceptance Criteria

- Dengan sesi sah, pemilik dapat membuat artikel, menemukannya di daftar, dan membuka detail terakhir yang tersimpan pada kedua status\.
- Judul sepanjang 1 dan 200 karakter setelah trim diterima jika isi valid\. Judul tanpa karakter selain spasi, judul 201 karakter setelah trim, isi kosong setelah trim, dan status tidak valid ditolak tanpa perubahan data\.
- Revisi pada masing\-masing status mempertahankan ID dan tidak menambah jumlah artikel\. Status tidak berubah jika tidak diganti\.
- Pada simulasi kegagalan transaksi yang mengubah judul, isi, dan status sekaligus, pembacaan berikutnya menghasilkan ketiga nilai lama\.
- Permintaan langsung ke detail draf atau operasi simpan tanpa sesi sah tidak mengembalikan isi draf dan tidak mengubah data\.

## T4 - Sediakan API baca yang hanya mengembalikan artikel terbit

Prioritas: **P0**

Fase: PH2

Fitur SPEC: F5

Dependensi: T1

### Langkah Implementasi

- [ ] Implementasikan GET /api/articles untuk daftar ID dan judul, serta GET /api/articles/\{id\} untuk ID, judul, dan isi Markdown\.
- [ ] Terapkan filter status = 'publish' di kedua kueri\. Untuk detail yang tidak cocok, gunakan respons 404 yang sama, baik ID tersebut milik draf maupun tidak ada\.
- [ ] Kirim Cache\-Control: no\-store pada respons baca, termasuk respons daftar kosong dan detail tidak ditemukan\. Jangan sediakan operasi tulis di rute ini\.

### Acceptance Criteria

- Pada data campuran, daftar hanya memuat ID dan judul artikel publish; jika semua artikel berupa draft, daftar kosong\.
- Detail artikel publish mengembalikan sumber Markdown tersimpan, bukan HTML hasil rendering\. Detail draf dan ID yang tidak ada menghasilkan respons 404 yang sama tanpa isi artikel\.
- Respons daftar dan detail menyertakan Cache\-Control: no\-store\. Percobaan menulis melalui rute baca ditolak dan tidak mengubah artikel\.

## T5 - Bangun alur masuk, penyuntingan, dan publikasi di panel Vue

Prioritas: **P0**

Fase: PH3

Fitur SPEC: F1, F2, F4

Dependensi: T2, T3

### Langkah Implementasi

- [ ] Bangun halaman masuk dan daftar artikel pemilik\. Buka editor baru dengan status draft atau muat judul, isi Markdown, dan status tersimpan saat artikel dipilih\.
- [ ] Tempatkan pilihan draft atau publish di dekat tombol simpan\. Kirim isi dan status bersama hanya saat pemilik menyimpan\.
- [ ] Tandai kolom yang tidak valid\. Jika permintaan simpan gagal, pertahankan masukan dan pilihan status selama editor terbuka agar pemilik dapat mencoba kembali\.

### Acceptance Criteria

- Jika proses masuk gagal, editor tidak terbuka dan pemilik dapat mencoba lagi\. Setelah masuk berhasil, daftar menampilkan artikel draft maupun publish\.
- Artikel baru yang disimpan tanpa mengganti pilihan awal dapat dibuka kembali sebagai draft\. Revisi pada artikel publish dapat dibuka kembali pada ID yang sama tanpa perubahan status otomatis\.
- Mengganti pilihan status tanpa menyimpan tidak mengubah status di backend\. Status yang akan disimpan terlihat di dekat tombol simpan\.
- Untuk judul atau isi yang tidak valid, panel menunjukkan kolom yang perlu diperbaiki\. Setelah simulasi kegagalan simpan, judul, isi, dan pilihan status tidak hilang dan dapat dikirim ulang tanpa diketik kembali\.

## T6 - Dukung blok kode dan pratinjau diagram lokal di editor

Prioritas: **P1**

Fase: PH3

Fitur SPEC: F3

Dependensi: T5

### Langkah Implementasi

- [ ] Gunakan blok kode berpagar dalam Markdown; pisahkan sumber yang disimpan dari hasil pratinjau agar baris dan indentasi tidak berubah\.
- [ ] Sediakan pratinjau Mermaid lokal terbatas pada flowchart dan erDiagram sederhana\. Jika blok salah, tidak didukung, atau tidak aman untuk dipratinjau, tampilkan sumber sebagai teks\.
- [ ] Perlakukan kode sebagai teks, nonaktifkan HTML aktif dan tautan interaktif pada diagram, serta cegah pemuatan sumber daya luar\.

### Acceptance Criteria

- Setelah disimpan dan dibuka kembali, contoh kode multibaris memiliki urutan baris dan indentasi yang sama dengan masukan\.
- Satu flowchart dan satu erDiagram sederhana yang valid masing\-masing tampil dalam pratinjau tanpa permintaan jaringan ke layanan eksternal\.
- Diagram bersintaks salah dan diagram berjenis tidak didukung tetap terlihat sebagai sumber teks, dapat disimpan, dan dapat dibuka kembali tanpa perubahan sumber\.
- Pratinjau tidak mengeksekusi contoh kode atau HTML aktif, tidak mengaktifkan tautan interaktif diagram, dan tidak mengambil sumber daya luar\.

## T7 - Uji siklus publikasi dari panel hingga dua klien API

Prioritas: **P0**

Fase: PH4

Fitur SPEC: Tidak dipetakan.

Dependensi: T4, T5, T6

### Langkah Implementasi

- [ ] Gunakan satu artikel uji berisi kode dan sumber diagram\. Melalui panel, simpan sebagai draft, terbitkan, revisi saat terbit, lalu tarik kembali ke draft\.
- [ ] Pada setiap perubahan, periksa daftar dan detail melalui dua klien baca yang berbeda tanpa membuat salinan artikel di CMS\.
- [ ] Bedakan pemeriksaan sebelum simpan, setelah simpan gagal, dan setelah simpan berhasil untuk memverifikasi kapan perubahan terlihat\.

### Acceptance Criteria

- Saat masih draft, kedua klien tidak menemukan artikel di daftar dan menerima 404 untuk detail\. Setelah terbit, keduanya memperoleh ID dan judul yang sama di daftar serta isi Markdown yang sama di detail, termasuk kode dan sumber diagram\.
- Revisi yang belum disimpan tidak terlihat oleh kedua klien\. Setelah revisi berhasil disimpan dalam status publish, permintaan detail berikutnya dari keduanya menghasilkan isi baru pada ID semula tanpa penerbitan ulang\.
- Jika penyimpanan perubahan dari publish ke draft gagal, kedua klien masih dapat membaca isi terbit sebelumnya\. Setelah percobaan ulang berhasil, artikel hilang dari kedua daftar dan kedua permintaan detail menghasilkan 404\.
- Setelah ditarik, artikel yang sama tetap dapat dibuka dan disunting pemilik\. Sepanjang siklus uji hanya ada satu artikel dengan ID tersebut di CMS\.

## T8 - Sediakan akses AI yang hanya dapat menulis draf

Prioritas: **P1**

Fase: PH4

Fitur SPEC: F6

Dependensi: T2, T3, T5

### Langkah Implementasi

- [x] Simpan hash token beserta nama, waktu terakhir dipakai, dan waktu pencabutan\. Catat token pembuat pada artikel\.
- [x] Sediakan server MCP di /mcp dengan alat membaca artikel, membuat draf, dan mengubah draf sendiri\.
- [x] Tambahkan halaman Akses AI dan tanda artikel buatan AI di panel\.
- [x] Batasi kegagalan masuk pemilik per alamat klien\.

### Acceptance Criteria

- Uji backend memeriksa seluruh kriteria F6 melalui klien MCP sungguhan\.
- Lima kegagalan masuk dari satu alamat dalam 15 menit menghasilkan 429 tanpa mengunci alamat lain\.

## Asumsi

- Belum ada asumsi yang dicatat.

## Rekomendasi

- Delegated AI decision — Bagi pekerjaan menjadi empat fase agar batas akses dan integritas penyimpanan dapat diuji sebelum panel bergantung padanya\. Operasi pengelolaan dan API baca dapat dikerjakan terpisah setelah skema tersedia; uji dua klien kemudian memeriksa perilaku gabungannya\. Fase ini adalah urutan implementasi, bukan tahap persetujuan\. Konfirmasi tetap sekali pada ringkasan proyek di aplikasi; detail desain yang tersisa didelegasikan\.
- Delegated AI decision — Mengikuti PRD/SPEC, gunakan satu layanan Go dan PostgreSQL pada volume persisten dengan satu identitas pemilik\. Ini menjaga operasi versi pribadi tetap sederhana; rancangan tidak mencakup pendaftaran, banyak pemilik, atau beberapa instans layanan\.
- Delegated AI decision — Mengikuti PRD/SPEC, gunakan sesi pemilik dan hash sandi adaptif untuk memisahkan hak kelola dari akses baca\. Pemeriksaan sesi berlaku di backend pada seluruh operasi pengelolaan, bukan hanya pada navigasi Vue\.
- Delegated AI decision — Mengikuti PRD/SPEC, gunakan default draft, ID stabil, dan satu transaksi untuk judul, isi, serta status agar simpan gagal tidak mengubah publikasi sebagian\. Hanya ada satu versi tersimpan per artikel; menyimpan revisi pada status publish langsung memperbarui isi untuk permintaan berikutnya\.
- Delegated AI decision — Mengikuti PRD/SPEC, simpan Markdown sebagai sumber, termasuk blok kode dan diagram\. Batasi rendering diagram pada pratinjau lokal flowchart dan erDiagram sederhana agar kegagalan rendering tidak menghambat penulisan; tidak ada eksekusi kode, editor diagram visual, atau fallback eksternal maupun berbayar\.
- Delegated AI decision — Mengikuti PRD/SPEC, gunakan filter publish pada kedua operasi GET dan no\-store pada respons baca agar mengetahui ID tidak membuka draf dan cache HTTP tidak terus menyajikan artikel yang ditarik\. Batas jaminannya adalah respons CMS pada permintaan berikutnya, bukan penghapusan salinan yang sudah diterima klien\.

## Pertanyaan Terbuka

- Berapa jumlah artikel, ukuran tulisan, dan beban baca aktual setelah CMS digunakan? Data ini diperlukan untuk penilaian kapasitas berikutnya, bukan sebagai prasyarat implementasi versi pertama\.
