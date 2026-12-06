// Package v1
package v1

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/fitrkr/atlas/internal/api/web/v1/handlers"
)

func RegisterRoutes(registry *handlers.Registry) http.Handler {
	r := chi.NewRouter()

	routes := map[string]http.Handler{
		"/view":     SetupViewRoutes(registry),
		"/exercise": SetupExerciseRoutes(registry),
		"/muscle":   SetupMuscleRoutes(registry),
	}

	// Mount the versioned routes
	for path, handler := range routes {
		r.Mount(path, handler)
	}

	return r
}

func SetupMuscleRoutes(h *handlers.Registry) http.Handler {
	r := chi.NewRouter()

	r.Get("/", h.GetAllMuscles)
	r.Get("/{id}", h.GetMuscleByID)
	r.Get("/group/{type}", h.GetMusclesByGroupType)

	r.Post("/", h.CreateMuscle)
	r.Put("/", h.UpdateMuscle)
	r.Delete("/{id}", h.DeleteMuscle)

	return r
}

func SetupViewRoutes(h *handlers.Registry) http.Handler {
	r := chi.NewRouter()

	r.Get("/", h.GetAllView)
	r.Get("/{id}", h.GetViewByID)

	return r
}

func SetupExerciseRoutes(h *handlers.Registry) http.Handler {
	r := chi.NewRouter()

	r.Get("/{id}", h.GetExerciseByID)
	r.Get("/name/{name}", h.GetExerciseByName)

	r.Post("/", h.CreateExercise)
	r.Put("/", h.UpdateExercise)
	r.Delete("/{id}", h.DeleteExercise)

	return r
}
