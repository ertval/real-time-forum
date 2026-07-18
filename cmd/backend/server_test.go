package main

import (
	"net/http"
	"testing"
)

func TestNewServer_HasTimeouts(t *testing.T) {
	srv := newServer(":8080", http.NewServeMux())
	if srv.ReadTimeout <= 0 {
		t.Error("ReadTimeout must be > 0 to mitigate Slowloris")
	}
	if srv.WriteTimeout <= 0 {
		t.Error("WriteTimeout must be > 0")
	}
	if srv.IdleTimeout <= 0 {
		t.Error("IdleTimeout must be > 0")
	}
}
