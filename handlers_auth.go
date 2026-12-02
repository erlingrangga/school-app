
package main

import (
	"crypto/subtle"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"golang.org/x/crypto/bcrypt"
)

type LoginPage struct {
	Error string
	CSRF  string
}

const loginCSRFCookie = "login_csrf"

func setLoginCSRF(w http.ResponseWriter) string {
	token := newToken()

	http.SetCookie(w, &http.Cookie{
		Name:     loginCSRFCookie,
		Value:    token,
		Path:     "/login",
		MaxAge:   300,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secureCookies,
	})

	return token
}

func validLoginCSRF(r *http.Request) bool {
	cookie, err := r.Cookie(loginCSRFCookie)
	if err != nil {
		return false
	}

	token := r.FormValue("csrf")
	if token == "" {
		return false
	}

	return subtle.ConstantTimeCompare(
		[]byte(cookie.Value),
		[]byte(token),
	) == 1
}

// authenticate checks a username and password against the users table.
func authenticate(username, password string) (s Session, ok bool, err error) {
	var hash string

	err = db.QueryRow(
		"SELECT id, username, password, role FROM users WHERE username = ?",
		username,
	).Scan(&s.UserID, &s.Username, &hash, &s.Role)

	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, false, nil
	}

	if err != nil {
		return Session{}, false, err
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return Session{}, false, nil
	}

	return s, true, nil
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}

	if _, ok := currentSession(r); ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	page := LoginPage{}

	if r.Method == http.MethodPost {
		if !validLoginCSRF(r) {
			page.Error = "Invalid or expired form. Please try again."
			page.CSRF = setLoginCSRF(w)
			w.WriteHeader(http.StatusForbidden)
			tpl.ExecuteTemplate(w, "login.html", page)
			return
		}

		ip := clientIP(r)

		if wait := loginLimiter.blocked(ip); wait > 0 {
			w.Header().Set(
				"Retry-After",
				strconv.Itoa(int(wait.Seconds())+1),
			)
			page.Error = "Too many failed attempts. Please wait a minute and try again."
			page.CSRF = setLoginCSRF(w)
			w.WriteHeader(http.StatusTooManyRequests)
			tpl.ExecuteTemplate(w, "login.html", page)
			return
		}

		s, ok, err := authenticate(
			r.FormValue("username"),
			r.FormValue("password"),
		)

		if err != nil {
			log.Println(err)
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}

		if ok {
			loginLimiter.reset(ip)

			http.SetCookie(w, &http.Cookie{
				Name:     loginCSRFCookie,
				Value:    "",
				Path:     "/login",
				MaxAge:   -1,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				Secure:   secureCookies,
			})

			startSession(w, s)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		loginLimiter.fail(ip)
		page.Error = "Incorrect username or password."
	}

	page.CSRF = setLoginCSRF(w)
	tpl.ExecuteTemplate(w, "login.html", page)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}

	s, ok := currentSession(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if !csrfOK(r, s) {
		http.Error(
			w,
			"403 - Invalid or missing CSRF token.",
			http.StatusForbidden,
		)
		return
	}

	endSession(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
