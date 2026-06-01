package main

import (
	"Library/internal/auth"
	"log/slog"
	"net/http"
	"os"
	"time"

	"Library/internal/config"
	"Library/internal/database"
	"Library/internal/handlers"
	"Library/internal/models"
	"Library/internal/mymiddleware"
	repository "Library/internal/repos"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg := config.Load()
	auth.InitJWT(cfg.JWTSecret)
	db, err := database.InitDB(cfg.DBPath)
	if err != nil {
		slog.Error("failed to init db", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	repo := repository.NewRepository(db)
	ensureAdmin(cfg, repo)
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Post("/auth/login", handlers.NewHandlers(repo).Login)
	r.Post("/users", handlers.NewHandlers(repo).RegisterUser)
	r.Group(func(r chi.Router) {
		r.Use(mymiddleware.Auth)
		r.Get("/books", handlers.NewHandlers(repo).ListBooks)
		r.Get("/books/{id}", handlers.NewHandlers(repo).GetBookByID)

		r.Group(func(r chi.Router) {
			r.Use(mymiddleware.AdminOnly)
			r.Post("/books", handlers.NewHandlers(repo).CreateBook)
			r.Put("/books/{id}", handlers.NewHandlers(repo).UpdateBook)
		})
		r.Get("/users/{id}/books", handlers.NewHandlers(repo).GetUserBooks)
		r.Group(func(r chi.Router) {
			r.Use(mymiddleware.AdminOnly)
			r.Post("/issues", handlers.NewHandlers(repo).IssueBook)
			r.Post("/returns", handlers.NewHandlers(repo).ReturnBook)
		})
	})
	slog.Info("starting server", "port", cfg.Port)
	if err := http.ListenAndServe(cfg.Port, r); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
func ensureAdmin(cfg *config.Config, repo *repository.Repository) {
	admin, err := repo.GetUserByEmail(cfg.AdminEmail)
	if err != nil {
		slog.Error("failed to check admin", "error", err)
		return
	}
	if admin != nil {
		slog.Info("admin already exists", "email", cfg.AdminEmail)
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPass), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("failed to hash admin password", "error", err)
		return
	}
	adminUser := models.User{
		ID:               uuid.New().String(),
		Name:             "Administrator",
		Email:            cfg.AdminEmail,
		RegistrationDate: time.Now(),
		PasswordHash:     string(hashed),
		Role:             "admin",
	}
	if err := repo.CreateUser(adminUser); err != nil {
		slog.Error("failed to create admin user", "error", err)
		return
	}
	slog.Info("created admin user", "email", cfg.AdminEmail)
}
