package main

import (
	"log"
	"net/http"
)

func main() {
	
// PrintRData()
	// AUDITOR NOTE:This handles the file that contains the html's and css files. Also, it has the img's and local fonts..
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.Handle("/templates/", http.StripPrefix("/templates/", http.FileServer(http.Dir("templates"))))

	http.HandleFunc("/", renderHomePage)
	http.HandleFunc("/artists", renderArtistsPage)
	http.HandleFunc("/artists/", renderArtistId)

	// log.Println("Server running at http://localhost:8082")
	log.Println("Server running at http://localhost:8080")
	// log.Fatal(http.ListenAndServe(":8082", nil))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
