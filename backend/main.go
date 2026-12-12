package main

import (
	"encoding/json"
	"net/http"
)

type Track struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Artist  string `json:"artist"`
	Preview string `json:"preview_url"`
}

func main() {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "module": "monolith-core"})
	})

	// Catalog & Preview Feed Mock (MVP Pillar)
	mux.HandleFunc("/api/v1/feed", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		tracks := []Track{
			{"tr_01", "Ngolo ya Angola", "Artista Exemplo", "https://r2.soundmusic.ao/previews/tr_01.mp3"},
		}
		json.NewEncoder(w).Encode(tracks)
	})

	// Quero o lançamento (Launch Interest Metric)
	mux.HandleFunc("/api/v1/launch-interest", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"success": true, "message": "Interesse registado com sucesso"})
	})

	http.ListenAndServe(":8080", mux)
}
