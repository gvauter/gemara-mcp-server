package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/gvauter/gemara-mcp-server/pkg/mcp"
)

func main() {
	addr := flag.String("addr", ":8090", "listen address for SSE transport")
	backend := flag.String("backend", "", "HTTP backend base URL (defaults to GEMARA_HTTP_BACKEND_URL or http://localhost:8080)")
	flag.Parse()

	if *backend == "" {
		*backend = os.Getenv("GEMARA_HTTP_BACKEND_URL")
		if *backend == "" {
			*backend = "http://localhost:8080"
		}
	}

	s := mcp.NewServer(*backend)
	mux := http.NewServeMux()
	mux.HandleFunc("/sse", s.HandleSSE)
	mux.HandleFunc("/message", s.HandleMessage)

	log.Printf("gemara-mcp (SSE) listening on %s (backend %s)", *addr, *backend)
	log.Fatal(http.ListenAndServe(*addr, mux))
}


