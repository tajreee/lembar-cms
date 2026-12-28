# Layanan Go dan SQLite

Gunakan Orca dengan model `gpt-6.2-astra` dan effort `high`. Kerjakan T1–T4 di backend/ berdasarkan PRD.md, SPEC.md, dan TASKS.md. Dokumentasikan cara menyiapkan pemilik pertama, menjalankan layanan, mengatur lokasi berkas SQLite, dan menjalankan pengujian.

Gunakan JSON dengan ID numerik. Daftar publik GET /api/articles mengembalikan array objek dengan id dan title. Detail GET /api/articles/{id} menambahkan body_md. Untuk panel gunakan POST /api/owner/session dengan password, DELETE pada rute yang sama untuk keluar, GET dan POST /api/owner/articles, serta GET dan PUT /api/owner/articles/{id}. Pada panel gunakan id, title, body_md, dan status untuk detail. Gunakan cookie sesi same-origin. Komunikasikan perubahan kontrak melalui koordinator.

Jalankan uji persistensi, constraint, kontrol sesi, validasi, kegagalan transaksi, dan visibilitas API. Laporkan perintah dan hasil aktual. Pastikan database uji terisolasi. Batasi perubahan repositori pada backend/.
