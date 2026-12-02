
package main

import (
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UsersPage struct {
	User    Session
	Error   string
	Success string
}

func usersHandler(w http.ResponseWriter, r *http.Request, s Session) {
	page := UsersPage{User: s}

	if r.Method == http.MethodPost {
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")
		role := r.FormValue("role")

		switch {
		case username == "":
			page.Error = "Username is required."
		case len(password) < 6:
			page.Error = "Password must be at least 6 characters."
		case role != "admin" && role != "staff":
			page.Error = "Invalid role."
		default:
			hash, err := bcrypt.GenerateFromPassword(
				[]byte(password),
				bcrypt.DefaultCost,
			)

			if err != nil {
				http.Error(w, "Server error", http.StatusInternalServerError)
				return
			}

			_, err = db.Exec(
				"INSERT INTO users (username, password, role) VALUES (?, ?, ?)",
				username,
				string(hash),
				role,
			)

			if err != nil {
				if mysqlErrNo(err) == 1062 {
					page.Error = "Username already exists."
				} else {
					page.Error = "Could not create user."
				}
			} else {
				page.Success = "User created successfully."
			}
		}
	}

	tpl.ExecuteTemplate(w, "users.html", page)
}
