package main

import (
	"log"
	"net/http"
	"os"
	"qotd/internal/db"
	"qotd/internal/qotd"
)

func main() {
	dbConn, err := db.Connect()

	if err != nil {
		log.Fatal(err)
	}

	service := qotd.New(dbConn)

	mux := http.NewServeMux()
	mux.Handle("/v1/qotd", qotd.Handler(service))
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
