# Uji siklus publikasi T7

Jalankan panel dan backend dengan basis data uji. Siapkan dua berkas UTF-8 yang berisi versi awal dan revisi dari artikel Markdown yang sama, termasuk satu blok kode berindentasi dan satu diagram Mermaid. Gunakan teks berkas persis sebagaimana dimasukkan ke editor, termasuk akhir baris. Jalankan pemeriksaan berikut dari akar proyek dengan Node.js 22 atau lebih baru. Ganti URL, ID, judul, dan nama berkas sesuai data uji.

1. Buat artikel melalui panel, simpan dengan status awal Draf, lalu catat ID dari respons simpan. Periksa kondisi draf.
2. Pilih Terbit. Periksa kondisi draf sekali lagi sebelum menyimpan. Setelah simpan berhasil, periksa kondisi terbit dengan berkas versi awal.
3. Sunting isi. Periksa versi awal sebelum menyimpan, lalu simpan dan periksa versi revisi dengan ID semula.
4. Pilih Draf. Gunakan mode offline pada browser panel untuk satu percobaan simpan. Periksa dari terminal bahwa versi revisi masih terbit. Kembalikan browser ke mode online dan pastikan isi editor serta pilihan Draf masih tersedia. Simpan ulang, lalu periksa kondisi draf.
5. Buka kembali artikel melalui daftar pemilik. Pastikan hanya ada satu artikel uji, ID tetap, status Draf, dan teks revisi beserta indentasinya utuh.

```powershell
node tests/publication.mjs --base http://localhost:8080 --id 1 --status draft
node tests/publication.mjs --base http://localhost:8080 --id 1 --status publish --title "Artikel uji" --markdown awal.md
node tests/publication.mjs --base http://localhost:8080 --id 1 --status publish --title "Artikel uji" --markdown revisi.md
```

Setiap perintah memeriksa daftar serta detail menurut ID dan slug melalui dua klien publik tanpa cookie pemilik, menggunakan Fetch dan modul HTTP Node.js. Kegagalan pemeriksaan menghasilkan kode keluar selain nol. Uji kegagalan transaksi penyimpanan di backend secara terpisah sesuai T3.
