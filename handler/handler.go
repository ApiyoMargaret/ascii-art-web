package handler

import (
	"fmt"
	"net/http"
	"text/template"

	"ascii-art-web/ascii"
)

// Home handles the GET / route
func Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	renderTemplate(w, "index.html", nil)
}

// AsciiArt handles the POST /ascii-art route
func AsciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// text validation
	if text == "" {
		http.Error(w, "Bad Request: Text cannot be empty", http.StatusBadRequest)
		return
	}

	// 4. BANNER VALIDATION (Fixes "Invalid_banner" test)
	if banner != "standard" && banner != "shadow" && banner != "thinkertoy" {
		http.Error(w, "Bad Request: Invalid banner name", http.StatusBadRequest)
		return
	}

	// DEBUG: Check if form values are actually arriving
	fmt.Printf("Form Received - Text: %q, Banner: %q\n", text, banner)

	result, err := ascii.GenerateASCII(text, banner)
	if err != nil {
		fmt.Printf("Logic Error: %v\n", err) // Print the error to terminal
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	// DEBUG: Check if the ASCII was actually generated
	fmt.Printf("Generated Result Length: %d characters\n", len(result))

	renderTemplate(w, "index.html", result)
}

func renderTemplate(w http.ResponseWriter, tmplName string, data interface{}) {
	tmpl, err := template.ParseFiles("templates/" + tmplName)
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	// 'data' here is your 'result' string.
	// The template uses {{.}} to access this string.
	err = tmpl.Execute(w, data)
	if err != nil {
		fmt.Println("Template Execution Error:", err)
	}
}
