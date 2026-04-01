package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{"code": code, "error": msg})
}

func SearchGames(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		writeError(w, 400, "MISSING_PARAM", "El parámetro 'q' es requerido")
		return
	}

	rawgKey := os.Getenv("RAWG_API_KEY")
	if rawgKey == "" {
		writeError(w, 500, "CONFIG_ERROR", "RAWG API key no esta configurado")
		return
	}

	rawgBase := getEnv("RAWG_BASE", "https://api.rawg.io/api")
	apiURL := fmt.Sprintf("%s/games?key=%s&search=%s", rawgBase, rawgKey, url.QueryEscape(q))
	resp, err := http.Get(apiURL)
	if err != nil {
		writeError(w, 502, "RAWG_ERROR", "No se pudo conectar con RAWG")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		writeError(w, 502, "RAWG_ERROR", "RAWG devolvió un error")
		return
	}

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	writeJSON(w, 200, result)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func GetGameDetail(w http.ResponseWriter, r *http.Request) {
	rawgID := r.PathValue("rawg_id")
	rawgKey := os.Getenv("RAWG_API_KEY")
	if rawgKey == "" {
		writeError(w, 500, "CONFIG_ERROR", "RAWG API key no esta configurado")
		return
	}
	rawgBase := getEnv("RAWG_BASE", "https://api.rawg.io/api")
	apiURL := fmt.Sprintf("%s/games/%s?key=%s", rawgBase, rawgID, rawgKey)

	resp, err := http.Get(apiURL)
	if err != nil {
		writeError(w, 502, "RAWG_ERROR", "No se pudo conectar con RAWG")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		writeError(w, 404, "NOT_FOUND", "Juego no encontrado en RAWG")
		return
	}

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	writeJSON(w, 200, result)
}
