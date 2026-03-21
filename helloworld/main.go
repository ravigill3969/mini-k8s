package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// ticker := time.NewTicker(5 * time.Second)
	// defer ticker.Stop()

	// for _ = range ticker.C {
	// 	fmt.Println("hello world")
	// }

	mux := http.NewServeMux()

	mux.HandleFunc("/", res)

	fmt.Println("listening")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalln("Error: Starting server :: ", err)
	}
}

func res(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello world"))
}
