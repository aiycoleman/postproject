// filename: routes.go
// Description: Maps specific URL paths to their corresponding handler functions

package main

import (
	"net/http"
)

func (app *application) routes() http.Handler {
	// Create a new ServeMux (multiplexer) to manage request routing.
	mux := http.NewServeMux()

	// File server for serving static files (CSS, JS, images)
	fileServer := http.FileServer(http.Dir("./ui/static/"))

	// Serve static files from the "/static" path.
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	// Route for the all pages, mapping the root URL to the their respective handler.
	mux.HandleFunc("GET /{$}", app.home)

	//mux.HandleFunc("GET /register", app.registerForm)
	//mux.HandleFunc("POST /register", app.createRegister)

	mux.HandleFunc("GET /venue/{id}/edit", app.showUpdateVenueForm)
	mux.HandleFunc("POST /venue/{id}/edit", app.updateVenue)
	mux.HandleFunc("GET /venuesuccess/update", app.venueSuccessUpdate)
	mux.HandleFunc("POST /venue/{id}/delete", app.deleteVenue)
	mux.HandleFunc("GET /venuesuccess/delete", app.venueSuccessDelete)

	mux.HandleFunc("POST /reservation/{id}/create", app.createReservation)
	mux.HandleFunc("GET /reservation/success", app.successfulReservation)

	mux.HandleFunc("GET /reservations", app.showAllReservations)
	mux.HandleFunc("GET /reservations/cancelled", app.showCancelledReservations)

	mux.HandleFunc("GET /reservations/update/{id}", app.showUpdateReservationForm)
	mux.HandleFunc("POST /reservations/update/{id}", app.updateReservation)
	mux.HandleFunc("GET /reservation/update/success", app.successfulReservationUpdate)

	mux.HandleFunc("POST /reservations/cancel/{id}", app.cancelReservation)

	mux.HandleFunc("POST /venue/{id}/review", app.submitReview)
	// http.HandleFunc("POST /venue/{id}/review", app.submitReview)
	// show reviewsbased on id

	// Wrap the router with a logging middleware to track requests.
	return app.loggingMiddleware(mux)
}
