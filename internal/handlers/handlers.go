package handlers

import (
	"groupie-tracker/internal/utils"
	"html/template"
	"net/http"
	"strconv"

	"groupie-tracker/internal/models"

)


// Template cache
var templates *template.Template

// SetTemplateCache receives the parsed templates from main
func SetTemplateCache(tmpl *template.Template) {
    templates = tmpl
}

// const baseURL = "https://groupietrackers.herokuapp.com/api"

type Artist struct {
	ID int
	Locations []string
	ConcertDates []string
	Relations map[string][]string
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		utils.ErrorHandler(w,r,http.StatusNotFound,"page not found")
		return
	}
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	artists, err := GetArtists()
	if err != nil {
		utils.ErrorHandler(w,r, http.StatusInternalServerError,"failed to get artists")
		return
	}
	
	err = templates.ExecuteTemplate(w, "index.html", artists)
	if err != nil {
        utils.ErrorHandler(w,r, http.StatusInternalServerError, "Failed to render template: "+err.Error())
        return
    }
}



func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/artist" {
		utils.ErrorHandler(w,r,http.StatusNotFound,"page not found")
		return
	}
	id := r.URL.Query().Get("id")
	artistID, err := strconv.Atoi(id)
	if err != nil || artistID < 1 {
		utils.ErrorHandler(w, r, http.StatusBadRequest, "invalid artist id")
		return
	}
	artists, err := GetArtists()
	if err != nil {
		utils.ErrorHandler(w,r, http.StatusInternalServerError,"failed to get artists")
		return
	}

	var artist models.FullArtistData
	found := false

	for _, a := range artists {
		if a.ID == artistID {
			artist = models.FullArtistData{
				Artist: a,
				Locations: a.Locations,
				Dates: a.ConcertDates,
				Relations: a.Relations,
			}
			found = true
			break
		}
	}
	if !found {
		utils.ErrorHandler(w, r, http.StatusNotFound, "Artist not found")
    	return
	}
	
	// Fetch additional data
    locations, err := FetchArtistLocations(artistID)
    if err != nil {
        // Log but continue with empty locations
        artist.Locations = []string{}
    } else {
        artist.Locations = locations
    }

    dates, err := FetchArtistDates(artistID)
    if err != nil {
        artist.ConcertDates = []string{}
    } else {
        artist.ConcertDates = dates
    }

    relations, err := FetchArtistRelations(artistID)
    if err != nil {
        artist.Relations = map[string][]string{}
    } else {
        artist.Relations = relations
    }

    // Use cached template
    err = templates.ExecuteTemplate(w, "artist.html", artist)
    if err != nil {
        utils.ErrorHandler(w, r, http.StatusInternalServerError,"Failed to render template: "+err.Error())
        return
    }
}
