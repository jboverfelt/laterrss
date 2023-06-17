package main

import (
	"crypto/md5"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type StatusError struct {
	message string
	code    int
}

func (se StatusError) Error() string {
	return se.message
}

type Handler struct {
	h func(w http.ResponseWriter, r *http.Request) error
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := h.h(w, r)
	if err != nil {
		var statusErr StatusError
		if errors.As(err, &statusErr) {
			http.Error(w, statusErr.Error(), statusErr.code)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func NewHandler(h func(w http.ResponseWriter, r *http.Request) error) *Handler {
	return &Handler{h: h}
}

func etagMatch(r *http.Request, updated time.Time) (string, bool) {
	sentEtag := r.Header.Get("If-None-Match")
	curEtag := fmt.Sprintf(`"%x"`, md5.Sum([]byte(updated.String())))

	if sentEtag == curEtag {
		return "", true
	}

	return curEtag, false
}
