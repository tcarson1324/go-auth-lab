package main

import (
	"database/sql"
	"go-auth-lab/handlers"
	"go-auth-lab/middleware"
	"go-auth-lab/ratelimit"
	"net/http"
)

func NewRouter(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	rl := ratelimit.NewRateLimiter()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		handlers.HandlerHomePage(w, r, db)
	})
	mux.Handle("GET /notes/edit", middleware.RequireAuth(db,
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handlers.HandlerEditNote(w, r, db)
		}),
	))
	mux.Handle("POST /notes",
		middleware.RequireAuth(db, middleware.RequireCSRF(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handlers.HandlerCreateNote(w, r, db)
			}),
		)),
	)
	mux.Handle("POST /notes/edit",
		middleware.RequireAuth(db, middleware.RequireCSRF(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handlers.HandlerUpdateNote(w, r, db)
			}),
		)),
	)
	mux.Handle("POST /notes/delete",
		middleware.RequireAuth(db, middleware.RequireCSRF(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handlers.HandlerDelteNote(w, r, db)
			}),
		)),
	)
	mux.Handle("GET /profile",
		middleware.RequireAuth(db,
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handlers.HandlerProfile(w, r, db)
			}),
		),
	)

	mux.HandleFunc("GET /register", handlers.HandlerRegisterPage)
	mux.HandleFunc("POST /register", func(w http.ResponseWriter, r *http.Request) {
		handlers.HandlerAddUser(w, r, db)
	})
	mux.HandleFunc("GET /login", handlers.HandlerLoginPage)
	mux.Handle("POST /login",
	middleware.RateLimitMiddleWare(rl, http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			handlers.HandlerLogin(w, r, db)
		},
	)),
)
	
	mux.Handle("POST /logout",
		middleware.RequireAuth(db, middleware.RequireCSRF(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handlers.HandlerLogout(w, r, db)
			}),
		)),
	)
	return mux
}
