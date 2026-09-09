package main

import (
	"bytes"
	"log"
	"net/http"
	"strings"

	"ascii-art-web/functions"
)

// maxInputLength mirrors the CLI version's limit: 50 characters of input.
const maxInputLength = 50

// pageData is everything the template needs to render the page, whether
// it's the empty initial GET / or the result of a POST /ascii-art.
type pageData struct {
	Text   string // the text the user typed, echoed back into the input
	Banner string // the banner currently selected, echoed back into the radios
	Result string // the rendered ASCII art, empty until a successful POST
	Error  string // a user-facing error message, empty when there is none
}

func recoverMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic recovered: %v", rec)
				http.Error(w, "500 internal server error", http.StatusInternalServerError)
			}
		}()
		next(w, r)
	}
}

// handleIndex serves the main page. Go's router sends every unmatched
// path to "/", so paths other than the exact root are reported as 404.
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

// handleAsciiArt validates the submitted text and banner, renders the art,
// and re-displays the home page with the result (or an error) filled in.
func handleAsciiArt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "400 bad request: could not parse form", http.StatusBadRequest)
		return
	}

	// Browsers submit <textarea> line breaks as "\r\n", not a bare "\n".
	// Normalise here so a real newline is treated as a single line break
	// instead of leaving a stray '\r' that has no art.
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
		// The only error render/artLine can return is an out-of-range
		// character, which is a bad request, not a server failure.
		if strings.Contains(err.Error(), "unsupported character") {
			data.Error = err.Error()
			renderPage(w, http.StatusBadRequest, data)
			return
		}
		data.Error = "Internal error while rendering."
		renderPage(w, http.StatusInternalServerError, data)
		return
	}

	data.Result = out
	renderPage(w, http.StatusOK, data)
}

// renderPage writes the status code and executes the template. Errors here
// are the template failing after headers are already sent, so they can only
// be logged, not turned into a different HTTP response.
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
