package main

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"

	"pw2/handlers"
)

//go:embed templates/calculator.html
var calculatorHTML []byte

//go:embed all:static
var staticFS embed.FS

func main() {
	tmpl := template.Must(template.New("calculator").Parse(string(calculatorHTML)))

	// Static files: strip "static" prefix so /static/pw2/css/style.css works
	staticRoot, _ := fs.Sub(staticFS, "static")
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticRoot))))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "calculator", nil); err != nil {
			log.Printf("template error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	})
	http.HandleFunc("/submit", handlers.SubmitHandler)

	log.Println("Server listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
