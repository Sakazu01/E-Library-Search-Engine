# Questioning Reality – E-Library  Web App

Aplikasi ini menggabungkan pencarian buku berbasis teks, dokumen, dan citra sampul. Backend ditulis dengan Go dan melayani halaman HTML statis yang berada di `src/frontend`. Model LSA dan PCA dilatih dari dataset internal sehingga pengguna bisa menemukan buku yang relevan baik melalui kata kunci maupun kemiripan visual.

## Ringkasan Alur Program
1. Saat server dijalankan (`go run ./src/backend/app`), fungsi `model.LoadBooks()` memuat `mapper.json`, teks, dan gambar ke memori serta melatih model LSA (teks) dan PCA (gambar).
2. Router (`routes.InitializeRoutes`) menyiapkan endpoint:
	- `/` menampilkan halaman beranda dengan daftar buku paginasi.
	- `/search` melayani pencarian judul (GET) serta unggah dokumen/gambar (POST).
	- `/book/{id}/{title}` menampilkan detail buku dan rekomendasi serupa.
3. View (`src/backend/app/views`) merender template HTML dengan data dari model. Untuk pencarian dokumen/gambar, data dikirim balik ke template sehingga hasil rekomendasi langsung terlihat.

## Menjalankan Program
1. Pastikan dependency Go sudah siap dan dataset berada di direktori `data/` (berisi `mapper.json`, folder `covers/`, dan `txt/`).
2. Dari root repo jalankan:
	```bash
	make run
	```
	atau langsung:
	```bash
	go run ./src/backend/app
	```
3. Buka `http://localhost:8080` di browser untuk beranda. Akses `http://localhost:8080/search` untuk mencoba pencarian teks, unggah dokumen (field `text-upload`), atau unggah gambar sampul (field `image-upload`).
4. Tekan `Ctrl+C` di terminal untuk menghentikan server.

## Struktur Direktori
```
.
├── data/               # mapper, sampul, dan teks buku
├── docs/               # laporan dan dokumentasi tambahan
├── src/
│   ├── backend/
│   │   ├── app/        # routes, views, models
│   │   └── core/       # implementasi LSA, PCA, utilitas vektor
│   └── frontend/       # HTML, CSS, JS, dan komponen UI
├── test/               # skenario uji manual/otomatis
├── Makefile            # target run utama
└── README.md
```

## Catatan Tambahan
- Jika port 8080 sudah terpakai, hentikan proses lain terlebih dahulu (contoh: `lsof -i :8080`).
- Setiap kali dataset diperbarui, jalankan ulang server agar model dilatih ulang.
- Untuk health check cepat gunakan `curl -I http://localhost:8080/`.

### Kontributor
- Wafiq Hibban Robbany - 13524016 @wafhr
- Muhammad Nafis Habibi - 13524018 @NafisKreatif
- Ariel Cornelius Sitorus - 13524085 @Sakazu01