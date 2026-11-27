package api

import (
	"net/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"
)

type Server struct {
	db *gorm.DB
}

func NewRouter(db *gorm.DB) http.Handler{
	s := &Server{db: db}
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Get("/health",s.health)
	router.Get("/accounts",s.listAccounts)
	
	return router
}

