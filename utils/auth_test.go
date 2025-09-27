package utils

import (
	"testing"
)

// Test para verificar la funcionalidad de hashing de contraseñas
func TestPasswordHashing(t *testing.T) {
	password := "contraseña123"
	
	hash, err := HashPassword(password)
	if err != nil {
		t.Errorf("Error al hashear la contraseña: %v", err)
	}
	
	if !CheckPasswordHash(password, hash) {
		t.Error("La verificación de la contraseña falló")
	}
	
	// Verificar que una contraseña incorrecta no coincida
	if CheckPasswordHash("otracontraseña", hash) {
		t.Error("La verificación debería fallar con una contraseña incorrecta")
	}
}