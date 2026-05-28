package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Series struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Frequency   string `json:"frequency"`
}

type Video struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	SeriesID    int    `json:"seriesId"`
	SeriesName  string `json:"seriesName"`
	PublishDate string `json:"publishDate"`
	VideoLink   string `json:"videoLink"`
	Status      string `json:"status"`
	Views       int    `json:"views"`
	Likes       int    `json:"likes"`
}

type SeriesStats struct {
	SeriesID     int      `json:"seriesId"`
	SeriesName   string   `json:"seriesName"`
	TotalVideos  int      `json:"totalVideos"`
	TotalViews   int      `json:"totalViews"`
	AverageViews *float64 `json:"averageViews"`
}

var db *sql.DB

var validCategories = map[string]bool{
	"科技": true,
	"生活": true,
	"教程": true,
	"娱乐": true,
	"其他": true,
}

var validFrequencies = map[string]bool{
	"每日": true,
	"每周": true,
	"双周": true,
	"每月": true,
}

var validStatuses = map[string]bool{
	"规划中": true,
	"拍摄中": true,
	"剪辑中": true,
	"已发布": true,
}

func validateSeries(s Series) string {
	if s.Name == "" {
		return "系列名称不能为空"
	}
	if !validCategories[s.Category] {
		return "分类无效，可选值：科技/生活/教程/娱乐/其他"
	}
	if !validFrequencies[s.Frequency] {
		return "发布频率无效，可选值：每日/每周/双周/每月"
	}
	return ""
}

func validateVideo(v Video) string {
	if v.Title == "" {
		return "视频标题不能为空"
	}
	if v.SeriesID == 0 {
		return "请选择所属系列"
	}
	if !validStatuses[v.Status] {
		return "状态无效，可选值：规划中/拍摄中/剪辑中/已发布"
	}
	if v.PublishDate == "" {
		return "请选择发布日期"
	}
	return ""
}

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./video_manager.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	initDB()

	http.HandleFunc("/api/series", seriesHandler)
	http.HandleFunc("/api/series/", seriesHandler)
	http.HandleFunc("/api/videos", videoHandler)
	http.HandleFunc("/api/videos/", videoHandler)
	http.HandleFunc("/api/stats", statsHandler)
	http.HandleFunc("/api/calendar", calendarHandler)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./static/index.html")
		} else {
			http.ServeFile(w, r, "./static/"+r.URL.Path)
		}
	})

	fmt.Println("Server running on :7189")
	http.ListenAndServe(":7189", nil)
}

func initDB() {
	seriesTable := `
	CREATE TABLE IF NOT EXISTS series (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		category TEXT NOT NULL,
		description TEXT,
		frequency TEXT NOT NULL
	);`
	_, err := db.Exec(seriesTable)
	if err != nil {
		panic(err)
	}

	videoTable := `
	CREATE TABLE IF NOT EXISTS videos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		series_id INTEGER NOT NULL,
		publish_date TEXT NOT NULL,
		video_link TEXT,
		status TEXT NOT NULL,
		views INTEGER DEFAULT 0,
		likes INTEGER DEFAULT 0,
		FOREIGN KEY (series_id) REFERENCES series(id)
	);`
	_, err = db.Exec(videoTable)
	if err != nil {
		panic(err)
	}
}

func seriesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/series/")

	switch r.Method {
	case "GET":
		if idStr != "" && idStr != "/api/series" {
			getSeries(w, r, idStr)
		} else {
			getAllSeries(w, r)
		}
	case "POST":
		createSeries(w, r)
	case "PUT":
		updateSeries(w, r, idStr)
	case "DELETE":
		deleteSeries(w, r, idStr)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func getAllSeries(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, category, description, frequency FROM series ORDER BY id DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var seriesList []Series
	for rows.Next() {
		var s Series
		err := rows.Scan(&s.ID, &s.Name, &s.Category, &s.Description, &s.Frequency)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		seriesList = append(seriesList, s)
	}

	json.NewEncoder(w).Encode(seriesList)
}

func getSeries(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var s Series
	err = db.QueryRow("SELECT id, name, category, description, frequency FROM series WHERE id = ?", id).
		Scan(&s.ID, &s.Name, &s.Category, &s.Description, &s.Frequency)
	if err == sql.ErrNoRows {
		http.Error(w, "Series not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(s)
}

func createSeries(w http.ResponseWriter, r *http.Request) {
	var s Series
	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if msg := validateSeries(s); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO series (name, category, description, frequency) VALUES (?, ?, ?, ?)",
		s.Name, s.Category, s.Description, s.Frequency)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	s.ID = int(id)
	json.NewEncoder(w).Encode(s)
}

func updateSeries(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var s Series
	err = json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if msg := validateSeries(s); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE series SET name = ?, category = ?, description = ?, frequency = ? WHERE id = ?",
		s.Name, s.Category, s.Description, s.Frequency, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.ID = id
	json.NewEncoder(w).Encode(s)
}

func deleteSeries(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("DELETE FROM videos WHERE series_id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = db.Exec("DELETE FROM series WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func videoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/videos/")

	switch r.Method {
	case "GET":
		if idStr != "" && idStr != "/api/videos" {
			getVideo(w, r, idStr)
		} else {
			getAllVideos(w, r)
		}
	case "POST":
		createVideo(w, r)
	case "PUT":
		updateVideo(w, r, idStr)
	case "DELETE":
		deleteVideo(w, r, idStr)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func getAllVideos(w http.ResponseWriter, r *http.Request) {
	seriesID := r.URL.Query().Get("seriesId")

	var rows *sql.Rows
	var err error

	if seriesID != "" {
		rows, err = db.Query(`
			SELECT v.id, v.title, v.series_id, s.name, v.publish_date, v.video_link, v.status, v.views, v.likes
			FROM videos v
			LEFT JOIN series s ON v.series_id = s.id
			WHERE v.series_id = ?
			ORDER BY v.publish_date DESC`, seriesID)
	} else {
		rows, err = db.Query(`
			SELECT v.id, v.title, v.series_id, s.name, v.publish_date, v.video_link, v.status, v.views, v.likes
			FROM videos v
			LEFT JOIN series s ON v.series_id = s.id
			ORDER BY v.publish_date DESC`)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var videos []Video
	for rows.Next() {
		var v Video
		err := rows.Scan(&v.ID, &v.Title, &v.SeriesID, &v.SeriesName, &v.PublishDate, &v.VideoLink, &v.Status, &v.Views, &v.Likes)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		videos = append(videos, v)
	}

	json.NewEncoder(w).Encode(videos)
}

func getVideo(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var v Video
	err = db.QueryRow(`
		SELECT v.id, v.title, v.series_id, s.name, v.publish_date, v.video_link, v.status, v.views, v.likes
		FROM videos v
		LEFT JOIN series s ON v.series_id = s.id
		WHERE v.id = ?`, id).
		Scan(&v.ID, &v.Title, &v.SeriesID, &v.SeriesName, &v.PublishDate, &v.VideoLink, &v.Status, &v.Views, &v.Likes)
	if err == sql.ErrNoRows {
		http.Error(w, "Video not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(v)
}

func createVideo(w http.ResponseWriter, r *http.Request) {
	var v Video
	err := json.NewDecoder(r.Body).Decode(&v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if msg := validateVideo(v); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	result, err := db.Exec(`
		INSERT INTO videos (title, series_id, publish_date, video_link, status, views, likes)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		v.Title, v.SeriesID, v.PublishDate, v.VideoLink, v.Status, v.Views, v.Likes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	v.ID = int(id)
	json.NewEncoder(w).Encode(v)
}

func updateVideo(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var v Video
	err = json.NewDecoder(r.Body).Decode(&v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if msg := validateVideo(v); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	_, err = db.Exec(`
		UPDATE videos SET title = ?, series_id = ?, publish_date = ?, video_link = ?, status = ?, views = ?, likes = ?
		WHERE id = ?`,
		v.Title, v.SeriesID, v.PublishDate, v.VideoLink, v.Status, v.Views, v.Likes, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	v.ID = id
	json.NewEncoder(w).Encode(v)
}

func deleteVideo(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("DELETE FROM videos WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	rows, err := db.Query(`
		SELECT s.id, s.name,
		       COUNT(v.id) as total_videos,
		       COALESCE(SUM(v.views), 0) as total_views
		FROM series s
		LEFT JOIN videos v ON s.id = v.series_id
		GROUP BY s.id, s.name
		ORDER BY total_views DESC`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var stats []SeriesStats
	for rows.Next() {
		var st SeriesStats
		err := rows.Scan(&st.SeriesID, &st.SeriesName, &st.TotalVideos, &st.TotalViews)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if st.TotalVideos > 0 {
			avg := float64(st.TotalViews) / float64(st.TotalVideos)
			st.AverageViews = &avg
		}
		stats = append(stats, st)
	}

	json.NewEncoder(w).Encode(stats)
}

func calendarHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	monthStr := r.URL.Query().Get("month")
	yearStr := r.URL.Query().Get("year")

	if monthStr != "" {
		month, _ = strconv.Atoi(monthStr)
	}
	if yearStr != "" {
		year, _ = strconv.Atoi(yearStr)
	}

	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0).Add(-time.Nanosecond)

	rows, err := db.Query(`
		SELECT v.id, v.title, v.series_id, s.name, v.publish_date, v.video_link, v.status, v.views, v.likes
		FROM videos v
		LEFT JOIN series s ON v.series_id = s.id
		WHERE v.publish_date >= ? AND v.publish_date <= ?
		ORDER BY v.publish_date ASC`,
		startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var videos []Video
	for rows.Next() {
		var v Video
		err := rows.Scan(&v.ID, &v.Title, &v.SeriesID, &v.SeriesName, &v.PublishDate, &v.VideoLink, &v.Status, &v.Views, &v.Likes)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		videos = append(videos, v)
	}

	json.NewEncoder(w).Encode(videos)
}
