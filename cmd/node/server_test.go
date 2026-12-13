package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

// client-api AC-17 (e): the server of cmd/node comes from the constructor of
// the api package (A-03), and cmd/node has no other http.Server literal.
func TestHTTPServerBuilder(t *testing.T) {
	srv := newHTTPServer(nil)
	if srv.Handler == nil || srv.ReadHeaderTimeout != 5*time.Second || srv.ReadTimeout != 10*time.Second ||
		srv.WriteTimeout != 10*time.Second || srv.IdleTimeout != 60*time.Second || srv.MaxHeaderBytes != 8192 {
		t.Fatalf("server %+v does not have the A-03 limits", srv)
	}
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(src), "http.Server{"); n != 0 {
		t.Errorf("main.go has %d http.Server literals, want none (use api.NewServer)", n)
	}
	if !strings.Contains(string(src), "srv := newHTTPServer(rt)") {
		t.Error("main.go does not build its server with newHTTPServer")
	}
}
