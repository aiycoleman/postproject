// Filename: main.go

package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

// Handlers for each page
func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/home.tmpl")
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return

	}
	data := map[string]string{
		"Title":   "Aiyesha | Coleman",
		"Heading": "My Blog",
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
func week1Handler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./templates/week1.html")
}
func week2Handler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./templates/week2.html")
}
func week3Handler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./templates/week3.html")
}
func week4Handler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./templates/week4.html")
}
func week5Handler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./templates/week5.html")
}

// Global Middleware that logs each request
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			log.Printf("Method: %s | URL: %s | Time: %s",
				r.Method, r.URL.Path, start.Format(time.RFC3339))
			next.ServeHTTP(w, r)
		})
}

func main() {
	mux := http.NewServeMux()

	// Serve the static files
	fileServer := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	// Register the handlers
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/week1", week1Handler)
	mux.HandleFunc("/week2", week2Handler)
	mux.HandleFunc("/week3", week3Handler)
	mux.HandleFunc("/week4", week4Handler)
	mux.HandleFunc("/week5", week5Handler)

	// Start listening for requests
	log.Println("Starting server on :4000")
	err := http.ListenAndServe(":4000", loggingMiddleware(mux))

	// Log error message if server quits unexpectedly
	if err != nil {
		log.Fatal(err)
	}
}
