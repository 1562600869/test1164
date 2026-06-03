package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

var fs http.Handler

func main() {
	port := flag.Int("port", 6839, "server port")
	flag.Parse()

	workDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	dbPath := filepath.Join(workDir, "pottery.db")

	err = InitDB(dbPath)
	if err != nil {
		log.Fatalf("init db failed: %v", err)
	}
	log.Printf("database initialized: %s", dbPath)

	fs = http.FileServer(http.Dir(workDir))

	mux := http.NewServeMux()

	mux.HandleFunc("/", IndexHandler)
	mux.HandleFunc("/api/students", StudentsHandler)
	mux.HandleFunc("/api/artworks", ArtworksHandler)
	mux.HandleFunc("/api/scores", CreateScoreHandler)
	mux.HandleFunc("/api/public", ListPublicArtworksHandler)
	mux.HandleFunc("/api/stats/student/", StudentStatsHandler)
	mux.HandleFunc("/api/stats/monthly-craft", MonthlyCraftStatsHandler)
	mux.HandleFunc("/static/", StaticHandler)

	addr := fmt.Sprintf("localhost:%d", *port)
	log.Printf("server starting on %s", addr)
	log.Printf("teacher token: pottery_teacher_2024")
	log.Fatal(http.ListenAndServe(addr, mux))
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		http.ServeFile(w, r, "index.html")
		return
	}
	fs.ServeHTTP(w, r)
}

func StaticHandler(w http.ResponseWriter, r *http.Request) {
	fs.ServeHTTP(w, r)
}

func StudentsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		ListStudentsHandler(w, r)
	case http.MethodPost:
		CreateStudentHandler(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func ArtworksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		ListArtworksHandler(w, r)
	case http.MethodPost:
		CreateArtworkHandler(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
