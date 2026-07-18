// cmd/frontend/main.go
package main

import (
	"forum/cmd/frontend/config"
	"log"
)

func main() {

	if err := config.ValidateFrontendStartup(); err != nil {
		log.Fatal(err)
	}

	mux := NewMux()

	log.Println("Frontend running at http://localhost:3000")
	srv := newServer(":3000", withSecurityHeaders(mux))
	log.Fatal(srv.ListenAndServe())
}
