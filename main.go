package main

import (
	"html/template"
	"log"
	"net/http"

	"ascii-art-web/functions"
)

var tmpl *template.Template

func main() {
	if err := functions.LoadBanners(); err != nil {
		log.Fatalf("startup: %v", err)
	}

	var err error
	tmpl, err = template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("parsing templates: %v", err)
	}

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/ascii-art", handleAsciiArt)
	http.Handle("/style/", http.StripPrefix("/style/", http.FileServer(http.Dir("style"))))

	const addr = "127.0.0.1:8080"
	log.Print("listening on http://localhost:8080")
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
