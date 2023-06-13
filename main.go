package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/BurntSushi/migration"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gorilla/feeds"
	"github.com/jmoiron/sqlx"

	_ "github.com/lib/pq"
)

const homeTmplStr = `
	<!DOCTYPE html>
	<html>
		<head>
			<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/picnic">
			<style>
				form {
					padding: 10em;
				}

				input {
					margin-bottom: 5px;
				}
			</style>
		</head>
		<body>
			<form method="POST" action="/" class="flex center">
				<input type="text" name="url" placeholder="url"></input>					
				<input type="text" name="description" placeholder="description"></input>
				<input type="text" name="time_delay" placeholder="time delay"></input>
				<input type="submit" class="button" value="Submit"></input>
			</form>
		</body>
	</html>
`

type entry struct {
	URL         string    `db:"url"`
	Description string    `db:"description"`
	ShowTime    time.Time `db:"show_time"`
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")

	migrated, err := migration.Open("postgres", dbURL, migrations())
	check(err)

	db := sqlx.NewDb(migrated, "postgres")
	check(err)

	user := os.Getenv("LATERRSS_USER")
	password := os.Getenv("LATERRSS_PASSWORD")
	creds := make(map[string]string)
	creds[user] = password

	homeTmpl := template.Must(template.New("home").Parse(homeTmplStr))

	mux := chi.NewMux()
	mux.Group(func(pub chi.Router) {
		pub.Use(middleware.Throttle(25))

		pub.Get("/feed", genRSS(db))
	})

	mux.Group(func(authed chi.Router) {
		authed.Use(middleware.BasicAuth("Restricted", creds))

		authed.Get("/", home(homeTmpl))
		authed.Post("/", handleAddURL(db))
	})

	log.Printf("Listening on %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func home(tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := tmpl.Execute(w, nil)
		if err != nil {
			log.Printf("error rendering home template: %v", err)
		}
	}
}

func handleAddURL(db *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tx := db.MustBegin()

		u := r.FormValue("url")
		desc := r.FormValue("description")
		timeDelay := r.FormValue("time_delay")

		timeDelayDur, err := time.ParseDuration(timeDelay)
		if err != nil {
			_ = tx.Rollback()
			http.Error(w, "Invalid duration", http.StatusBadRequest)
			return
		}

		showTime := time.Now().Add(timeDelayDur)

		row := entry{
			URL:         u,
			Description: desc,
			ShowTime:    showTime,
		}
		// save values to postgres db
		// convert time delay into a UTC time when it should appear in the feed

		_, err = tx.NamedExec("INSERT INTO entries (url, description, show_time) VALUES (:url, :description, :show_time)", &row)
		if err != nil {
			err = tx.Rollback()
			http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
			return
		}

		err = tx.Commit()
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to add url: %v", err), http.StatusInternalServerError)
		}

		http.Redirect(w, r, "/", http.StatusFound)
	}
}

func migrations() []migration.Migrator {
	return []migration.Migrator{createEntries}
}

func createEntries(tx migration.LimitedTx) error {
	_, err := tx.Exec("CREATE TABLE entries (url text, description text, show_time timestamp)")
	return err
}

func genRSS(db *sqlx.DB) http.HandlerFunc {
	author := &feeds.Author{Name: "Justin Overfelt"}

	return func(w http.ResponseWriter, r *http.Request) {
		self, err := url.JoinPath("https://"+r.Host, r.URL.String())
		if err != nil {
			http.Error(w, fmt.Sprintf("Feed generation error: %v", err), http.StatusInternalServerError)
			return
		}
		// generate the RSS feed upon request
		feed := feeds.Feed{
			Title:       "LaterRSS",
			Author:      author,
			Link:        &feeds.Link{Href: self, Rel: "self"},
			Description: "Links to read later",
		}

		// rip through database in descending time order and generate the rss feed
		var entries []entry
		err = db.Select(&entries, "SELECT * FROM entries WHERE show_time < now() ORDER BY show_time DESC")
		if err != nil {
			http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
			return
		}

		if len(entries) > 0 {
			feed.Updated = entries[0].ShowTime
			for _, entry := range entries {
				feed.Add(&feeds.Item{
					Title:       "LaterRSS Link",
					Link:        &feeds.Link{Href: entry.URL},
					Author:      author,
					Description: entry.Description,
					Created:     entry.ShowTime,
					Id:          entry.URL,
				})
			}
		}

		err = feed.WriteAtom(w)
		if err != nil {
			http.Error(w, fmt.Sprintf("Feed write error: %v", err), http.StatusInternalServerError)
			return
		}
	}
}
