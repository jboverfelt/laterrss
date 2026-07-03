package main

import (
	"errors"
	"net/http"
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
