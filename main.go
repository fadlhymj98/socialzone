package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Social Zone running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
