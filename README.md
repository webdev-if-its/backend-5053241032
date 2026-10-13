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
