package main

import "time"

type Student struct {
	ID           int64     `json:"id"`
	Nickname     string    `json:"nickname"`
	Phone        string    `json:"phone"`
	StudyStage   string    `json:"study_stage"`
	EnrollDate   string    `json:"enroll_date"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type Artwork struct {
	ID          int64     `json:"id"`
	StudentID   int64     `json:"student_id"`
	StudentName string    `json:"student_name,omitempty"`
	Title       string    `json:"title"`
	Craft       string    `json:"craft"`
	FinishDate  string    `json:"finish_date"`
	ImageURL    string    `json:"image_url"`
	IsExhibited bool      `json:"is_exhibited"`
	CreatedAt   time.Time `json:"created_at"`
}

type Score struct {
	ID         int64     `json:"id"`
	ArtworkID  int64     `json:"artwork_id"`
	Shape      int       `json:"shape"`
	Color      int       `json:"color"`
	Craftsmanship int    `json:"craftsmanship"`
	Average    float64   `json:"average"`
	CreatedAt  time.Time `json:"created_at"`
}

type PublicArtwork struct {
	Artwork
	AverageScore float64 `json:"average_score"`
}

type StudentStats struct {
	StudentID    int64   `json:"student_id"`
	Nickname     string  `json:"nickname"`
	ArtworkCount int     `json:"artwork_count"`
	AvgScore     float64 `json:"avg_score"`
}

type CraftStats struct {
	Craft string `json:"craft"`
	Count int    `json:"count"`
}

type ScoreRequest struct {
	ArtworkID     int64  `json:"artwork_id"`
	Shape         int    `json:"shape"`
	Color         int    `json:"color"`
	Craftsmanship int    `json:"craftsmanship"`
	TeacherToken  string `json:"teacher_token"`
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
