package main

import (
	"encoding/json"
	"log"
	"net/http"

	"catalogserver/batch"
	"catalogserver/catalog"
)

type server struct {
	books *catalog.Catalog
	batch []batch.Book
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok"))
}

func (s *server) listBooks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.books.All())
}

func newMux(s *server) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /books", s.listBooks)
	return mux
}

func main() {
	s := &server{
		books: catalog.New(),
		batch: batch.Generate(1000),
	}

	for _, book := range []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
	} {
		if err := s.books.Add(book); err != nil {
			log.Fatal(err)
		}
	}

	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", newMux(s)))
}
