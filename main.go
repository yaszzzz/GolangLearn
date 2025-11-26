package main

import (
	"cloudcomputing/handlers"
	"cloudcomputing/middleware"
	"cloudcomputing/store"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	st := store.NewStore()
	ah := handlers.NewAuthHandler(st)

	mux := http.NewServeMux()

	mux.HandleFunc("/register", ah.Register)
	mux.HandleFunc("/login", ah.Login)

	mux.Handle("/profile",
		middleware.AuthMiddleware(http.HandlerFunc(ah.Profile)),
	)

	adminHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("admin area"))
	})

	mux.Handle("/admin",
		middleware.AuthMiddleware(
			middleware.RequireRole("admin")(adminHandler),
		),
	)

	handler := middleware.Logging(mux)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("Server running on :%s\n", port)
	log.Fatal(srv.ListenAndServe())
}
