package validators

var validStatuses = map[string]bool{
	"completado": true,
	"jugando":    true,
	"pendiente":  true,
	"abandonado": true,
}

func ValidateStatus(status string) bool {
	if status == "" {
		return true
	}
	return validStatuses[status]
}

func ValidatePersonalScore(score int) bool {
	return score >= 1 && score <= 10
}
