package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"game-vault/db"
	"game-vault/models"
	"game-vault/validators"
)

func GetLibrary(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	var rows *sql.Rows
	var err error

	if status != "" {
		rows, err = db.DB.Query(`SELECT id, rawg_id, title, genre, platform, cover_url,
            personal_note, personal_score, status, added_at FROM game_library WHERE status=$1`, status)
	} else {
		rows, err = db.DB.Query(`SELECT id, rawg_id, title, genre, platform, cover_url,
            personal_note, personal_score, status, added_at FROM game_library`)
	}

	if err != nil {
		log.Println(err)
		writeError(w, 500, "DB_ERROR", "Error interno del servidor")
		return
	}
	defer rows.Close()

	games := []models.Game{}
	for rows.Next() {
		var g models.Game
		rows.Scan(&g.ID, &g.RawgID, &g.Title, &g.Genre, &g.Platform,
			&g.CoverURL, &g.PersonalNote, &g.PersonalScore, &g.Status, &g.AddedAt)
		games = append(games, g)
	}
	writeJSON(w, 200, games)
}

func AddGame(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RawgID   int    `json:"rawg_id"`
		Title    string `json:"title"`
		Genre    string `json:"genre"`
		Platform string `json:"platform"`
		CoverURL string `json:"cover_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.RawgID == 0 || body.Title == "" {
		writeError(w, 400, "INVALID_BODY", "rawg_id y title son requeridos")
		return
	}

	_, err := db.DB.Exec(`INSERT INTO game_library (rawg_id, title, genre, platform, cover_url)
        VALUES ($1,$2,$3,$4,$5)`, body.RawgID, body.Title, body.Genre, body.Platform, body.CoverURL)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			writeError(w, 409, "DUPLICATE", "El juego ya existe en la colección")
			return
		}
		log.Println(err)
		writeError(w, 500, "DB_ERROR", "Error interno del servidor")
		return
	}
	writeJSON(w, 201, map[string]string{"message": "Juego agregado correctamente"})
}

func UpdateGame(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, 400, "INVALID_ID", "ID inválido")
		return
	}

	var body struct {
		PersonalNote  *string `json:"personal_note"`
		PersonalScore *int    `json:"personal_score"`
		Status        *string `json:"status"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	if body.PersonalScore != nil && !validators.ValidatePersonalScore(*body.PersonalScore) {
		writeError(w, 400, "INVALID_SCORE", "El puntaje debe ser entre 1 y 10")
		return
	}
	if body.Status != nil && !validators.ValidateStatus(*body.Status) {
		writeError(w, 400, "INVALID_STATUS", "Status inválido")
		return
	}

	// Construir UPDATE dinámico
	sets := []string{}
	args := []any{}
	i := 1
	if body.PersonalNote != nil {
		sets = append(sets, "personal_note=$"+strconv.Itoa(i))
		args = append(args, *body.PersonalNote)
		i++
	}
	if body.PersonalScore != nil {
		sets = append(sets, "personal_score=$"+strconv.Itoa(i))
		args = append(args, *body.PersonalScore)
		i++
	}
	if body.Status != nil {
		sets = append(sets, "status=$"+strconv.Itoa(i))
		args = append(args, *body.Status)
		i++
	}

	if len(sets) == 0 {
		writeError(w, 400, "NO_FIELDS", "No se enviaron campos para actualizar")
		return
	}

	args = append(args, id)
	query := "UPDATE game_library SET " + strings.Join(sets, ", ") + " WHERE id=$" + strconv.Itoa(i)
	res, err := db.DB.Exec(query, args...)
	if err != nil {
		log.Println(err)
		writeError(w, 500, "DB_ERROR", "Error interno del servidor")
		return
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		writeError(w, 404, "NOT_FOUND", "Juego no encontrado")
		return
	}
	writeJSON(w, 200, map[string]string{"message": "Juego actualizado"})
}

func DeleteGame(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, 400, "INVALID_ID", "ID inválido")
		return
	}

	res, err := db.DB.Exec("DELETE FROM game_library WHERE id=$1", id)
	if err != nil {
		log.Println(err)
		writeError(w, 500, "DB_ERROR", "Error interno del servidor")
		return
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		writeError(w, 404, "NOT_FOUND", "Juego no encontrado")
		return
	}
	w.WriteHeader(204)
}
