package main

import (
	"fmt"
	"log"
	"net/http"

	"be/handler"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/API/upload", handler.UploadHandler).Methods("POST")
	r.HandleFunc("/API/download/{id}", handler.DownloadHandler).Methods("GET")

	fmt.Println("🚀 Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
