package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

const teacherToken = "pottery_teacher_2024"

func InitDB(dbPath string) error {
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	err = db.Ping()
	if err != nil {
		return fmt.Errorf("ping db: %w", err)
	}

	err = createTables()
	if err != nil {
		return fmt.Errorf("create tables: %w", err)
	}

	return nil
}

func createTables() error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS students (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nickname TEXT NOT NULL,
			phone TEXT NOT NULL UNIQUE,
			study_stage TEXT NOT NULL CHECK(study_stage IN ('体验', '初级', '中级', '高级')),
			enroll_date TEXT NOT NULL,
			status TEXT NOT NULL CHECK(status IN ('在籍', '休学', '结业')),
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS artworks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			craft TEXT NOT NULL CHECK(craft IN ('拉坯', '手捏', '泥板', '注浆')),
			finish_date TEXT NOT NULL,
			image_url TEXT,
			is_exhibited INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (student_id) REFERENCES students(id)
		)`,
		`CREATE TABLE IF NOT EXISTS scores (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			artwork_id INTEGER NOT NULL UNIQUE,
			shape INTEGER NOT NULL CHECK(shape >= 1 AND shape <= 5),
			color INTEGER NOT NULL CHECK(color >= 1 AND color <= 5),
			craftsmanship INTEGER NOT NULL CHECK(craftsmanship >= 1 AND craftsmanship <= 5),
			average REAL NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (artwork_id) REFERENCES artworks(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_artworks_student ON artworks(student_id)`,
		`CREATE INDEX IF NOT EXISTS idx_artworks_craft ON artworks(craft)`,
		`CREATE INDEX IF NOT EXISTS idx_scores_artwork ON scores(artwork_id)`,
	}

	for _, stmt := range statements {
		_, err := db.Exec(stmt)
		if err != nil {
			return fmt.Errorf("exec %s: %w", stmt, err)
		}
	}

	return nil
}

func ValidateTeacherToken(token string) bool {
	return token == teacherToken
}

func CreateStudent(s *Student) error {
	result, err := db.Exec(`INSERT INTO students (nickname, phone, study_stage, enroll_date, status) VALUES (?, ?, ?, ?, ?)`,
		s.Nickname, s.Phone, s.StudyStage, s.EnrollDate, s.Status)
	if err != nil {
		return err
	}
	s.ID, _ = result.LastInsertId()
	s.CreatedAt = time.Now()
	return nil
}

func ListStudents() ([]Student, error) {
	rows, err := db.Query(`SELECT id, nickname, phone, study_stage, enroll_date, status, created_at FROM students ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		err := rows.Scan(&s.ID, &s.Nickname, &s.Phone, &s.StudyStage, &s.EnrollDate, &s.Status, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		students = append(students, s)
	}
	return students, rows.Err()
}

func GetStudent(id int64) (*Student, error) {
	var s Student
	err := db.QueryRow(`SELECT id, nickname, phone, study_stage, enroll_date, status, created_at FROM students WHERE id = ?`, id).
		Scan(&s.ID, &s.Nickname, &s.Phone, &s.StudyStage, &s.EnrollDate, &s.Status, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func CreateArtwork(a *Artwork) error {
	result, err := db.Exec(`INSERT INTO artworks (student_id, title, craft, finish_date, image_url, is_exhibited) VALUES (?, ?, ?, ?, ?, ?)`,
		a.StudentID, a.Title, a.Craft, a.FinishDate, a.ImageURL, a.IsExhibited)
	if err != nil {
		return err
	}
	a.ID, _ = result.LastInsertId()
	a.CreatedAt = time.Now()
	return nil
}

func ListArtworks() ([]Artwork, error) {
	rows, err := db.Query(`
		SELECT a.id, a.student_id, s.nickname, a.title, a.craft, a.finish_date, a.image_url, a.is_exhibited, a.created_at
		FROM artworks a LEFT JOIN students s ON a.student_id = s.id ORDER BY a.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var artworks []Artwork
	for rows.Next() {
		var a Artwork
		var isExhibited int
		err := rows.Scan(&a.ID, &a.StudentID, &a.StudentName, &a.Title, &a.Craft, &a.FinishDate, &a.ImageURL, &isExhibited, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		a.IsExhibited = isExhibited == 1
		artworks = append(artworks, a)
	}
	return artworks, rows.Err()
}

func ListArtworksByStudent(studentID int64) ([]Artwork, error) {
	rows, err := db.Query(`
		SELECT a.id, a.student_id, s.nickname, a.title, a.craft, a.finish_date, a.image_url, a.is_exhibited, a.created_at
		FROM artworks a LEFT JOIN students s ON a.student_id = s.id WHERE a.student_id = ? ORDER BY a.created_at DESC`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var artworks []Artwork
	for rows.Next() {
		var a Artwork
		var isExhibited int
		err := rows.Scan(&a.ID, &a.StudentID, &a.StudentName, &a.Title, &a.Craft, &a.FinishDate, &a.ImageURL, &isExhibited, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		a.IsExhibited = isExhibited == 1
		artworks = append(artworks, a)
	}
	return artworks, rows.Err()
}

func ArtworkHasScore(artworkID int64) (bool, error) {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM scores WHERE artwork_id = ?`, artworkID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func CreateScore(s *Score) error {
	avg := float64(s.Shape+s.Color+s.Craftsmanship) / 3.0
	s.Average = avg
	result, err := db.Exec(`INSERT INTO scores (artwork_id, shape, color, craftsmanship, average) VALUES (?, ?, ?, ?, ?)`,
		s.ArtworkID, s.Shape, s.Color, s.Craftsmanship, s.Average)
	if err != nil {
		return err
	}
	s.ID, _ = result.LastInsertId()
	s.CreatedAt = time.Now()
	return nil
}

func ListPublicArtworks() ([]PublicArtwork, error) {
	rows, err := db.Query(`
		SELECT a.id, a.student_id, s.nickname, a.title, a.craft, a.finish_date, a.image_url, sc.average
		FROM artworks a
		LEFT JOIN students s ON a.student_id = s.id
		LEFT JOIN scores sc ON a.id = sc.artwork_id
		WHERE a.is_exhibited = 1 AND sc.average >= 4.0
		ORDER BY sc.average DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var artworks []PublicArtwork
	for rows.Next() {
		var pa PublicArtwork
		err := rows.Scan(&pa.ID, &pa.StudentID, &pa.StudentName, &pa.Title, &pa.Craft, &pa.FinishDate, &pa.ImageURL, &pa.AverageScore)
		if err != nil {
			return nil, err
		}
		pa.IsExhibited = true
		artworks = append(artworks, pa)
	}
	return artworks, rows.Err()
}

func GetStudentStats(studentID int64) (*StudentStats, error) {
	var stats StudentStats
	stats.StudentID = studentID

	err := db.QueryRow(`SELECT nickname FROM students WHERE id = ?`, studentID).Scan(&stats.Nickname)
	if err != nil {
		return nil, err
	}

	err = db.QueryRow(`SELECT COUNT(*) FROM artworks WHERE student_id = ?`, studentID).Scan(&stats.ArtworkCount)
	if err != nil {
		return nil, err
	}

	var avgScore sql.NullFloat64
	err = db.QueryRow(`
		SELECT AVG(sc.average) FROM scores sc
		JOIN artworks a ON sc.artwork_id = a.id
		WHERE a.student_id = ?`, studentID).Scan(&avgScore)
	if err != nil {
		return nil, err
	}
	if avgScore.Valid {
		stats.AvgScore = avgScore.Float64
	}

	return &stats, nil
}

func GetMonthlyCraftStats() ([]CraftStats, error) {
	now := time.Now()
	year, month, _ := now.Date()
	startDate := fmt.Sprintf("%04d-%02d-01", year, month)
	endDate := fmt.Sprintf("%04d-%02d-%02d", year, month+1, 1)

	rows, err := db.Query(`
		SELECT craft, COUNT(*) FROM artworks
		WHERE finish_date >= ? AND finish_date < ?
		GROUP BY craft ORDER BY COUNT(*) DESC`, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []CraftStats
	for rows.Next() {
		var cs CraftStats
		err := rows.Scan(&cs.Craft, &cs.Count)
		if err != nil {
			return nil, err
		}
		stats = append(stats, cs)
	}
	return stats, rows.Err()
}

func GetArtwork(id int64) (*Artwork, error) {
	var a Artwork
	var isExhibited int
	err := db.QueryRow(`
		SELECT a.id, a.student_id, s.nickname, a.title, a.craft, a.finish_date, a.image_url, a.is_exhibited, a.created_at
		FROM artworks a LEFT JOIN students s ON a.student_id = s.id WHERE a.id = ?`, id).
		Scan(&a.ID, &a.StudentID, &a.StudentName, &a.Title, &a.Craft, &a.FinishDate, &a.ImageURL, &isExhibited, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	a.IsExhibited = isExhibited == 1
	return &a, nil
}
