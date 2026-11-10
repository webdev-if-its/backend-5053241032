# backend-5053241032

Repo tugas mata kuliah **Pengembangan Backend Dasar**, dibuat dari template [`webdev-if-its/backend-template`](https://github.com/webdev-if-its/backend-template). Ganti judul di atas jadi nama repo kalian sendiri (`backend-nrp`, contoh: `backend-5025201012`).

## Aturan Umum

- Tugas tiap pertemuan disimpan di folder `pertemuan-XX/` pada repo ini.
- Commit message wajib menyebut level yang dicapai: `pertemuan-XX: level N selesai`.
- Deadline push: sebelum pertemuan berikutnya dimulai.
- Semua level dicek otomatis lewat `go test` — baca `pertemuan-XX/SOAL.md` tiap minggu untuk detail levelnya.

## Mengambil Pertemuan Baru Tiap Minggu

Repo ini **tidak otomatis sinkron** dengan template dosen. Begitu ada pertemuan baru, jalankan (ganti `pertemuan-02` sesuai minggu berjalan):

```bash
git fetch https://github.com/webdev-if-its/backend-template.git main
git checkout FETCH_HEAD -- pertemuan-02
```

Perintah ini **aman dijalankan kapan pun** — tidak akan menimpa folder pertemuan lain yang sudah kalian kerjakan, karena hanya mengambil folder yang disebutkan. Setelah itu, commit folder barunya seperti biasa.

Kalau dosen memperbaiki sesuatu di pertemuan yang sudah dirilis (mis. ada bug di test), biasanya cukup ambil ulang file yang diperbaiki saja, bukan seluruh folder — akan diumumkan file mana yang berubah.

---

Bagian di bawah ini **isi bertahap** sesuai level yang sedang kalian kerjakan (lihat `pertemuan-01/SOAL.md`) — heading-nya dicek otomatis, jangan diganti namanya.

## Identitas
- Nama: Danendra Nayottama Hadi
- NRP: 5053241032
- Kelas: M

## Commit vs Push
Perbedaan commit dan push adalah, commit adalah fase atau tahapan dimana kode" yang telah di tulis sudah tersimpan dan siap di publish, namun push adalah proses mempublikasi update dan perubahan yang telah dilakukan

## Reproducibility
Go lang memang bisa di run dari beberapa versi, namun dalam kasus tertentu tetap bisa menghasilkan error, seperti saat mengganti standard library. Kadang Standard Library yang digunakan tidak kompatibel dengan versi Go yang digunakan atau tidak ada di versi Go yang digunakan.

## Catatan Merge Conflict
Terjadinya Merge Conflict pada fungsi Sapa(). Pada baris 24 di fungsi Sapa(), ada dua commit yang beda di dua branch yang berbeda, saat di merge ke main, terjadi merge conflict. Saya memutuskan untuk menyimpan hasil yang sudah ada di main.

## Kenapa .gitignore Penting
Karena ada beberapa hal yang tidak boleh di share ke publik, seperti API keys dan  keperluan database.

## Refleksi
saya harusnya mengcommit setiap level yang saya telah kerjakan satu-satu, namun saya lupa dan akhirnya hanya mempunyai satu commit.

## Analisis Pertemuan 4

**Kenapa `var s TaskStore = MemoryStore{}` gagal dikompilasi sementara `var s TaskStore = NewMemoryStore()` berhasil?**

Karena adanya method set, di Go method"nya harus sesuai dengan tipenya. `MemoryStore` adalah pointer receiver (menunjuk ke alamat) yang dimana dia menjadi sebuah interface. TaskStore tidak bisa memakai `MemoryStore{}` secara langsung, karena `MemoryStore{}` bertipe pointer. `NewMemoryStore()` adalah method yang mengembalikan pointer `*MemoryStore`, sehingga bisa digunakan sebagai value untuk `TaskStore`.

**`Get` mengembalikan `Task` (salinan), bukan `*Task`. Apa akibatnya?**

Karena `Get` mengembalikan **salinan** nilai `Task`, kode pemanggil yang mengubah hasilnya tidak mengubah data yang tersimpan di dalam store. Tapi, efeknya harus menyalin struct setiap kali `Get` dipanggil, karena `Task` yang dikembalikan adalah salinan, bukan pointer ke data asli.

## Analisis Pertemuan 5
*Kenapa hasil[i] = ... aman tanpa Mutex, sedangkan selesai++ tidak?*

hasil[i] = ... aman karena setiap goroutine menulis ke indeks yang berbeda dalam slice hasil. Sedangkan selesai++ tidak aman karena banyak goroutine bisa mengakses dan memodifikasi variabel yang sama secara bersamaan tanpa sinkronisasi, yang dapat menyebabkan race condition.

*Apa yang salah kalau wg.Add(1) ditulis di dalam goroutine?*
Jika wg.Add(1) ditulis di dalam goroutine, maka WaitGroup mungkin tidak akan menunggu goroutine tersebut selesai, karena Add dan Done harus dipanggil dari thread yang sama.

## Dokumentasi API Task Manager

API ini menyediakan fitur manajemen tugas (Task Manager) berformat JSON dengan 5 endpoint utama. Berikut adalah spesifikasi dan aturan yang berlaku:

### Daftar Endpoint

| Method | Path | Deskripsi | Status Sukses | Status Gagal |
|---|---|---|---|---|
| GET | `/tasks` | Mengambil seluruh daftar tugas | 200 | 500 |
| POST | `/tasks` | Membuat tugas baru | 201 | 400, 500 |
| GET | `/tasks/{id}` | Mengambil detail tugas berdasarkan ID | 200 | 400, 404, 500 |
| PUT | `/tasks/{id}` | Memperbarui data tugas berdasarkan ID | 200 | 400, 404, 500 |
| DELETE| `/tasks/{id}` | Menghapus tugas dari sistem | 204 | 400, 404, 500 |

### Contoh Request & Respons

**Contoh Request Body (POST / PUT):**
Permintaan pembuatan atau pembaruan tugas hanya menerima field yang diizinkan (ID dibuat otomatis oleh sistem).
```json
{
  "judul": "Menyelesaikan tugas backend level 10",
  "selesai": false
}
```

Penjelasan Desain dan Penanganan Error
1. Kenapa ID yang bukan angka (misal /tasks/abc) mengembalikan 400, bukan 404?
Status 400 (Bad Request) digunakan karena klien mengirimkan input dengan sintaks atau format yang salah. Endpoint mengharapkan sebuah angka (int), namun menerima string. Server menolak permintaan ini di awal validasi karena cacat format, sebelum mencarinya ke database. Status 404 (Not Found) hanya dikembalikan jika format ID dari klien sudah benar (berupa angka), namun setelah dicari, data dengan ID tersebut memang tidak tersedia.

2. Kenapa error 500 tidak menampilkan detail aslinya ke klien?
Status 500 (Internal Server Error) menandakan terjadinya kendala di sisi server (misalnya database gagal merespons). Detail asli dari error ini tidak dikembalikan kepada klien demi keamanan; pesan asli bisa membocorkan kredensial, IP database, atau arsitektur aplikasi ke pihak luar. Sebagai gantinya, klien hanya menerima pesan generik seperti {"error":"terjadi kesalahan internal"}, sementara detail error aslinya dicatat (print) ke dalam log server untuk keperluan pelacakan bug oleh tim internal.

## Analisis Pertemuan 7

1. `Delete` tugas dan `INSERT` log harus berada dalam satu **transaksi** untuk menjamin sifat **atomik** (semua berhasil atau tidak sama sekali). Jika keduanya dijalankan sebagai dua statement terpisah dan statement kedua (INSERT log) gagal, maka tugas sudah telanjur terhapus namun riwayat penghapusannya hilang. Hal ini merusak integritas data. Dengan transaksi, kegagalan saat INSERT log akan memicu **rollback**, sehingga tugas batal dihapus dan konsistensi data tetap terjaga.

2. Perintah `docker compose up -d` selesai dengan cepat karena ia hanya memerintahkan Docker untuk menghidupkan *container*, lalu langsung mengembalikan kendali ke terminal. Padahal, *service* PostgreSQL di dalamnya masih membutuhkan waktu beberapa detik untuk *booting* dan membuka port. Jika aplikasi Go langsung mencoba terkoneksi saat itu, pasti akan gagal (*connection refused*). Kombinasi **healthcheck** dan flag `--wait` menolong dengan cara menahan terminal dan secara aktif mengecek kesiapan database (menggunakan `pg_isready`). Terminal baru akan dikembalikan setelah database benar-benar **siap** menerima koneksi.
## Analisis Pertemuan 9


1. Kenapa `Recover` harus berada di dalam `Logging`?
Middleware `Recover` harus diletakkan di **dalam** `Logging` (urutan `Logging` di luar, `Recover` di dalam) agar ketika handler mengalami panic, panic tersebut ditangkap oleh `Recover` dan diubah menjadi HTTP status 500. Karena `Logging` berada di luar, ia tetap menunggu `Recover` selesai bekerja, sehingga status 500 tersebut berhasil dicatat di log. Jika urutannya dibalik (`Recover` di luar, `Logging` di dalam), maka ketika handler panic, `Logging` ikut mati seketika sebelum sempat mencatat apapun, sehingga request yang menyebabkan panic tersebut akan hilang tanpa jejak di log.

2. Apakah `Recover` menyelamatkan goroutine baru?
Tidak. Middleware `Recover` (yang menggunakan `defer recover()`) hanya bisa menangkap panic yang terjadi pada goroutine yang persis sama dengan tempat ia dieksekusi (goroutine utama request tersebut). Jika handler kita membuat `goroutine` baru secara asinkron dan terjadi panic di dalam goroutine baru tersebut, panic itu akan lolos dari jangkauan `Recover` dan tetap menyebabkan server Go *crash* atau mati total.

## Analisis Pertemuan 10

1. `Delete` tugas dan `INSERT` log harus berada dalam satu **transaksi** untuk menjamin sifat **atomik** (semua berhasil atau tidak sama sekali). Jika keduanya dijalankan sebagai dua statement terpisah dan statement kedua (INSERT log) gagal, maka tugas sudah telanjur terhapus namun riwayat penghapusannya hilang. Hal ini merusak integritas data. Dengan transaksi, kegagalan saat INSERT log akan memicu **rollback**, sehingga tugas batal dihapus dan konsistensi data tetap terjaga.

2. Perintah `docker compose up -d` selesai dengan cepat karena ia hanya memerintahkan Docker untuk menghidupkan *container*, lalu langsung mengembalikan kendali ke terminal. Padahal, *service* PostgreSQL di dalamnya masih membutuhkan waktu beberapa detik untuk *booting* dan membuka port. Jika aplikasi Go langsung mencoba terkoneksi saat itu, pasti akan gagal (*connection refused*). Kombinasi **healthcheck** dan flag `--wait` menolong dengan cara menahan terminal dan secara aktif mengecek kesiapan database (menggunakan `pg_isready`). Terminal baru akan dikembalikan setelah database benar-benar **siap** menerima koneksi.
