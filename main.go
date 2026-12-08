package main

import (
	"flag"
	"log"
	"net/http"
	"os"
)

func main() {
	port := flag.String("port", envOr("PORT", "8080"), "port to listen on")
	dir := flag.String("dir", envOr("STATIC_DIR", "./static"), "directory to serve files from")
	flag.Parse()

	if _, err := os.Stat(*dir); err != nil {
		log.Fatalf("static directory %q not accessible: %v", *dir, err)
	}

	http.Handle("/", logRequests(fileServer(http.Dir(*dir))))

	addr := ":" + *port
	log.Printf("serving %s on http://localhost%s", *dir, addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
