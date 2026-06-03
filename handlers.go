package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func writeJSON(w http.ResponseWriter, code int, resp Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(resp)
}

func success(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusOK, Response{Code: 0, Message: "success", Data: data})
}

func fail(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, Response{Code: 1, Message: message})
}

func CreateStudentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var s Student
	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if s.Nickname == "" || s.Phone == "" || s.StudyStage == "" || s.EnrollDate == "" || s.Status == "" {
		fail(w, http.StatusBadRequest, "missing required fields")
		return
	}

	validStages := map[string]bool{"体验": true, "初级": true, "中级": true, "高级": true}
	if !validStages[s.StudyStage] {
		fail(w, http.StatusBadRequest, "invalid study_stage")
		return
	}

	validStatus := map[string]bool{"在籍": true, "休学": true, "结业": true}
	if !validStatus[s.Status] {
		fail(w, http.StatusBadRequest, "invalid status")
		return
	}

	err = CreateStudent(&s)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			fail(w, http.StatusBadRequest, "phone number already exists")
			return
		}
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	success(w, s)
}

func ListStudentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	students, err := ListStudents()
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	success(w, students)
}

func CreateArtworkHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var a Artwork
	err := json.NewDecoder(r.Body).Decode(&a)
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if a.StudentID == 0 || a.Title == "" || a.Craft == "" || a.FinishDate == "" {
		fail(w, http.StatusBadRequest, "missing required fields")
		return
	}

	validCrafts := map[string]bool{"拉坯": true, "手捏": true, "泥板": true, "注浆": true}
	if !validCrafts[a.Craft] {
		fail(w, http.StatusBadRequest, "invalid craft")
		return
	}

	_, err = GetStudent(a.StudentID)
	if err != nil {
		fail(w, http.StatusBadRequest, "student not found")
		return
	}

	err = CreateArtwork(&a)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	success(w, a)
}

func ListArtworksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	studentIDStr := r.URL.Query().Get("student_id")
	if studentIDStr != "" {
		studentID, err := strconv.ParseInt(studentIDStr, 10, 64)
		if err != nil {
			fail(w, http.StatusBadRequest, "invalid student_id")
			return
		}
		artworks, err := ListArtworksByStudent(studentID)
		if err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
		success(w, artworks)
		return
	}

	artworks, err := ListArtworks()
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	success(w, artworks)
}

func CreateScoreHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req ScoreRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if !ValidateTeacherToken(req.TeacherToken) {
		fail(w, http.StatusForbidden, "invalid teacher token")
		return
	}

	if req.ArtworkID == 0 || req.Shape == 0 || req.Color == 0 || req.Craftsmanship == 0 {
		fail(w, http.StatusBadRequest, "missing required fields")
		return
	}

	if req.Shape < 1 || req.Shape > 5 || req.Color < 1 || req.Color > 5 || req.Craftsmanship < 1 || req.Craftsmanship > 5 {
		fail(w, http.StatusBadRequest, "score must be between 1 and 5")
		return
	}

	_, err = GetArtwork(req.ArtworkID)
	if err != nil {
		fail(w, http.StatusBadRequest, "artwork not found")
		return
	}

	hasScore, err := ArtworkHasScore(req.ArtworkID)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if hasScore {
		fail(w, http.StatusBadRequest, "artwork already scored")
		return
	}

	score := &Score{
		ArtworkID:     req.ArtworkID,
		Shape:         req.Shape,
		Color:         req.Color,
		Craftsmanship: req.Craftsmanship,
	}

	err = CreateScore(score)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	success(w, score)
}

func ListPublicArtworksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	artworks, err := ListPublicArtworks()
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	success(w, artworks)
}

func StudentStatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		fail(w, http.StatusBadRequest, "missing student id")
		return
	}

	studentID, err := strconv.ParseInt(pathParts[4], 10, 64)
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid student id")
		return
	}

	stats, err := GetStudentStats(studentID)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	success(w, stats)
}

func MonthlyCraftStatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	stats, err := GetMonthlyCraftStats()
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	success(w, stats)
}
