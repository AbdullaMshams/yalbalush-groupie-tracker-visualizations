package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Function to fetch Artist data from the API
func ApiArtists() (Response, error) {
	res, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var response Response
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func FetchRelationsData(url string) (Relation, error) {
	res, err := http.Get(url)
	if err != nil {
		return Relation{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Relation{}, err
	}

	var relation Relation
	err = json.Unmarshal(body, &relation)
	if err != nil {
		return Relation{}, err
	}

	return relation, nil
}


// a function to retrieve the Artist's ID
func getArtistID(id int) (Artist, error) {
	artists, err := ApiArtists()
	if err != nil {
		return Artist{}, err
	}

	for _, artist := range artists {
		if artist.ID == id {
			return artist, nil
		}
	}

	return Artist{}, fmt.Errorf("artist not found")
}


