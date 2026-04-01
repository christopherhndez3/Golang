package handlers

import (
	"log"
	"net/http"

	"game-vault/db"
	"game-vault/models"
)

func GetStats(w http.ResponseWriter, r *http.Request) {
	var total int
	db.DB.QueryRow("SELECT COUNT(*) FROM game_library").Scan(&total)

	rows, err := db.DB.Query(`SELECT status, COUNT(*) FROM game_library GROUP BY status`)
	if err != nil {
		log.Println(err)
		writeError(w, 500, "DB_ERROR", "Error interno del servidor")
		return
	}
	defer rows.Close()

	byStatus := map[string]int{
		"completado": 0, "jugando": 0, "pendiente": 0, "abandonado": 0,
	}
	for rows.Next() {
		var s string
		var c int
		rows.Scan(&s, &c)
		if s != "" {
			byStatus[s] = c
		}
	}

	var avg float64
	db.DB.QueryRow("SELECT COALESCE(AVG(personal_score::float), 0) FROM game_library WHERE personal_score IS NOT NULL").Scan(&avg)

	stats := models.StatsResponse{
		Total:        total,
		ByStatus:     byStatus,
		AverageScore: avg,
	}
	writeJSON(w, 200, stats)
}
