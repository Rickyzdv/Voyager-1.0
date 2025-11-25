package http

import (
	"net/http"

	"backend/internal/http/handlers"
	"backend/internal/repository"
	"backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter() http.Handler {
	r := chi.NewRouter()

	r.Use(CORSMiddleware)
	r.Use(middleware.Logger)

	// ===== Health check =====
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// ✅ Servir archivos estáticos de /uploads
	fileServer := http.StripPrefix("/uploads/",
		http.FileServer(http.Dir("./uploads")),
	)
	r.Handle("/uploads/*", fileServer)

	// ✅ Servir ./images -> /images/...
	fsImages := http.FileServer(http.Dir("./images"))
	r.Handle("/images/*", http.StripPrefix("/images/", fsImages))

	// ===== Dependencias =====
	userRepo := repository.NewUserRepository()
	userService := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	placeRepo := repository.NewPlaceRepository()
	placeService := service.NewPlaceService(placeRepo)
	placeHandler := handlers.NewPlaceHandler(placeService)

	experienceRepo := repository.NewExperienceRepository()
	experienceService := service.NewExperienceService(experienceRepo)
	experienceHandler := handlers.NewExperienceHandler(experienceService)

	tripRepo := repository.NewTripRepository()
	tripService := service.NewTripService(tripRepo)
	tripHandler := handlers.NewTripHandler(tripService)

	commentRepo := repository.NewCommentRepository()
	commentService := service.NewCommentService(commentRepo)
	commentHandler := handlers.NewCommentHandler(commentService)

	favoriteRepo := repository.NewFavoriteRepository()
	favoriteService := service.NewFavoriteService(favoriteRepo)
	favoriteHandler := handlers.NewFavoriteHandler(favoriteService)

	// ----- Contact messages -----
	contactRepo := repository.NewContactMessageRepository()
	contactSvc := service.NewContactMessageService(contactRepo)
	contactHandler := handlers.NewContactMessageHandler(contactSvc)

	// ===== Auth handler =====
	authHandler := handlers.NewAuthHandler(userService)

	// ===== Rutas /api =====
	r.Route("/api", func(api chi.Router) {

		// === Users ===
		api.Route("/users", func(r chi.Router) {
			r.Post("/", userHandler.Register)                        // POST /api/users
			r.Get("/{id}", userHandler.GetByID)                      // GET /api/users/{id}
			r.Get("/{id}/favorites", favoriteHandler.ListByUser)     // GET /api/users/{id}/favorites
			r.Get("/{id}/experiences", experienceHandler.ListByUser) // GET /api/users/{id}/experiences
			r.Get("/{id}/trips", tripHandler.ListByUser)             // GET /api/users/{id}/trips
			// ya no tenemos /markers aquí
		})

		// === Places ===
		api.Route("/places", func(r chi.Router) {
			r.Get("/", placeHandler.List)        // GET /api/places
			r.Get("/{id}", placeHandler.GetByID) // GET /api/places/{id}
		})

		// Experiencias por lugar
		api.Get("/places/{placeID}/experiences", experienceHandler.ListByPlace)

		// === Experiences (público: GETs) ===
		api.Route("/experiences", func(r chi.Router) {
			r.Get("/", experienceHandler.List)                       // GET /api/experiences
			r.Get("/{id}", experienceHandler.GetByID)                // GET /api/experiences/{id}
			r.Get("/{id}/comments", commentHandler.ListByExperience) // GET /api/experiences/{id}/comments
		})

		// === Trips (público: GETs) ===
		api.Route("/trips", func(r chi.Router) {
			r.Get("/", tripHandler.List)        // GET /api/trips
			r.Get("/{id}", tripHandler.GetByID) // GET /api/trips/{id}
		})

		// ===== Auth =====
		api.Route("/auth", func(r chi.Router) {

			// --- rutas públicas ---
			r.Post("/login", authHandler.Login) // POST /api/auth/login

			// --- rutas protegidas (requieren JWT) ---
			r.Group(func(protected chi.Router) {
				protected.Use(AuthMiddleware)
				protected.Get("/me", authHandler.Me) // GET /api/auth/me
			})
		})

		// ===== Rutas protegidas generales (requieren JWT) =====
		api.Group(func(protected chi.Router) {
			protected.Use(AuthMiddleware)

			// FAVORITES
			protected.MethodFunc("GET", "/favorites", favoriteHandler.GetMine)
			protected.MethodFunc("POST", "/favorites", favoriteHandler.Create)
			protected.MethodFunc("DELETE", "/favorites/{id}", favoriteHandler.Delete)

			// COMMENTS
			protected.Post("/experiences/{id}/comments", commentHandler.CreateComment)

			// EXPERIENCES (crear/editar/borrar + imagen)
			protected.Post("/experiences", experienceHandler.Create)
			protected.Put("/experiences/{id}", experienceHandler.Update)
			protected.Delete("/experiences/{id}", experienceHandler.Delete)
			protected.Post("/experiences/{id}/image", experienceHandler.UploadImage)

			// TRIPS (crear/editar/borrar + imagen)
			protected.Post("/trips", tripHandler.Create)
			protected.Put("/trips/{id}", tripHandler.Update)
			protected.Delete("/trips/{id}", tripHandler.Delete)
			protected.Post("/trips/{id}/image", tripHandler.UploadImage)

			// PLACES: subir imagen
			protected.Post("/places/{id}/image", placeHandler.UploadImage)
		})

		// ===== Contact messages (público, sin login) =====
		api.Post("/contact-messages", contactHandler.Create)
	})

	return r
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
