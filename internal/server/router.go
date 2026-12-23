package server

import (
	"log/slog"
	cntrllrs "ms-auth/internal/http/controller"
	customMiddleware "ms-auth/internal/http/middleware"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// todo: разобраться с версией чи

func NewRouter(controllers *cntrllrs.Controllers, log *slog.Logger) http.Handler {

	rout := chi.NewRouter()

	rout.Use(middleware.RequestID)
	rout.Use(customMiddleware.Logger(log))
	rout.Use(customMiddleware.LoggerBody(log))
	rout.Use(middleware.Recoverer)

	rout.Route("/api", func(r chi.Router) {

		r.Route("/auth", func(r chi.Router) {

			r.Post("/signup", controllers.AuthControllers.SignUp)
			r.Post("/login", controllers.AuthControllers.Login)
			r.Post("/refresh", controllers.AuthControllers.Refresh)
			r.Post("/parse", controllers.AuthControllers.Parse)
		})

	})

	return rout
}
