// Package handler routing requests
package handler

import (
	"encoding/json"
	"net/http"
	"sync"

	"one-time-secret/internal/crypto"
)

var (
	mu sync.Mutex
	secrets = map[string]string{}
)

func GetSecret(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	mu.Lock()
	text, ok := secrets[id]
	if ok {
		delete(secrets, id)
	}
	mu.Unlock()

	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Write([]byte(text))
}

type createReq struct {
	Text string `json:"text"`
}

func CreateSecret(w http.ResponseWriter, r *http.Request) {
	var req createReq

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	id, err := crypto.GenerateID()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	mu.Lock()
	secrets[id] = req.Text
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}