
package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

var tpl = template.Must(
	template.New("").Funcs(template.FuncMap{
		"inc": func(i int) int {
			return i + 1
		},
	}).ParseGlob("templates/*.html"),
)

func main() {
	connectDB()
	defer db.Close()

	// Jalankan pembersihan sesi yang sudah kedaluwarsa.
	go cleanupSessions()

	mux := http.NewServeMux()

	// Authentication
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("POST /logout", logoutHandler)

	// Web pages
	mux.HandleFunc("GET /{$}", requireLogin(indexHandler))
	mux.HandleFunc("GET /create", requireLogin(createHandler))
	mux.HandleFunc("POST /create", requireLogin(createHandler))
	mux.HandleFunc("GET /edit", requireLogin(editHandler))
	mux.HandleFunc("POST /edit", requireLogin(editHandler))
	mux.HandleFunc("POST /delete", requireAdmin(deleteHandler))
	mux.HandleFunc("/users", requireAdmin(usersHandler))

	// API authentication
	mux.HandleFunc("POST /api/login", apiLoginHandler)
	mux.HandleFunc("GET /api/me", apiRequireLogin(apiMeHandler))
	mux.HandleFunc("POST /api/logout", apiRequireLogin(apiLogoutHandler))

	// API students and majors
	mux.HandleFunc("GET /api/majors", apiRequireLogin(apiListMajors))
	mux.HandleFunc("GET /api/students", apiRequireLogin(apiListStudents))
	mux.HandleFunc("GET /api/students/{id}", apiRequireLogin(apiGetStudent))
	mux.HandleFunc("POST /api/students", apiRequireLogin(apiCreateStudent))
	mux.HandleFunc("PUT /api/students/{id}", apiRequireLogin(apiUpdateStudent))
	mux.HandleFunc("DELETE /api/students/{id}", apiRequireAdmin(apiDeleteStudent))

	// API demo
	mux.HandleFunc("GET /api-demo", requireLogin(apiDemoHandler))

	// Security middleware and server timeouts
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           securityHeaders(limitBody(mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("Server running at http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
