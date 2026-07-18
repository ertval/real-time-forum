package middleware

import (
	"crypto/tls"
	"net/http"
	"testing"
)

func TestIsTLS_DirectTLS(t *testing.T) {
	r := &http.Request{TLS: &tls.ConnectionState{}}
	if !IsTLS(r) {
		t.Fatal("expected IsTLS=true for a request received over direct TLS")
	}
}

func TestIsTLS_ForwardedProto(t *testing.T) {
	r := &http.Request{Header: http.Header{"X-Forwarded-Proto": {"https"}}}
	if !IsTLS(r) {
		t.Fatal("expected IsTLS=true when X-Forwarded-Proto: https")
	}
}

func TestIsTLS_PlainHTTP(t *testing.T) {
	r := &http.Request{}
	if IsTLS(r) {
		t.Fatal("expected IsTLS=false for a plain HTTP request")
	}
}
