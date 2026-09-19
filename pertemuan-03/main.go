package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// TODO(Level 1): lihat SOAL.md untuk kontrak lengkap tiap fungsi di bawah.
// Ganti setiap "panic" dengan implementasi yang benar.

// ErrTugasTidakDitemukan dikembalikan ketika ID tugas yang dicari/dihapus
// tidak ada di daftar.
var ErrTugasTidakDitemukan = errors.New("tugas tidak ditemukan")

// ErrInputKosong dikembalikan ketika judul tugas yang diberikan kosong
// (atau hanya berisi spasi).
var ErrInputKosong = errors.New("input tidak boleh kosong")

// Task merepresentasikan satu tugas.
type Task struct {
	ID      int
	Judul   string
	Selesai bool
}

// TokoTugas menyimpan seluruh tugas di memori (bukan database), penghitung
// ID berikutnya, serta catatan operasi (dipakai di Level 7).
type TokoTugas struct {
	Daftar []Task
	NextID int
	Log    []string
}

func TambahTugas(toko *TokoTugas, judul string) (Task, error) {

	tugas := Task{
		ID:      toko.NextID + 1,
		Judul:   judul,
		Selesai: false,
	}
	if strings.TrimSpace(tugas.Judul) == "" {
		return Task{}, ErrInputKosong
	}

	toko.Daftar = append(toko.Daftar, tugas)
	toko.NextID = tugas.ID

	return tugas, nil
}

func LihatTugas(toko *TokoTugas, id int) (Task, error) {

	for _, task := range toko.Daftar {
		if task.ID == id {
			return task, nil
		}
	}
	return Task{}, ErrTugasTidakDitemukan
}

func HapusTugas(toko *TokoTugas, id int) error {
	for i, task := range toko.Daftar {
		if task.ID == id {
			toko.Daftar = append(toko.Daftar[:i], toko.Daftar[i+1:]...)
			return nil
		}
	}
	return ErrTugasTidakDitemukan
}

// HapusTugasTercatat memanggil HapusTugas, lalu memakai defer untuk
// MENCATAT hasilnya ke toko.Log -- baik saat berhasil maupun saat gagal.
func HapusTugasTercatat(toko *TokoTugas, id int) error {
	r := HapusTugas(toko, id)
	defer func() {
		if r == nil {
			toko.Log = append(toko.Log, fmt.Sprintf("Berhasil, %d", id))
		} else {
			toko.Log = append(toko.Log, "tugas gagal dihapus")
		}
	}()
	return r
}

// AmankanPanggilan menjalankan fn. Kalau fn panic, AmankanPanggilan
// menangkapnya lewat recover dan mengembalikannya sebagai error biasa,
// alih-alih membiarkan panic itu merambat dan menghentikan program.
func AmankanPanggilan(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	return fn()
}

// AmankanHandler membungkus next: kalau next panic saat memproses satu
// request, server tetap hidup untuk request-request lain (request yang
// panic itu dijawab status 500).
func AmankanHandler(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if r := recover(); r != nil {
				http.Error(w, fmt.Sprintf("%v", r), http.StatusInternalServerError)
			}
		}()
		next(w, r)
	}
}

// RekapStatus menghitung berapa tugas yang sudah selesai dan berapa yang
// belum, dikembalikan sebagai map dengan persis dua kunci: "selesai" dan
// "belum selesai".
func RekapStatus(toko *TokoTugas) map[string]int {
	result := map[string]int{
		"selesai":       0,
		"belum selesai": 0,
	}
	for _, task := range toko.Daftar {
		if task.Selesai {
			result["selesai"]++
		} else {
			result["belum selesai"]++
		}
	}
	return result
}

// BuatHandlerTugas mengembalikan HandlerFunc yang menuliskan daftar tugas
// di toko sebagai teks biasa ke w (satu tugas per baris), diikuti satu
// baris ringkasan dari RekapStatus.
func BuatHandlerTugas(toko *TokoTugas) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for _, task := range toko.Daftar {
			status := "belum selesai"
			if task.Selesai {
				status = "selesai"
			}
			fmt.Fprintf(w, "%d. %s [%s]\n", task.ID, task.Judul, status)
		}

		rekap := RekapStatus(toko)
		fmt.Fprintf(w, "\nRingkasan: %d selesai, %d belum selesai\n",
			rekap["selesai"], rekap["belum selesai"])
	}
}

func main() {
	fmt.Println("Task Manager v0 - pertemuan 3")

	toko := &TokoTugas{}
	http.HandleFunc("/tasks", AmankanHandler(BuatHandlerTugas(toko)))

	fmt.Println("Server jalan di :8080")
	http.ListenAndServe(":8080", nil)
}
