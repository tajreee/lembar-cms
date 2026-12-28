# Lembar — desain panel CMS pribadi

## Versi 2

Panel saat ini mengikuti halaman **v2 Desktop 1280**, **v2 Ponsel 390**, dan **v2 Komponen** dalam [Lembar.figcraft](Lembar.figcraft). Bagian setelah ini menjelaskan versi pertama, yang tetap tersimpan sebagai arsip pada halaman **Desktop · 1280** dan **Ponsel · 390**.

| Layar | Ekspor |
| --- | --- |
| Artikel | [Desktop](bukti/v2-desktop-artikel.png) |
| Sunting artikel | [Terang](bukti/v2-desktop-editor.png) · [Gelap](bukti/v2-desktop-editor-gelap.png) · [Ponsel](bukti/v2-ponsel-editor.png) |
| Dashboard | [Desktop](bukti/v2-desktop-dashboard.png) |

Gaya visual mengambil identitas situs portofolio: kertas `#F4EDDD`, tinta `#253B30`, aksen karat `#8A4630`, serta pola raster. Space Grotesk dipakai untuk teks dan DM Mono untuk kode, slug, dan tanggal. Variabel warna **Lembar** memiliki mode **Terang** dan **Gelap**. Sudut memakai 12 px untuk kontrol, 18 px untuk permukaan, dan bentuk pil untuk label status.

FigCraft membutuhkan kedua keluarga font tersebut. Jika belum terpasang, aktifkan pengunduhan melalui **Text → Missing fonts**.

## Versi 1

Buka [Lembar.figcraft](Lembar.figcraft) melalui **File → Open** di FigCraft. Pilih halaman **Desktop · 1280** atau **Ponsel · 390**. Teks, kontrol, dan simpul diagram dapat dipilih dan disunting langsung pada panel layer. Nama Lembar, artikel, nomor ID, dan warna adalah contoh desain.

## Menelusuri prototipe

Pilih frame awal lalu tekan **Shift+Space** untuk membuka pratinjau. Kedua halaman menyediakan lima titik mulai.

| Titik mulai | Tindakan yang dapat dicoba |
| --- | --- |
| Masuk dan revisi | Klik **Masuk** untuk membuka dashboard. Pilih **Jalur baca artikel** pada daftar terbaru, lalu **Simpan** untuk melihat konfirmasi revisi artikel #024. |
| Ringkasan koleksi | Dari dashboard, pilih **Menyusun indeks SQLite** di antrean draf untuk membuka artikel #023 atau **Lihat semua** untuk mengakses seluruh daftar. Sidebar desktop dan bilah atas ponsel menyediakan navigasi **Dashboard**, **Artikel**, dan **Keluar**. |
| Tulis artikel pertama | Dari dashboard kosong, pilih **Tulis artikel**. Artikel baru dimulai sebagai **Draf**. Klik **Simpan** saat kosong untuk menampilkan pesan pada judul dan isi. |
| Pulihkan simpan gagal | Perhatikan bahwa judul, sumber, dan pilihan **Draf** masih terlihat. Pilih **Coba simpan lagi**, lalu kembali ke daftar untuk melihat status artikel #024 setelah penarikan berhasil. |
| Coba masuk kembali | Mulai di frame **Sandi salah**. Pesan berada di bawah kolom sandi. **Masuk** membawa pemilik ke dashboard pada skenario percobaan ulang berhasil. |

Navigasi prototipe memakai data contoh tetap. Entri teks interaktif, autentikasi, transaksi penyimpanan, dan pembacaan API merupakan bagian implementasi aplikasi.

## Bukti tampilan

Ekspor PNG dari frame asli berukuran 1280 × 840 px dan 390 × 844 px.

| Alur | Desktop | Ponsel |
| --- | --- | --- |
| Masuk | [Formulir](bukti/desktop-masuk.png) | [Formulir](bukti/ponsel-masuk.png) |
| Dashboard | [Ringkasan dan sidebar](bukti/desktop-dashboard.png) | [Ringkasan dan navigasi atas](bukti/ponsel-dashboard.png) |
| Daftar artikel | [Daftar](bukti/desktop-daftar.png) | [Daftar](bukti/ponsel-daftar.png) |
| Daftar kosong | [Artikel pertama](bukti/desktop-kosong.png) | [Artikel pertama](bukti/ponsel-kosong.png) |
| Revisi artikel terbit | [Editor visual dan sampul](bukti/desktop-editor.png) | [Editor visual dan sampul](bukti/ponsel-editor.png) · [Pratinjau artikel](bukti/ponsel-pratinjau.png) |
| Kesalahan kolom | [Judul dan isi](bukti/desktop-validasi.png) | [Judul dan isi](bukti/ponsel-validasi.png) |
| Simpan gagal | [Revisi tetap terlihat](bukti/desktop-simpan-gagal.png) | [Revisi dan tindakan ulang](bukti/ponsel-simpan-gagal.png) |

## Catatan implementasi Vue

- **Masuk.** Sediakan satu kolom kata sandi dengan label dan `autocomplete="current-password"`. Fokuskan kembali kolom saat sandi salah. Setelah masuk berhasil, muat daftar menggunakan sesi pemilik.
- **Daftar.** Gunakan ID artikel sebagai kunci. Tampilkan sampul di atas setiap kartu. Artikel tanpa sampul memakai ikon dokumen. Gunakan dua kolom pada ponsel dan tombol kartu berlabel judul serta status. Dalam keadaan kosong, tampilkan satu tindakan untuk menulis artikel pertama.
- **Editor.** Letakkan sampul opsional di antara judul dan isi. Sertakan pratinjau kecil, pemilih berkas, dan tindakan ganti atau hapus. Editor visual menyediakan tebal, miring, daftar, kode, diagram, gambar, dan pratinjau. Beri area kerja ruang gulir hingga baris terakhir di atas bilah simpan, termasuk saat papan ketik ponsel terbuka.
- **Status dan simpan.** Kelompokkan radio **Draf** (`draft`) dan **Terbit** (`publish`) di dekat tombol **Simpan**. Isi awal mengikuti status terakhir yang tersimpan, atau `draft` untuk artikel baru. Pertahankan fokus yang terlihat dan sampaikan status terpilih kepada pembaca layar.
- **Validasi.** Judul harus berisi 1–200 karakter sesudah spasi tepi diabaikan. Periksa juga isi yang hanya terdiri dari spasi. Tautkan pesan kolom dengan `aria-describedby`, tandai `aria-invalid`, dan fokuskan kolom pertama yang salah. Validasi mempertahankan spasi dan baris isi yang sah.
- **Penyimpanan.** Pisahkan masukan editor dari data tersimpan. Selama permintaan berlangsung, tampilkan “Menyimpan…” dan cegah permintaan ganda. Jika gagal, umumkan pesan dan pertahankan judul, isi, serta status pilihan. Saat penarikan gagal, versi terbit sebelumnya masih dapat dibaca. Setelah berhasil, pembacaan detail atas ID yang sama menghasilkan 404 dan pemilik tetap dapat membuka draf di panel.
- **Pratinjau.** Artikel contoh menampilkan teks berformat dan gambar terkompresi. Render kode sebagai teks dan Mermaid secara lokal. Implementasi juga mendukung `erDiagram` sederhana sesuai SPEC. Saat rendering gagal, tampilkan sumber asli blok dan izinkan simpan. Pertahankan indentasi saat membaca dan menulis `body_md`.

## Acuan visual

Versi 1 mengikuti gaya **Obsidian Forge**. Kanvas memakai `#090A0F`, panel `#12151E`, dan tombol utama indigo `#4F46E5`. Label **Draf** memakai amber, **Terbit** memakai hijau, dan pratinjau respons API memakai sian. Geist digunakan untuk antarmuka dan JetBrains Mono untuk angka, ID, serta kode. FigCraft memakai font pengganti untuk ekspor pada mesin yang belum memiliki kedua keluarga font tersebut.

Pada desktop, ringkasan mendahului tabel artikel terbaru dan antrean draf yang berdampingan. Panel di bawahnya memperlihatkan contoh data yang tersedia melalui API publik. Pada ponsel, antrean berada di bawah daftar dan panel API diringkas menjadi endpoint serta jumlah artikel terbit.
