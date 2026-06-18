package routes

import (
	"github.com/emarkees/internal/handlers"
	"github.com/go-chi/chi/v5"
)


func Routers()  *chi.Mux{
	r := chi.NewMux()

	r.Get("/", handlers.Home)

	return r
}