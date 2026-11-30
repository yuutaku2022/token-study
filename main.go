package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

func main() {
	db, err := openDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	registerRoutes(db)

	fmt.Println("Server started on :8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Println(err)
	}
}

func registerRoutes(db *sql.DB) {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Method:", r.Method)
		fmt.Println("Path:", r.URL.Path)

		w.WriteHeader(http.StatusInternalServerError)

		fmt.Fprintln(w, "Hello HTTP!")
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
		fmt.Println("Path:", r.URL.Path)
	})

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World!")
		fmt.Println("Path:", r.URL.Path)})
	
	http.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("This is Go API")
	})

	http.Handle("/users", loggingMiddleware(postOnlyMiddleware(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handleUsers(w, r, db)
		}),
	)))

	http.Handle("/login", loggingMiddleware(postOnlyMiddleware(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handleLogin(w, r, db)
		}),
	)))

	http.Handle("/profile", authMiddleware(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handleProfile(w, r, db)
		}),
	))

	http.Handle("/refresh", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handleRefreshToken(w, r, db)
		}),
	)
	
	http.Handle("/logout", authMiddleware(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handleLogout(w, r, db)
		}),
	))
}