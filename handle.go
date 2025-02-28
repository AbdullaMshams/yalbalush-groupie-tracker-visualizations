package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

var tmpl *template.Template

// a function to render the HomePage
func renderHomePage(w http.ResponseWriter, r *http.Request) {

	//AUDITOR NOTE: This checks if the request path is "/". If not, render 404 error page.
	if r.URL.Path != "/" {
		tmpl, err := template.ParseFiles("templates/error404.html")
		if err != nil {
			http.Error(w, "Error rendering 404 page", http.StatusNotFound) //error 404
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	//AUDITOR NOTE: This Fetchs data from the API
	artists, err := ApiArtists()
	if err != nil {
		tmpl, err := template.ParseFiles("templates/error500.html")
		if err != nil {
			http.Error(w, "Error rendering 500 page", http.StatusInternalServerError) //error 500
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	// Parse the HTML template
	tmpl, err := template.ParseFiles("templates/index.html", "templates/error404.html", "templates/error500.html", "templates/error400.html") // Use the static HTML file
	if err != nil {
		tmpl, err = template.ParseFiles("templates/error500.html")
		if err != nil {
			http.Error(w, "Error rendering 500 page", http.StatusInternalServerError) //error 500
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	// Execute the template with the data
	err = tmpl.Execute(w, artists) // Pass the entire list of artists or specific one
	if err != nil {
		tmpl, err = template.ParseFiles("templates/error500.html")
		if err != nil {
			http.Error(w, "Error rendering 500 page", http.StatusInternalServerError) //error 500
			return
		}
		tmpl.Execute(w, nil)
	}

}

func parseTemplates(files ...string) (*template.Template, error) {
	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		log.Printf("Error parsing template files %v: %v", files, err)
		return nil, err
	}
	return tmpl, nil
}

// a function to render the ArtistsPage
func renderArtistsPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/artists" {
		tmpl, err := template.ParseFiles("templates/error404.html")
		if err != nil {
			http.Error(w, "Error rendering 404 page", http.StatusNotFound) //error 404
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	artists, err := ApiArtists()
	if err != nil {
		tmpl, err := template.ParseFiles("templates/error500.html")
		if err != nil {
			http.Error(w, "Error rendering 500 page", http.StatusInternalServerError) //error 500
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	tmpl, err := parseTemplates("templates/artists.html", "templates/error404.html", "templates/error500.html", "templates/error400.html")
	if err != nil {
		tmpl, err = template.ParseFiles("templates/error500.html")
		if err != nil {
			http.Error(w, "Error rendering 500 page", http.StatusInternalServerError) //error 500
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	if err = tmpl.ExecuteTemplate(w, "artists.html", artists); err != nil {
		tmpl, err = template.ParseFiles("templates/error500.html")
		if err != nil {
			http.Error(w, "Error rendering 500 page", http.StatusInternalServerError) //error 500
			return
		}
		tmpl.Execute(w, nil)
	}
}

func join(slice []string, sep string) string {
	return strings.Join(slice, sep)
}

// a function to render the ArtistPage for a specific artist
func renderArtistId(w http.ResponseWriter, r *http.Request) {

	idStr := strings.TrimPrefix(r.URL.Path, "/artists/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		tmpl, err := template.ParseFiles("templates/error404.html")
		if err != nil {
			http.Error(w, "Error rendering 404 page", http.StatusNotFound) //error 404
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	artist, err := getArtistID(id)
	if err != nil {
		tmpl, err := template.ParseFiles("templates/error404.html")
		if err != nil {
			http.Error(w, "Error rendering 404 page", http.StatusNotFound) //error 400
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	if artist.Relations != "" {
		relationData, err := FetchRelationsData(artist.Relations)
		if err != nil {
			tmpl, err := template.ParseFiles("templates/error500.html")
			if err != nil {
				http.Error(w, "Error rendering 500 page", http.StatusInternalServerError) //error 500
				return
			}
			tmpl.Execute(w, nil)
			return
		}
		artist.RelationsData = relationData // Update artist to include relations data
	}

	funcMap := template.FuncMap{
		"join": join,
	}
	tmpl, err := template.New("artist.html").Funcs(funcMap).ParseFiles("templates/artist.html")
	if err != nil {
		tmpl, err = template.ParseFiles("templates/error500.html")
		if err != nil {
			http.Error(w, "Error rendering 500 page", http.StatusInternalServerError) //error 500
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	err = tmpl.Execute(w, artist)
	if err != nil {
		tmpl, err = template.ParseFiles("templates/error500.html")
		if err != nil {
			http.Error(w, "Error rendering 500 page", http.StatusInternalServerError) //error 500
			return
		}
		tmpl.Execute(w, nil)
		return
	}

}
