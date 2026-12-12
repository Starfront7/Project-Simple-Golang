
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"

	"github.com/gorilla/mux"
)

type Movie struct {
	ID       string    `json:"id"`
	Isbn     string    `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
}

var movies []Movie

// GET semua movie
func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)
}

// DELETE movie
func deleteMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for index, item := range movies {
		if item.ID == params["id"] {
			movies = append(movies[:index], movies[index+1:]...)
			break
		}
	}

	json.NewEncoder(w).Encode(movies)
}

// GET satu movie
func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for _, item := range movies {
		if item.ID == params["id"] {
			json.NewEncoder(w).Encode(item)
			return
		}
	}

	http.NotFound(w, r)
}

// CREATE movie
func createMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var movie Movie

	err := json.NewDecoder(r.Body).Decode(&movie)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	movie.ID = fmt.Sprintf("%d", rand.Intn(100000000))
	movies = append(movies, movie)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(movie)
}

// UPDATE movie
func updateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for index, item := range movies {
		if item.ID == params["id"] {
			var movie Movie

			err := json.NewDecoder(r.Body).Decode(&movie)
			if err != nil {
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return
			}

			movie.ID = params["id"]
			movies[index] = movie

			json.NewEncoder(w).Encode(movie)
			return
		}
	}

	http.NotFound(w, r)
}

func main() {
	r := mux.NewRouter()

	movies = append(movies, Movie{
		ID:    "1",
		Isbn:  "9087",
		Title: "Laskar Pelangi",
		Director: &Director{
			Firstname: "Riri",
			Lastname:  "Riza",
		},
	})

	movies = append(movies, Movie{
		ID:    "2",
		Isbn:  "8746",
		Title: "Buya Hamka",
		Director: &Director{
			Firstname: "Fajar",
			Lastname:  "Bustomi",
		},
	})

	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movies", createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovie).Methods("DELETE")

	fmt.Println("Starting a server at port 8003")

	log.Fatal(http.ListenAndServe(":8003", r))
}

// Jadi ini tujuannya adalah untuk CRUD biasa namun dalam suatu server
// juga bisa untuk latihan command di server seperti curl dll.
//
// contohnya:
// curl http://172.21.16.1:8003/movies
// [{"id":"1","isbn":"9087","title":"Laskar Pelangi","director":{"firstname":"Riri","lastname":"Riza"}},{"id":"2","isbn":"8746","title":"Buya Hamka","director":{"firstname":"Fajar","lastname":"Bustomi"}}]
//
// dan ini adalah contoh untuk tambahin data:
// curl -X POST http://172.21.16.1:8003/movies -H "Content-Type: application/json" -d '{"isbn":"12345","title":"Habibie Ainun","director":{"firstname":"Hanung","lastname":"Bramantyo"}}'
// {"id":"9020314","isbn":"12345","title":"Habibie Ainun","director":{"firstname":"Hanung","lastname":"Bramantyo"}}
