package main

import (
	"bytes"
	"log"
	"net/http"
	"strings"

	"ascii-art-web/functions"
)

const maxInputLength = 50

type pageData struct {
	Text   string
	Banner string
	Result string
	Error  string
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}
	renderPage(w, http.StatusOK, pageData{Banner: "standard"})
}

func handleAsciiArt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "400 bad request: could not parse form", http.StatusBadRequest)
		return
	}

	text := strings.ReplaceAll(r.FormValue("text"), "\r\n", "\n")

	data := pageData{
		Text:   text,
		Banner: r.FormValue("banner"),
	}

	switch {
	case data.Text == "":
		data.Error = "Please enter some text."
		renderPage(w, http.StatusBadRequest, data)
		return
	case len(data.Text) > maxInputLength:
		data.Error = "Too many characters: maximum is 50."
		renderPage(w, http.StatusBadRequest, data)
		return
	}

	lines, ok := functions.Banners[data.Banner]
	if !ok {
		data.Error = "Unknown banner: " + data.Banner
		renderPage(w, http.StatusNotFound, data)
		return
	}

	out, err := functions.Render(data.Text, lines)
	if err != nil {
		if strings.Contains(err.Error(), "unsupported character") {
			data.Error = err.Error()
			renderPage(w, http.StatusBadRequest, data)
			return
		}
		data.Error = " 500 Internal error while rendering."
		renderPage(w, http.StatusInternalServerError, data)
		return
	}

	data.Result = out
	renderPage(w, http.StatusOK, data)
}

func renderPage(w http.ResponseWriter, status int, data pageData) {
	var buf bytes.Buffer

	if err := tmpl.Execute(&buf, data); err != nil { // render into memory
		log.Printf("template execute error: %v", err)
		http.Error(w, "500 internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w) // now send it 
}
