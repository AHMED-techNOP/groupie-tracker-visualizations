package groupie

import (
	"net/http"
	"text/template"
)

type ArtistsPageData struct {
	Artists []Artist
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		ServeErrorPage(w, r, 405)
		return
	}

	if r.URL.Path != "/" {
		ServeErrorPage(w, r, 404)
		return
	}

	artists, err := FetchArtists()
	if err != nil {
		ServeErrorPage(w, r, 500)
		return
	}

	// Prepare the data with only artist images for the home page
	data := ArtistsPageData{
		Artists: artists,
	}

	// Parse and execute the template for the homepage (artist images)
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}
}
