package main

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// TODO: lihat SOAL.md untuk kontrak lengkap tiap fungsi/method di bawah.
// Ganti setiap "panic" dengan implementasi yang benar. Tambahkan import
// (mis. "strings") sendiri kalau memang dibutuhkan.

// ErrTugasTidakDitemukan dikembalikan ketika ID tugas tidak ada.
var ErrTugasTidakDitemukan = errors.New("tugas tidak ditemukan")

// ErrInputKosong dikembalikan ketika judul kosong (atau hanya spasi).
var ErrInputKosong = errors.New("input tidak boleh kosong")

// ErrDaftarKosong dikembalikan oleh Max ketika slice-nya kosong.
var ErrDaftarKosong = errors.New("daftar kosong")

// Timestamps dipakai lewat embedding (composition) di Task.
type Timestamps struct {
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Touch menyetel UpdatedAt ke waktu sekarang. (Level 9)
func (ts *Timestamps) Touch() {
	ts.UpdatedAt = time.Now()
}

// Task merepresentasikan satu tugas.
type Task struct {
	ID      int
	Judul   string
	Selesai bool
	Timestamps
}

// NewTask membuat Task baru dari judul. (Level 1)
func NewTask(judul string) (Task, error) {
	if strings.TrimSpace(judul) == "" {
		return Task{}, ErrInputKosong
	}
	judul = strings.TrimSpace(judul)
	sekarang := time.Now()
	return Task{
		Judul:   judul,
		Selesai: false,
		Timestamps: Timestamps{
			CreatedAt: sekarang,
			UpdatedAt: sekarang,
		},
	}, nil

}

// MarkDone menandai tugas selesai. (Level 2)
func (t *Task) MarkDone() {
	t.Selesai = true
	t.Touch()
}

// Rename mengganti judul tugas. (Level 3)
func (t *Task) Rename(judul string) error {
	if strings.TrimSpace(judul) == "" {
		return ErrInputKosong
	}
	t.Judul = strings.TrimSpace(judul)
	t.Touch()
	return nil
}

// String membuat Task memenuhi fmt.Stringer. (Level 10)
func (t Task) String() string {
	if t.Selesai {
		return fmt.Sprintf("[x] %v. %v", t.ID, t.Judul)
	}
	return fmt.Sprintf("[ ] %v. %v", t.ID, t.Judul)
}

// TaskStore adalah kontrak penyimpanan tugas. JANGAN diubah -- yang kalian
// tulis adalah implementasinya (MemoryStore).
type TaskStore interface {
	Add(t Task) (Task, error)
	Get(id int) (Task, error)
	List() []Task
	Delete(id int) error
}

// MemoryStore menyimpan tugas di memori.
type MemoryStore struct {
	tasks []Task
	ID    int
}

// Pastikan *MemoryStore memenuhi TaskStore -- kalau tidak, kode gagal
// dikompilasi di sini, bukan baru ketahuan saat dijalankan.
var _ TaskStore = (*MemoryStore)(nil)

// NewMemoryStore membuat store kosong.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tasks: []Task{},
		ID:    1,
	}
}

// Add menyimpan tugas dan memberinya ID baru. (Level 4)
func (m *MemoryStore) Add(t Task) (Task, error) {
	if strings.TrimSpace(t.Judul) == "" {
		return Task{}, ErrInputKosong
	}
	t.ID = m.ID
	m.ID++
	m.tasks = append(m.tasks, t)
	return t, nil
}

// Get mencari tugas menurut ID. (Level 4)
func (m *MemoryStore) Get(id int) (Task, error) {
	for _, t := range m.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return Task{}, ErrTugasTidakDitemukan
}

// List mengembalikan seluruh tugas. (Level 5)
func (m *MemoryStore) List() []Task {
	if len(m.tasks) == 0 {
		return []Task{}
	}

	var allTask []Task
	for _, t := range m.tasks {
		allTask = append(allTask, t)
	}
	return allTask
}

// Delete menghapus tugas menurut ID. (Level 6)
func (m *MemoryStore) Delete(id int) error {
	for ilham, t := range m.tasks {
		if t.ID == id {
			m.tasks = append(m.tasks[:ilham], m.tasks[ilham+1:]...)
			return nil
		}
	}
	return ErrTugasTidakDitemukan
}

// Filter mengembalikan elemen xs yang lolos pred. (Level 7)
func Filter[T any](xs []T, pred func(T) bool) []T {
	var result = []T{}
	for _, t := range xs {
		if pred(t) {
			result = append(result, t)
		}
	}
	return result
}

// Map mengubah tiap elemen xs dengan f. (Level 7)
func Map[T, U any](xs []T, f func(T) U) []U {
	var result = []U{}
	for _, t := range xs {
		result = append(result, f(t))
	}
	return result
}

// Contains melaporkan apakah v ada di xs. (Level 8)
func Contains[T comparable](xs []T, v T) bool {
	if slices.Contains(xs, v) {
		return true
	}
	return false
}

// Max mengembalikan elemen terbesar di xs. (Level 8)
func Max[T cmp.Ordered](xs []T) (T, error) {
	if len(xs) == 0 {
		var kosong T
		return kosong, ErrDaftarKosong
	}
	max := xs[0]

	for _, x := range xs {
		if x > max {
			max = x
		}
	}
	return max, nil
}

// Gabung menyambung String() tiap elemen dengan pemisah sep. (Level 10)
func Gabung[T fmt.Stringer](xs []T, sep string) string {
	if len(xs) == 0 {
		return ""
	}
	var result []string
	for _, x := range xs {
		result = append(result, x.String())
	}
	return strings.Join(result, sep)
}

func main() {
	fmt.Println("Task Manager v1 - pertemuan 4")

	var store TaskStore = NewMemoryStore()
	for _, judul := range []string{"Belajar struct", "Belajar interface"} {
		t, err := NewTask(judul)
		if err != nil {
			fmt.Println("gagal membuat tugas:", err)
			continue
		}
		if _, err := store.Add(t); err != nil {
			fmt.Println("gagal menyimpan tugas:", err)
		}
	}
	for _, t := range store.List() {
		fmt.Println(t)
	}
}
