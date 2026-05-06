package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"bee-happy/server/internal/sse"
	"bee-happy/server/internal/store"
	"bee-happy/server/internal/web"
)

func main() {
	dir := store.DataDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatal(err)
	}
	dbPath := filepath.Join(dir, "bee-delivery.db")
	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	hub := sse.NewHub()
	h, err := web.NewHandler(st, hub)
	if err != nil {
		log.Fatal(err)
	}

	addr := ":8080"
	if a := os.Getenv("BEE_ADDR"); a != "" {
		addr = a
	}
	localURL, bindURL := describeURLs(addr)
	log.Printf("Bee Delivery Day listening on %s (bind %s, data %s)", localURL, bindURL, dbPath)
	log.Fatal(http.ListenAndServe(addr, h.Routes()))
}

func describeURLs(addr string) (string, string) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://localhost:8080/", addr
	}
	if port == "" {
		port = "8080"
	}
	if host == "" {
		host = "0.0.0.0"
	}
	return "http://localhost:" + port + "/", "http://" + host + ":" + port + "/"
}
