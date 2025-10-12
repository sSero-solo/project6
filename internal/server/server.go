package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	logger *log.Logger
	server *http.Server
}

func New(logger *log.Logger) *Server {
	router := http.NewServeMux()

	// Регистрируем хендлеры с правильными именами функций
	router.HandleFunc("/", handlers.IndexHTML)
	router.HandleFunc("/upload", handlers.UploadFile)

	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		logger: logger,
		server: httpServer,
	}
}

func (s *Server) Start() error {
	s.logger.Printf("Сервер запущен на http://localhost%s", s.server.Addr)
	return s.server.ListenAndServe()
}
