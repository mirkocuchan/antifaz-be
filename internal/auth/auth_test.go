package auth

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "correct horse" {
		t.Fatal("el hash no puede ser la contraseña en texto plano")
	}

	ok, err := CheckPasswordHash("correct horse", hash)
	if err != nil || !ok {
		t.Fatalf("contraseña correcta: ok=%v err=%v", ok, err)
	}

	ok, err = CheckPasswordHash("otra cosa", hash)
	if err != nil {
		t.Fatalf("una contraseña incorrecta no debería dar error: %v", err)
	}
	if ok {
		t.Fatal("una contraseña incorrecta no debería validar")
	}
}

func TestHashPasswordUsesSalt(t *testing.T) {
	h1, _ := HashPassword("misma")
	h2, _ := HashPassword("misma")
	if h1 == h2 {
		t.Fatal("dos hashes de la misma contraseña deberían ser distintos (salt aleatoria)")
	}
}