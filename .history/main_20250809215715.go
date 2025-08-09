package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)
type Movie struct {
	ID string `json:"id"`
	Isbn string `json:"isbn"`
	Title string `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	FirstName string `json:"firstname"`
	LastName string `json:"lastname"`
}
var movies []Movie


func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)

}
func deleteMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
for i, item := range movies {
    if item.ID == params["id"] {
        movies = append(movies[:i], movies[i+1:]...)
        w.WriteHeader(http.StatusNoContent)
        return
    }
}
http.Error(w, `{"error":"Movie not found"}`, http.StatusNotFound)
}
func getMovie(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    params := mux.Vars(r)
    for _, item := range movies {
        if item.ID == params["id"] {
            json.NewEncoder(w).Encode(item)
            return
        }
    }
    // If no movie found
    http.Error(w, `{"error": "Movie not found"}`, http.StatusNotFound)
}
func createMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type") = "application/json"
	var movie Movie
	_ = json.NewDecoder(r.body).Decode(&movie)
  	movie.ID = strconv.Itoa(rand.Intn(1000000))
	movies = append(movies, movie)
	json.NewEncoder(w).Encode(movie)
}
func updateMovie(w http.Response, r *http.Request) {
	w.Header().Set("Content-Type") = "application/json"
	params := mux.Vars(r)
	for _, item := range movies {
		if item.ID == params["id"] {
			var movie Movie
			_ = json.NewEncoder(r.Body).Decode(&movie)
			json.NewEncoder(w).Encode(movie)
			return
		}
	}
}
}

func main() {
	r := mux.NewRouter()
	movies = append(movies, movies{ID: "1", Isbn: "438227", Title: "Movie One", Director: &Director{FirstName: "Tobey", LastName: "ITTHIPHONH"}})
	movies = append(movies, movies{ID: "2" ,Isbn: "438228", Title: "Movies Two", Director: &Director{FirstName: "Mod", LastName: "Chanmaha"}})

	r.HandleFunc("/movies", getMovies). Methods(("GET"))
	r.HandleFunc(("/movies/{id}"), getMovie). Methods("GET")
	r.HandleFunc("/movies", creteMovie).Methods("POST")
	r.HandleFunc("movies/{id}", updateMovie).Method("PUT")
	r.HandleFunc("/movies/{id}", deleteMovie).Method("DELETE")

	fmt.Printf("Starting at port 8000\n")
	log.Fatal(http.ListenAndServe(":8000:8000", r))
}