package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type Response struct {
	Quote string `json:"quote"`
}

func main() {
	req := map[string]string{"author": "Nietzsche"}
	b, _ := json.Marshal(req)

	resp, err := http.Post(
		"http://localhost:8080/v1/qotd",
		"application/json",
		bytes.NewBuffer(b),
	)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	var out Response
	json.NewDecoder(resp.Body).Decode(&out)
	fmt.Println(out.Quote)
}
