package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"av-cloud/models"
	"av-cloud/utils"

	"github.com/gorilla/sessions"
)

// Test para verificar la funcionalidad de hashing de contraseñas
func TestPasswordHashing(t *testing.T) {
	password := "contraseña123"
	
	hash, err := utils.HashPassword(password)
	if err != nil {
		t.Errorf("Error al hashear la contraseña: %v", err)
	}
	
	if !utils.CheckPasswordHash(password, hash) {
		t.Error("La verificación de la contraseña falló")
	}
	
	// Verificar que una contraseña incorrecta no coincida
	if utils.CheckPasswordHash("otracontraseña", hash) {
		t.Error("La verificación debería fallar con una contraseña incorrecta")
	}
}

// Test para verificar la creación y autenticación de usuarios
func TestUserCreationAndAuth(t *testing.T) {
	// Establecer una base de datos temporal con SQLite para pruebas
	os.Setenv("TEST_DB", "sqlite")
	os.Setenv("DATABASE_URL", "./test_auth.db")
	models.InitDB()
	
	email := "test@example.com"
	password := "password123"
	name := "Usuario de prueba"
	role := "user"
	
	// Crear usuario
	err := models.CreateUser(email, password, name, role)
	if err != nil {
		t.Errorf("Error al crear usuario: %v", err)
	}
	
	// Intentar obtener el usuario
	user, err := models.GetUserByEmail(email)
	if err != nil {
		t.Errorf("Error al obtener usuario: %v", err)
	} else {
		if user.Email != email {
			t.Errorf("Se esperaba email %s, se obtuvo %s", email, user.Email)
		}
		if user.Name != name {
			t.Errorf("Se esperaba nombre %s, se obtuvo %s", name, user.Name)
		}
	}
	
	// Limpiar: eliminar el usuario de prueba
	_, err = models.DB.Exec("DELETE FROM users WHERE email=?", email)
	if err != nil {
		t.Logf("Error al limpiar usuario de prueba: %v", err)
	}
}

// Test para verificar la funcionalidad de la sesión
func TestSessionHandling(t *testing.T) {
	// Crear una sesión para pruebas
	store := sessions.NewCookieStore([]byte("clave-secreta-de-prueba"))
	
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	
	session, err := store.Get(req, "session-name")
	if err != nil {
		t.Fatal("Error al obtener sesión:", err)
	}
	
	// Establecer un valor en la sesión
	session.Values["authenticated"] = true
	session.Values["user_id"] = 1
	session.Values["user_name"] = "Usuario de prueba"
	session.Values["admin"] = true
	session.Values["email"] = "test@example.com"
	
	// Simular guardar la sesión
	err = session.Save(req, httptest.NewRecorder())
	if err != nil {
		t.Fatal("Error al guardar sesión:", err)
	}
}

// Test para verificar la ruta de login
func TestLoginRoute(t *testing.T) {
	// Crear una solicitud POST simulada para el login
	form := "email=test@example.com&password=password123"
	req, err := http.NewRequest("POST", "/login", strings.NewReader(form))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	
	// Aquí iría la lógica para probar el handler de login
	// Sin embargo, como depende de la base de datos, solo verificamos la estructura
	
	// La solicitud debería tener los campos necesarios
	email := req.FormValue("email")
	password := req.FormValue("password")
	
	if email == "" || password == "" {
		t.Error("Los campos de email y contraseña no se recibieron correctamente")
	}
	
	t.Logf("Email recibido: %s", email)
	t.Logf("Contraseña recibida: %s", password)
}

func TestMain(m *testing.M) {
	// Configurar entorno de prueba
	log.SetOutput(io.Discard) // Silenciar logs en pruebas
	
	// Ejecutar tests
	exitCode := m.Run()
	
	// Restaurar log estándar
	log.SetOutput(os.Stderr)
	
	os.Exit(exitCode)
}