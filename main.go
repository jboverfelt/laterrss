package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/goji/httpauth"
	"goji.io"
	"goji.io/pat"

	_ "github.com/lib/pq"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("failed to open db: %v", err)
		os.Exit(-1)
	}

	authOpts := httpauth.AuthOptions{
		Realm:    "Restricted",
		User:     os.Getenv("LATERRSS_USER"),
		Password: os.Getenv("LATERRSS_PASSWORD"),
	}

	mux := goji.NewMux()
	mux.Handle(pat.Get("/"), httpauth.BasicAuth(authOpts)(http.HandlerFunc(home)))
	mux.Handle(pat.Post("/"), httpauth.BasicAuth(authOpts)(handleAddURL(db)))
	mux.HandleFunc(pat.Get("/feed"), genRSS)
	http.ListenAndServe(":8000", mux)
}

func home(w http.ResponseWriter, r *http.Request) {
	// show form for url submission
}

func handleAddURL(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := r.FormValue("url")
		desc := r.FormValue("description")
		timeDelay := r.FormValue("time_delay")

		timeDelayDur, err := time.ParseDuration(timeDelay)
		if err != nil {
			http.Error(w, "Invalid duration", http.StatusBadRequest)
			return
		}

		now := time.Now().UTC()
		showTime := now.Add(timeDelayDur)

		// save values to postgres db
		// convert time delay into a UTC time when it should appear in the feed
	}
}

func genRSS(w http.ResponseWriter, r *http.Request) {
	// generate the RSS feed upon request
	// rip through database in descending time order and generate the rss feed

	// figure out how to handle created/updated time for the feed itself
}
