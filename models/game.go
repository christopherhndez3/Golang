package models

import "time"

type Game struct {
	ID            int       `json:"id"`
	RawgID        int       `json:"rawg_id"`
	Title         string    `json:"title"`
	Genre         string    `json:"genre,omitempty"`
	Platform      string    `json:"platform,omitempty"`
	CoverURL      string    `json:"cover_url,omitempty"`
	PersonalNote  string    `json:"personal_note,omitempty"`
	PersonalScore *int      `json:"personal_score,omitempty"`
	Status        string    `json:"status,omitempty"`
	AddedAt       time.Time `json:"added_at"`
}

type ErrorResponse struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

type StatsResponse struct {
	Total        int            `json:"total"`
	ByStatus     map[string]int `json:"by_status"`
	AverageScore float64        `json:"average_score"`
}
