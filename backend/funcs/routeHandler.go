package asciiart

import "net/http"

func RouteHandler(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/":
		renderHome(w)
	case "/ascii-art-web":
		asciiArtHandler(w, r)
	default:
		http.NotFound(w, r)
	}
}