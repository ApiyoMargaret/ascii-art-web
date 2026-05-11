package handler

import (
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
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Validate banner selection
	if banner != "standard" && banner != "shadow" && banner != "thinkertoy" {
		http.Error(w, "Status Not Found", http.StatusNotFound)
		return
	}

	result, err := ascii.GenerateASCII(text, banner)
	if err != nil {
		if err.Error() == "banner not found" {
			http.Error(w, "400 Bad Request", http.StatusBadRequest)
		}
		return
	}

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