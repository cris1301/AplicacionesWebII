package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"proyecto_awii/internal/handlers"
)

func main() {
	r := chi.NewRouter()
	r.Route("/api/v1/turnos", func(r chi.Router) {

		r.Get("/", handlers.GetTurnos)

		r.Get("/{id}", handlers.GetTurno)

		r.Post("/", handlers.CreateTurno)

		r.Put("/{id}", handlers.UpdateTurno)

		r.Delete("/{id}", handlers.DeleteTurno)
	})

	r.Route("/api/v1/servicios", func(r chi.Router) {
		// Add servicios handlers here when available
	})

	http.ListenAndServe(":8080", r)
}
