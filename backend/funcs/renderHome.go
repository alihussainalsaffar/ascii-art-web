package asciiart

import (
	"net/http"
	"html/template"
)

func renderHome(w http.ResponseWriter) {
	tmpl, err := template.ParseFiles("../../frontend/index.html")
	if err != nil {
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}
	tmpl.Execute(w, nil)
}