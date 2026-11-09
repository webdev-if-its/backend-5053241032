package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // mendaftarkan driver "pgx" untuk database/sql
)

// TODO: lihat SOAL.md untuk kontrak lengkap. Ganti setiap "panic" dengan
// implementasi yang benar; tambahkan import (context, errors, fmt, strings, ...)
// sendiri kalau dibutuhkan.
//
// Aturan yang berlaku untuk SEMUA method:
//   - nama tabel ditulis TANPA awalan schema ("tasks", bukan "public.tasks"):
//     test menjalankan tiap level di schema terpisah lewat search_path;
//   - nilai dari luar SELALU lewat placeholder ($1, $2, ...), tidak pernah
//     disambung ke string SQL;
//   - tiap operasi memakai context dengan timeout dbTimeout;
//   - error dari database dibungkus dengan %w dan konteks ("add task: ...").

// dbTimeout adalah batas waktu tiap operasi database. Sengaja `var` (bukan
// const) supaya test bisa mengecilkannya.
var dbTimeout = 3 * time.Second

// Connect membuka pool koneksi ke PostgreSQL dan MEMASTIKAN koneksinya benar-
// benar bisa dipakai. (Level 1)
func Connect(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close() // Pastikan resource dilepas jika ping gagal
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return db, nil
}

// PostgresStore adalah TaskStore yang menyimpan data di PostgreSQL.
type PostgresStore struct {
	db *sql.DB
}

// Pastikan *PostgresStore memenuhi TaskStore.
var _ TaskStore = (*PostgresStore)(nil)

// NewPostgresStore membungkus db menjadi TaskStore.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

// Migrate membuat tabel tasks dan task_logs kalau belum ada. Aman dipanggil
// berkali-kali. (Level 2)
func (s *PostgresStore) Migrate() error {
	// Buat context dengan batas waktu sesuai variabel dbTimeout dari starter
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	// Query SQL persis seperti spesifikasi Level 2
	query := `
		CREATE TABLE IF NOT EXISTS tasks(
			id      INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			judul   TEXT NOT NULL,
			selesai BOOLEAN NOT NULL DEFAULT FALSE
		);

		CREATE TABLE IF NOT EXISTS task_logs(
			id      INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			task_id INT NOT NULL,
			aksi    TEXT NOT NULL,
			waktu   TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		`

	// Eksekusi query menggunakan ExecContext agar mematuhi batas waktu
	_, err := s.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	return nil
}

// Add menyimpan tugas baru; ID dibuat oleh database. (Level 3)
func (s *PostgresStore) Add(t Task) (Task, error) {
	// 1. Bersihkan spasi di awal dan akhir judul
	judulTrim := strings.TrimSpace(t.Judul)

	// 2. Validasi input: jika kosong, tolak sebelum menyentuh database
	if judulTrim == "" {
		return Task{}, ErrInputKosong
	}

	// 3. Siapkan context dengan batas waktu
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	// 4. Query INSERT dengan placeholder ($1, $2) dan RETURNING id
	query := `INSERT INTO tasks (judul, selesai) VALUES ($1, $2) RETURNING id`

	// 5. Eksekusi query dan tangkap ID yang dihasilkan (RETURNING id -> Scan)
	err := s.db.QueryRowContext(ctx, query, judulTrim, t.Selesai).Scan(&t.ID)
	if err != nil {
		return Task{}, fmt.Errorf("add task: %w", err)
	}

	// 6. Perbarui struct dengan judul yang sudah bersih dan kembalikan
	t.Judul = judulTrim
	return t, nil
}

// Get mengambil satu tugas menurut ID. (Level 4)
func (s *PostgresStore) Get(id int) (Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	query := `SELECT id, judul, selesai FROM tasks WHERE id = $1`

	var t Task
	err := s.db.QueryRowContext(ctx, query, id).Scan(&t.ID, &t.Judul, &t.Selesai)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Task{}, ErrTugasTidakDitemukan
		}
		return Task{}, fmt.Errorf("get task: %w", err)
	}

	return t, nil
}

// List mengambil semua tugas berurutan menurut ID. (Level 4)
func (s *PostgresStore) List() ([]Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	tasks := []Task{}

	query := `SELECT id, judul, selesai FROM tasks ORDER BY id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Judul, &t.Selesai); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return tasks, nil
}

// Update mengganti judul dan status selesai tugas ber-ID t.ID. (Level 5)
func (s *PostgresStore) Update(t Task) (Task, error) {
	judulTrim := strings.TrimSpace(t.Judul)
	if judulTrim == "" {
		return Task{}, ErrInputKosong
	}
	t.Judul = judulTrim

	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	query := `UPDATE tasks SET judul = $1, selesai = $2 WHERE id = $3`

	result, err := s.db.ExecContext(ctx, query, t.Judul, t.Selesai, t.ID)
	if err != nil {
		return Task{}, fmt.Errorf("update task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return Task{}, fmt.Errorf("cek rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return Task{}, ErrTugasTidakDitemukan
	}

	return t, nil
}

// TambahBanyak menyimpan banyak tugas sekaligus memakai satu prepared
// statement. (Level 6 -- atomik di Level 8)
func (s *PostgresStore) TambahBanyak(judul []string) ([]Task, error) {
	if len(judul) == 0 {
		return []Task{}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	// 1. Mulai Transaksi
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}

	// 2. Pola Aman: selalu defer Rollback. Jika Commit berhasil di akhir,
	// Rollback ini akan diabaikan dengan aman.
	defer tx.Rollback()

	// 3. Buat Prepared Statement menggunakan objek transaksi (tx)
	query := `INSERT INTO tasks (judul, selesai) VALUES ($1, false) RETURNING id`
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("prepare statement: %w", err)
	}
	defer stmt.Close() // Pastikan statement juga ditutup

	tasks := make([]Task, 0, len(judul))

	for _, j := range judul {
		judulTrim := strings.TrimSpace(j)
		if judulTrim == "" {
			return nil, ErrInputKosong
		}

		var id int
		err := stmt.QueryRowContext(ctx, judulTrim).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("execute statement: %w", err)
		}

		tasks = append(tasks, Task{
			ID:      id,
			Judul:   judulTrim,
			Selesai: false,
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return tasks, nil
}

// Delete menghapus tugas dan mencatat aksinya ke task_logs DALAM SATU
// TRANSAKSI. (Level 7-8)
func (s *PostgresStore) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	defer tx.Rollback()

	deleteQuery := `DELETE FROM tasks WHERE id = $1`
	res, err := tx.ExecContext(ctx, deleteQuery, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("cek rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrTugasTidakDitemukan
	}

	logQuery := `INSERT INTO task_logs (task_id, aksi) VALUES ($1, 'hapus')`
	_, err = tx.ExecContext(ctx, logQuery, id)
	if err != nil {
		return fmt.Errorf("insert log: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}
