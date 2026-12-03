package auth

import (
	"net/http"
	"testing"
)

func TestMakeRefreshToken(t *testing.T) {
	a, err := MakeRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := MakeRefreshToken()
	if a == "" {
		t.Fatal("token vacío")
	}
	if a == b {
		t.Fatal("dos tokens no deberían ser iguales")
	}
}

func TestHashRefreshToken(t *testing.T) {
	if HashRefreshToken("abc") != HashRefreshToken("abc") {
		t.Error("el hash debe ser determinista")
	}
	if HashRefreshToken("abc") == HashRefreshToken("abd") {
		t.Error("entradas distintas deben dar hashes distintos")
	}
	if HashRefreshToken("abc") == "abc" {
		t.Error("el hash no puede ser el token en texto plano")
	}
}

func TestGetBearerToken(t *testing.T) {
	casos := []struct {
		nombre, header string
		quiereError    bool
		esperado       string
	}{
		{"valido", "Bearer abc123", false, "abc123"},
		{"sin header", "", true, ""},
		{"sin prefijo Bearer", "abc123", true, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			h := http.Header{}
			if c.header != "" {
				h.Set("Authorization", c.header)
			}
			got, err := GetBearerToken(h)
			if (err != nil) != c.quiereError {
				t.Fatalf("err=%v, quiereError=%v", err, c.quiereError)
			}
			if got != c.esperado {
				t.Fatalf("got %q, quiero %q", got, c.esperado)
			}
		})
	}
}