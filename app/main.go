package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	log.Println("Hello, World!")
	log.Println(os.Getenv("SECRET"))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	log.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
