package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTRoundTrip(t *testing.T) {
	id := uuid.New()
	token, err := MakeJWT(id, "secreto", time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT: %v", err)
	}
	got, err := ValidateJWT(token, "secreto")
	if err != nil {
		t.Fatalf("ValidateJWT: %v", err)
	}
	if got != id {
		t.Fatalf("got %v, quiero %v", got, id)
	}
}

func TestValidateJWTRejects(t *testing.T) {
	id := uuid.New()
	valido, _ := MakeJWT(id, "secreto", time.Hour)
	vencido, _ := MakeJWT(id, "secreto", -time.Minute)

	casos := []struct {
		nombre, token, secreto string
	}{
		{"secreto equivocado", valido, "otro"},
		{"vencido", vencido, "secreto"},
		{"basura", "esto.no.es.un.jwt", "secreto"},
		{"vacio", "", "secreto"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := ValidateJWT(c.token, c.secreto); err == nil {
				t.Errorf("debería haber fallado")
			}
		})
	}
}