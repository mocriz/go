package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
)

type Response struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data,omitempty"`
}

func jsonResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, Response{
			Status: "ok",
			Data:   "service is running",
		})
	})

	http.HandleFunc("/time", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, Response{
			Status: "ok",
			Data:   time.Now().UTC().Format(time.RFC3339),
		})
	})

	http.HandleFunc("/uuid", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, Response{
			Status: "ok",
			Data:   uuid.NewString(),
		})
	})

	http.HandleFunc("/random", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, Response{
			Status: "ok",
			Data:   rand.Intn(100) + 1,
		})
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "healthy")
	})

	log.Printf("Running on port %s", port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
