package qotd

import (
	"encoding/json"
	"net/http"
)

func Handler(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req GetReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		quote, err := svc.GetQuote(r.Context(), req.Author)
		if err != nil {
			json.NewEncoder(w).Encode(GetResp{Error: "quote not found"})
			return
		}

		json.NewEncoder(w).Encode(GetResp{Quote: quote})
	}
}
