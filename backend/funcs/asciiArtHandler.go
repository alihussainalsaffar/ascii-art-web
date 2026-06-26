package asciiart

import (
	"html/template"
	"net/http"
	"strings"
)

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	text = strings.ReplaceAll(text, "\r\n", `\n`)
	banner := r.FormValue("banner")

	if !(IsAscii(text)) {
		http.Error(w, "Error 400: Only ASCII characters 32 to 126 are allowed", http.StatusBadRequest)
		return
	}

	var bannerFile string
	switch banner {
	case "standard", "":
		bannerFile = "standard.txt"
	case "shadow":
		bannerFile = "shadow.txt"
	case "thinkertoy":
		bannerFile = "thinkertoy.txt"
	default:
		http.Error(w, "Invalid banner", http.StatusBadRequest)
		return
	}

	bannerData, err := ReadBannerFile(bannerFile)
	if err != nil {
		http.Error(w, "Banner not found", http.StatusNotFound)
		return
	}

	result := DrawStr(text, bannerData, bannerFile)

	tmpl, err := template.ParseFiles("../../frontend/index.html")
	if err != nil {
		http.Error(w, "Template rendering error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, struct{ Result string }{Result: result})
}
