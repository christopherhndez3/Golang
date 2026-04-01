package validators

import "testing"

func TestValidateStatus(t *testing.T) {
	// Valores válidos
	valid := []string{"completado", "jugando", "pendiente", "abandonado"}
	for _, s := range valid {
		if !ValidateStatus(s) {
			t.Errorf("status válido rechazado: %s", s)
		}
	}

	// String vacío también es válido (campo opcional)
	if !ValidateStatus("") {
		t.Errorf("string vacío debería ser válido")
	}

	// Valores inválidos
	invalid := []string{"terminado", "en_pausa", "123", "JUGANDO", "COMPLETADO"}
	for _, s := range invalid {
		if ValidateStatus(s) {
			t.Errorf("status inválido aceptado: %s", s)
		}
	}
}

func TestValidatePersonalScore(t *testing.T) {
	// Valores válidos del 1 al 10
	for i := 1; i <= 10; i++ {
		if !ValidatePersonalScore(i) {
			t.Errorf("puntaje válido rechazado: %d", i)
		}
	}

	// Valores inválidos
	invalid := []int{0, -1, 11, 100, -50}
	for _, s := range invalid {
		if ValidatePersonalScore(s) {
			t.Errorf("puntaje inválido aceptado: %d", s)
		}
	}
}
