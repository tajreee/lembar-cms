# Panel CMS pribadi

<!-- impeccable:product-schema 1 -->

## Platform

web

## Pengguna dan tujuan

Satu pemilik menulis dan menyunting artikel menggunakan editor visual melalui panel Vue dengan backend Go. Aplikasi konsumen memperoleh artikel terbit dari satu API. Setiap revisi mempertahankan ID artikel.

## Perilaku yang menentukan desain

Pemilik masuk dengan sandi, memilih artikel atau membuat draf, menyunting isinya, memilih status, lalu menyimpan. Sampul opsional muncul di grid artikel. Gambar sampul dan isi dikompres di peramban. Ringkasan, tag, slug, dan tanggal terbit melengkapi artikel untuk situs portofolio. Judul, isi, sampul, dan status berlaku bersama setelah simpan berhasil. Masukan yang gagal disimpan tetap bisa diperbaiki selama editor terbuka. Kode dan sumber diagram mempertahankan indentasi. Pratinjau diagram dirender lokal.

Keputusan produk mengikuti [PRD](../PRD.md) dan [spesifikasi F1–F5](../SPEC.md). Nama tampilan, artikel contoh, tata letak, warna, dan tipografi merupakan pilihan desain yang didelegasikan.
