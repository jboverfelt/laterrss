package main

import (
	"crypto/md5"
	"embed"
	"encoding/xml"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/BurntSushi/migration"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gofrs/uuid/v5"
	"github.com/gorilla/feeds"
	"github.com/jmoiron/sqlx"

	_ "github.com/lib/pq"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

//go:embed public
var public embed.FS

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

	assets, err := fs.Sub(public, "public")
	check(err)

	homeTmpl := template.Must(template.ParseFS(assets, "*.tmpl"))

	mux := chi.NewMux()
	mux.Group(func(pub chi.Router) {
		pub.Use(middleware.Throttle(25))

		pub.Method(http.MethodGet, "/feed", genRSS(db))
		pub.Method(http.MethodGet, "/public/*", http.StripPrefix("/public/", http.FileServer(http.FS(assets))))
	})

	mux.Group(func(authed chi.Router) {
		authed.Use(middleware.BasicAuth("Restricted", creds))

		authed.Method(http.MethodGet, "/", home(homeTmpl))
		authed.Method(http.MethodPost, "/", handleAddURL(db))
	})

	log.Printf("Listening on %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func home(tmpl *template.Template) http.Handler {
	return NewHandler(func(w http.ResponseWriter, r *http.Request) error {
		err := tmpl.ExecuteTemplate(w, "home", nil)
		if err != nil {
			msg := fmt.Sprintf("error rendering home template: %v", err)
			return StatusError{message: msg, code: http.StatusInternalServerError}
		}

		return nil
	})
}

func handleAddURL(db *sqlx.DB) http.Handler {
	return NewHandler(func(w http.ResponseWriter, r *http.Request) error {
		id := uuid.Must(uuid.NewV4())
		u := r.FormValue("url")
		desc := r.FormValue("description")
		timeDelay := r.FormValue("time_delay")

		timeDelayDur, err := time.ParseDuration(timeDelay)
		if err != nil {
			return StatusError{
				message: fmt.Sprintf("Invalid duration: %v", timeDelay),
				code:    http.StatusBadRequest,
			}
		}

		showTime := time.Now().Add(timeDelayDur)

		row := entry{
			ID:          id,
			URL:         u,
			Description: desc,
			ShowTime:    showTime,
		}

		err = InsertEntry(db, row)
		if err != nil {
			return StatusError{
				message: fmt.Sprintf("Database error %v", err),
				code:    http.StatusInternalServerError,
			}
		}

		http.Redirect(w, r, "/", http.StatusFound)

		return nil
	})
}

func genRSS(db *sqlx.DB) http.Handler {
	author := &feeds.Author{Name: "Justin Overfelt"}

	return NewHandler(func(w http.ResponseWriter, r *http.Request) error {
		self, err := url.JoinPath("https://"+r.Host, r.URL.String())
		if err != nil {
			return StatusError{
				message: fmt.Sprintf("Feed generation error: %v", err),
				code:    http.StatusInternalServerError,
			}
		}

		lastUpdated, err := GetLastUpdated(db)
		if err != nil {
			return StatusError{
				message: fmt.Sprintf("Database error: %v", err),
				code:    http.StatusInternalServerError,
			}
		}

		curEtag := fmt.Sprintf(`"%x"`, md5.Sum([]byte(lastUpdated.String())))
		if r.Header.Get("If-None-Match") == curEtag {
			w.Header().Set("Etag", curEtag)
			w.WriteHeader(http.StatusNotModified)
			return nil
		}
		w.Header().Set("Etag", curEtag)

		entries, err := GetFeedEntries(db)
		if err != nil {
			return StatusError{
				message: fmt.Sprintf("Database error: %v", err),
				code:    http.StatusInternalServerError,
			}
		}

		feed := feeds.Feed{
			Title:       "LaterRSS",
			Author:      author,
			Link:        &feeds.Link{Href: self, Rel: "self"},
			Description: "Links to read later",
			Updated:     lastUpdated,
		}

		addEntriesToFeed(entries, &feed, author)

		return writeFeed(w, feed)
	})
}

func addEntriesToFeed(entries []entry, feed *feeds.Feed, author *feeds.Author) {
	for _, entry := range entries {
		feed.Add(&feeds.Item{
			Title:       "LaterRSS Link",
			Link:        &feeds.Link{Href: entry.URL},
			Author:      author,
			Description: entry.Description,
			Created:     entry.ShowTime,
			Id:          fmt.Sprintf("urn:uuid:%s", entry.ID.String()),
		})
	}
}

func writeFeed(w io.Writer, feed feeds.Feed) error {
	_, err := fmt.Fprint(w, xml.Header)
	if err != nil {
		return StatusError{
			message: fmt.Sprintf("Feed write error: %v", err),
			code:    http.StatusInternalServerError,
		}
	}

	_, err = fmt.Fprintln(w, `<?xml-stylesheet href="/public/xsl/feed.xsl" type="text/xsl"?>`)
	if err != nil {
		return StatusError{
			message: fmt.Sprintf("Feed write error: %v", err),
			code:    http.StatusInternalServerError,
		}
	}

	atomFeed := &feeds.Atom{Feed: &feed}
	err = xml.NewEncoder(w).Encode(atomFeed.FeedXml())
	if err != nil {
		return StatusError{
			message: fmt.Sprintf("Feed write error: %v", err),
			code:    http.StatusInternalServerError,
		}
	}

	return nil
}
