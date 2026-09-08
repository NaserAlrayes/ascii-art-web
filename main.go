package main

import (
	"html/template"
	"log"
	"net/http"
)

var tmpl *template.Template

func main() {
	if err := loadBanners(); err != nil {
		log.Fatalf("startup: %v", err)
	}

	var err error
	tmpl, err = template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("parsing templates: %v", err)
	}

	http.HandleFunc("/", handleIndex) //
	http.HandleFunc("/ascii-art", handleAsciiArt)

	const addr = "127.0.0.1:8080"
	log.Printf("listening on http://localhost:8080")
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}