# Panel Vue

Gunakan Orca dengan model `gpt-6.2-astra` dan effort `high`. Kerjakan T5–T6 di frontend/ berdasarkan SPEC.md dan TASKS.md. Gunakan artefak FigCraft dari koordinator untuk tampilan akhir. Sambil menunggu desain, siapkan klien API, state editor, dan pengujian.

Panel menggunakan cookie sesi same-origin. Kirim JSON password ke POST /api/owner/session dan gunakan DELETE untuk keluar. Daftar dan buat artikel melalui GET dan POST /api/owner/articles. Buka dan simpan revisi melalui GET dan PUT /api/owner/articles/{id}. Gunakan id numerik, title, body_md, dan status draft atau publish. Daftar berupa array. Hubungkan server pengembangan ke backend dengan proxy /api.

Sediakan alur masuk, daftar, editor, validasi, percobaan ulang setelah simpan gagal, dan pratinjau lokal sesuai T6. Pertahankan Markdown beserta indentasinya. Uji desktop dan ponsel. Dokumentasikan perintah pengembangan, build, dan uji di frontend/. Laporkan hasil aktual dan perbedaan yang masih ada terhadap FigCraft. Batasi perubahan repositori pada frontend/.
