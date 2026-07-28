package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8089"
	}

	exe, err := os.Executable()
	if err != nil {
		log.Fatalf("cannot determine executable path: %v", err)
	}
	staticDir := filepath.Join(filepath.Dir(exe), "static")

	fs := http.FileServer(http.Dir(staticDir))
	http.Handle("/", http.StripPrefix("/", fs))

	log.Printf("PCH01 Operator Dashboard serving %s on :%s", staticDir, port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
