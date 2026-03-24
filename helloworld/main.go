package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	serverIndexNumber := os.Getenv("SERVERINDEXNUMBER")
	if port == "" {
		fmt.Println("Port is required")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", res)
	mux.HandleFunc("/special", specialRes)

	fmt.Printf("number "+serverIndexNumber+" Service starting on :%s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

func res(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello world"))
}

func specialRes(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello world"))
}
