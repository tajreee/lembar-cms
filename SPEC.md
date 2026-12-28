# Spesifikasi Fitur

## F1 - Akses pribadi ke panel CMS

### User Story

- Sebagai pemilik CMS, saya ingin masuk ke panel pribadi agar hanya saya yang dapat membaca draf dan mengubah artikel\.

### Perilaku

- Panel Vue menyediakan akses pengelolaan artikel untuk satu pemilik\. Sesuai rancangan autentikasi PRD, backend Go memeriksa sesi pemilik pada setiap operasi panel\.
- Jika pemilik gagal masuk, editor tidak dibuka dan pemilik dapat mencoba kembali\.

### Edge Case

- Permintaan langsung ke rute pengelolaan tanpa sesi sah tetap ditolak meskipun pemanggil mengetahui ID artikel\.
- Hak membaca artikel terbit melalui API aplikasi tidak memberikan hak membuka panel atau menyunting artikel\.

### Acceptance Criteria

- Setelah pemilik berhasil masuk, daftar artikel di panel dapat dibuka, termasuk artikel berstatus \`draft\`\.
- Tanpa sesi sah, permintaan ke rute panel untuk membaca draf tidak mengembalikan isi artikel; percobaan menyimpan tidak mengubah data\.
- Setelah percobaan masuk gagal, pemilik tetap dapat mencoba masuk kembali tanpa memperoleh akses ke editor terlebih dahulu\.

## F2 - Membuat dan menyunting artikel

### User Story

- Sebagai pemilik CMS, saya ingin menyimpan tulisan dan membukanya kembali agar dapat melanjutkan draf atau memperbaiki artikel yang sudah terbit\.

### Perilaku

- Pemilik dapat membuat artikel, memilih artikel tersimpan dari panel, dan menyuntingnya dalam status \`draft\` maupun \`publish\`\.
- Sesuai rancangan penyimpanan PRD, editor visual memuat judul, isi, sampul opsional, dan status terakhir yang berhasil disimpan\. Revisi disimpan pada artikel yang sama\.
- Pemilik dapat mengisi ringkasan, tag, slug, dan tanggal terbit. Slug kosong dibuat dari judul. Tanggal terbit kosong diisi saat artikel pertama kali terbit.
- Pemilik dapat mencari artikel, menyaringnya menurut status, dan menghapusnya setelah konfirmasi.
- Panel menunjukkan kolom yang perlu diperbaiki jika judul atau isi tidak valid\. Jika penyimpanan gagal, masukan tetap tersedia selama editor masih terbuka dan pemilik dapat mencoba menyimpan kembali\.

### Edge Case

- Judul atau isi yang hanya berisi spasi tidak dianggap terisi\. Pemeriksaan ini tidak menghapus indentasi dari isi yang valid\.
- Kegagalan saat menyimpan perubahan isi dan status sekaligus tidak boleh menerapkan salah satu perubahan saja\.

### Acceptance Criteria

- Artikel baru dengan judul dan isi valid yang berhasil disimpan dapat dipilih dari panel dan dibuka kembali\.
- Untuk masing\-masing status, menyimpan revisi lalu membuka kembali artikel menghasilkan ID yang sama, judul dan isi hasil revisi, serta status yang tidak berubah jika pemilik tidak menggantinya\.
- Judul sepanjang 1–200 karakter setelah spasi tepi diabaikan diterima jika isi valid\. Judul kosong, judul lebih dari 200 karakter, atau isi kosong setelah pemeriksaan spasi ditolak tanpa mengubah artikel tersimpan\.
- Jika penyimpanan revisi gagal, data yang dapat dibaca tetap sama seperti sebelum percobaan, sedangkan masukan revisi masih tersedia di editor yang terbuka\.

### Subfitur

- SF1 - Membuat dan menyimpan artikel baru
- SF2 - Memilih dan membuka kembali artikel tersimpan
- SF3 - Merevisi artikel tanpa membuat salinan

## F3 - Menulis kode dan diagram dalam artikel

### User Story

- Sebagai pemilik CMS, saya ingin menyisipkan contoh kode dan, jika didukung, diagram agar penjelasan teknis dapat disunting bersama narasi artikel\.

### Perilaku

- Grid artikel menampilkan sampul atau ikon dokumen. Pemilik dapat memilih, mengganti, atau menghapus sampul di formulir artikel.
- Editor mendukung judul bagian, tebal, miring, tautan, daftar, kutipan, dan gambar sisipan. Gambar sampul dan isi dikompres di peramban.
- Editor mendukung penulisan kode\. Rancangan editor PRD menggunakan blok kode berpagar dalam Markdown agar baris dan indentasi tetap tersimpan\.
- Untuk memenuhi keinginan menempatkan diagram secara terbatas, editor menyimpan sumber Mermaid sebagai teks dan menyediakan pratinjau lokal untuk \`flowchart\` dan \`erDiagram\` bersintaks sederhana\.
- Jika pratinjau tidak tersedia untuk suatu blok, editor menampilkan sumber blok tersebut sebagai teks tanpa menghalangi penyimpanan\.

### Edge Case

- Diagram dengan sintaks salah atau jenis yang tidak didukung tetap dapat disimpan dan diperbaiki\.
- Pratinjau tidak menjalankan kode, mengaktifkan HTML atau tautan interaktif dalam diagram, maupun memuat sumber daya luar\.

### Acceptance Criteria

- Setelah artikel disimpan dan dibuka kembali, blok kode memiliki urutan baris dan indentasi yang sama dengan masukan pemilik\.
- Satu contoh \`flowchart\` sederhana dan satu contoh \`erDiagram\` sederhana yang valid masing\-masing dapat dipratinjau tanpa panggilan ke layanan eksternal\.
- Untuk diagram yang gagal dipratinjau, sumber tetap terlihat sebagai teks dan sama setelah disimpan lalu dibuka kembali\.

### Subfitur

- SF1 - Menyisipkan blok kode berindentasi
- SF2 - Menulis dan mempratinjau sumber diagram

## F4 - Mengatur publikasi artikel

### User Story

- Sebagai pemilik CMS, saya ingin menentukan kapan artikel tersedia di semua aplikasi agar saya dapat menyimpan tulisan pribadi, menerbitkannya, atau menariknya kembali\.

### Perilaku

- Pemilik dapat memilih \`draft\` atau \`publish\`\. Sesuai rancangan PRD, pilihan awal artikel baru adalah \`draft\`, dan status aktif terlihat di dekat tombol simpan\.
- Perubahan pilihan status berlaku setelah berhasil disimpan\. Menyunting isi saja tidak mengubah status\.
- Menyimpan revisi saat status tetap \`publish\` memperbarui isi yang dapat dibaca semua aplikasi tanpa langkah penerbitan ulang\.

### Edge Case

- Memilih \`draft\` pada artikel terbit tanpa berhasil menyimpan tidak menarik artikel dari API\.
- Penarikan berlaku untuk permintaan API berikutnya; CMS tidak dapat menarik kembali salinan yang sudah diterima klien\.

### Acceptance Criteria

- Menyimpan artikel baru tanpa mengganti status awal menghasilkan \`draft\` yang tersedia di panel tetapi tidak dapat dibaca melalui API aplikasi\.
- Setelah perubahan dari \`draft\` ke \`publish\` berhasil disimpan, artikel muncul dalam daftar API dan detailnya tersedia dengan ID semula\.
- Selama revisi artikel terbit belum disimpan, detail API tetap mengembalikan isi tersimpan sebelumnya\. Setelah penyimpanan berhasil, permintaan detail berikutnya mengembalikan revisi\.
- Setelah perubahan dari \`publish\` ke \`draft\` berhasil disimpan, artikel hilang dari daftar API, detailnya menghasilkan \`404\`, dan pemilik tetap dapat menyuntingnya di panel\.

### Subfitur

- SF1 - Menyimpan tulisan tanpa menerbitkannya
- SF2 - Menerbitkan artikel untuk semua aplikasi
- SF3 - Menarik artikel tanpa kehilangan tulisan

## F5 - Membaca artikel terbit melalui satu API

### User Story

- Sebagai aplikasi konsumen, saya ingin mengambil daftar dan isi artikel terbit dari CMS agar dapat menampilkan tulisan yang sama tanpa membuat salinan artikel per aplikasi\.

### Perilaku

- Semua aplikasi membaca kumpulan artikel \`publish\` yang sama, tanpa pemilihan aplikasi tujuan\.
- Menurut kontrak baca PRD, \`GET /api/articles\` mengembalikan daftar berisi ID, slug, judul, ringkasan, tag, sampul, tanggal terbit, dan waktu baca, dengan tanggal terbaru lebih dulu; \`GET /api/articles/\{id\}\` menerima ID atau slug dan menambahkan isi Markdown\. Situs dari origin lain dapat membaca kedua rute langsung dari peramban\.
- API memeriksa status terbit pada daftar maupun detail dan tidak menyediakan operasi tulis kepada aplikasi konsumen\.

### Edge Case

- Jika seluruh artikel masih berupa draf, daftar API kosong\.
- Mengetahui ID draf, termasuk ID artikel yang pernah terbit, tidak membuka akses ke isinya\.
- Kesamaan konten lintas aplikasi berarti sumber Markdown yang diterima sama, bukan jaminan hasil rendering identik\.

### Acceptance Criteria

- Pada data uji campuran \`draft\` dan \`publish\`, dua klien yang meminta daftar tanpa perubahan data di antaranya menerima kumpulan ID dan judul terbit yang sama, tanpa satu pun draf\.
- Saat kedua klien meminta detail artikel terbit yang sama, keduanya menerima ID dan isi Markdown yang sama, termasuk sumber blok kode atau diagram jika ada\.
- Permintaan detail untuk ID draf dan ID yang tidak ada sama\-sama menghasilkan \`404\` tanpa isi artikel\.
- Respons baca menyertakan \`Cache\-Control: no\-store\`; percobaan menulis melalui rute baca tidak mengubah artikel\.

### Subfitur

- SF1 - Mengambil daftar artikel terbit
- SF2 - Mengambil isi artikel terbit berdasarkan ID

## F6 - Menulis draf dengan bantuan AI

### User Story

- Sebagai pemilik, saya ingin AI menulis draf langsung ke CMS agar saya tinggal memeriksa, menyunting, dan menerbitkannya\.

### Perilaku

- Pemilik membuat token bernama di panel dan dapat mencabutnya kapan saja\. Token tampil sekali saat dibuat\.
- AI membaca semua artikel dan draf, membuat draf, dan mengubah draf yang dibuat dengan token yang sama\.
- Artikel dari AI bertanda di daftar dan editor pemilik\. API baca publik tidak menyebutkannya\.

### Edge Case

- Jika pemilik menyunting draf setelah AI membacanya, perubahan AI ditolak sampai AI membaca versi terbaru\.
- Gambar yang ditambahkan pemilik tetap utuh saat AI merevisi teks di sekitarnya\.
- Mencabut token tidak menghapus draf atau artikel yang pernah dibuat dengannya\.

### Acceptance Criteria

- AI tidak dapat menerbitkan, menarik, atau menghapus artikel, dan tidak dapat mengubah artikel terbit maupun tulisan pemilik\.
- Token yang salah atau sudah dicabut menghasilkan \`401\`\. Token tidak membuka rute pemilik, dan sesi pemilik tidak membuka rute AI\.
- Basis data tidak menyimpan token dalam bentuk asli\.

### Subfitur

- SF1 - Membuat dan mencabut token
- SF2 - Membaca artikel dan menulis draf melalui MCP

## Asumsi

- Belum ada asumsi yang dicatat.

## Rekomendasi

- Delegated AI decision — Peta fitur mengikuti alur dan kontrak PRD: akses panel, penyuntingan, konten teknis, publikasi, dan konsumsi API\. Subfitur memisahkan kemampuan yang hasilnya dapat diuji pemilik atau klien, bukan pekerjaan implementasi\. Detail ini tetap tercakup dalam satu konfirmasi ringkasan tingkat proyek di aplikasi, tanpa konfirmasi tambahan per pilihan desain\.
- Delegated AI decision — Untuk F1, ikuti pemisahan akses dalam PRD: gunakan sesi pemilik pada rute panel dan periksa sesi di backend Go, bukan hanya di Vue\. Simpan hash sandi adaptif, bukan sandi asli\. Batasnya satu identitas pemilik tanpa pendaftaran atau peran tambahan\.
- Delegated AI decision — Untuk F2, ikuti model data PRD: satu layanan Go menggunakan PostgreSQL pada volume persisten, satu entitas owner dan entitas article dengan ID stabil serta relasi pemilik wajib\. Simpan judul, isi, dan status secara atomik agar kegagalan tidak menerbitkan revisi parsial\. Rancangan ini untuk satu instans layanan\.
- Delegated AI decision — Untuk F2–F3, gunakan judul 1–200 karakter setelah trim dan isi Markdown yang tidak kosong setelah trim sesuai batas PRD\. Periksa kekosongan tanpa memangkas isi yang disimpan agar indentasi kode tidak rusak\. Batasi diagram pada pratinjau Mermaid lokal dengan sumber teks sebagai pengganti; tidak ada editor diagram visual, eksekusi kode, atau fallback ke layanan berbayar\.
- Delegated AI decision — Untuk F4, pertahankan default \`draft\`, tampilkan status di dekat tombol simpan, dan terapkan perubahan hanya saat penyimpanan berhasil sesuai alur PRD\. Ini membedakan menyimpan dari menerbitkan tanpa menambah dialog persetujuan, riwayat versi, atau alur editorial\.
- Delegated AI decision — Untuk F5, gunakan dua operasi GET dan filter \`status = 'publish'\` pada kedua kueri sesuai rekomendasi PRD\. Daftar cukup berisi ID dan judul; detail mengirim sumber Markdown, bukan HTML aktif\. Samakan hasil detail draf dengan ID yang tidak ada agar keberadaan draf tidak diungkap, dan gunakan \`no\-store\` untuk membatasi penyimpanan oleh cache HTTP, bukan untuk menjanjikan penghapusan salinan klien\.

## Pertanyaan Terbuka

- Berapa jumlah artikel, ukuran tulisan, dan beban baca aktual dari aplikasi konsumen setelah CMS digunakan? Data ini diperlukan untuk menilai kapasitas dan kinerja, tetapi tidak menghalangi spesifikasi versi pertama\.
