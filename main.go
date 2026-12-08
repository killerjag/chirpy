package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.ServeMux{}

	prefix := http.StripPrefix("/app", http.FileServer(http.Dir(".")))

	mux.Handle("/app/", prefix)
	mux.Handle("/app/assets/logo.png", http.FileServer(http.Dir("assets/logo.png")))
	mux.HandleFunc("/healthz", Healthz)

	srv := http.Server{
		Addr:    ":8080",
		Handler: &mux,
	}

	log.Fatal(srv.ListenAndServe())
}

func Healthz(w http.ResponseWriter, req *http.Request) {
	body := "OK"
	w.WriteHeader(200)
	w.Write([]byte(body))
}
