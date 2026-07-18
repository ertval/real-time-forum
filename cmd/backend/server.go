// cmd/backend/server.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"forum/internal/db"
	"forum/internal/env"
	"forum/internal/router"
	"forum/internal/ws"
)

const addr = ":8080"

func Start() {
	/* ----------------------------
	   Load environment variables
	-----------------------------*/
	env.LoadEnv(".env")

	/* ------------------------------------
	   Resolve DB path (local & Docker)
	-------------------------------------*/
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/forum.db"
	}

	/* ----------------------------
	   Initialize database
	-----------------------------*/
	database, err := db.InitDB(dbPath)
	if err != nil {
		log.Fatal("DATABASE INIT ERROR:", err)
	}
	defer database.Close()

	log.Println("Database initialized at", dbPath)

	/* ----------------------------
	   Background session cleanup
	-----------------------------*/
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			if err := db.CleanupSessions(context.Background(), database); err != nil {
				log.Println("Session cleanup error:", err)
			}
		}
	}()

	/* ----------------------------
	   WebSocket Hub
	-----------------------------*/
	hub := ws.NewHub()

	/* ----------------------------
	   HTTP server
	-----------------------------*/
	handler := router.NewRouter(database, hub)

	log.Println("Server running on http://localhost" + addr)

	srv := newServer(addr, handler)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("SERVER ERROR:", err)
	}
}

// newServer builds an *http.Server with bounds on read/write/idle durations
// to mitigate Slowloris-style connection exhaustion (issue #56).
func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}
