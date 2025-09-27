package models

import (
	"os"
	"testing"
)

func TestInitDB(t *testing.T) {
	// Establecer variable de entorno para usar SQLite en pruebas
	os.Setenv("TEST_DB", "sqlite")
	os.Setenv("DATABASE_URL", "./test.db")

	// Inicializar la base de datos
	InitDB()

	if DB == nil {
		t.Error("La conexión a la base de datos es nil")
	}

	// Probar ping a la base de datos
	if err := DB.Ping(); err != nil {
		t.Errorf("Error al hacer ping a la base de datos: %v", err)
	}
}

func TestUserOperations(t *testing.T) {
	// Limpiar tabla de usuarios antes de cada prueba
	_, err := DB.Exec("DELETE FROM users WHERE email='test@example.com'")
	if err != nil {
		t.Logf("Error al limpiar usuario de prueba: %v", err)
	}

	// Probar creación de usuario
	email := "test@example.com"
	password := "password123"
	name := "Test User"
	role := "user"

	err = CreateUser(email, password, name, role)
	if err != nil {
		t.Errorf("Error al crear usuario: %v", err)
	}

	// Probar obtención de usuario por email
	user, err := GetUserByEmail(email)
	if err != nil {
		t.Errorf("Error al obtener usuario por email: %v", err)
	}

	if user.Email != email {
		t.Errorf("Se esperaba email %s, se obtuvo %s", email, user.Email)
	}

	if user.Name != name {
		t.Errorf("Se esperaba nombre %s, se obtuvo %s", name, user.Name)
	}
}

func TestArticleOperations(t *testing.T) {
	// Obtener el usuario de prueba
	user, err := GetUserByEmail("test@example.com")
	if err != nil {
		t.Fatalf("Error al obtener usuario de prueba: %v", err)
	}

	// Probar creación de artículo
	article := &Article{
		Title:       "Artículo de Prueba",
		Author:      "Autor de Prueba",
		Description: "Descripción del artículo de prueba",
		FilePath:    "/path/to/test/article.pdf",
		UserID:      user.ID,
	}

	err = CreateArticle(article)
	if err != nil {
		t.Errorf("Error al crear artículo: %v", err)
	}

	// Probar obtención de artículos por usuario
	articles, err := GetArticlesByUser(user.ID)
	if err != nil {
		t.Errorf("Error al obtener artículos del usuario: %v", err)
	}

	if len(articles) == 0 {
		t.Error("Se esperaba al menos un artículo para el usuario")
	}

	// Limpiar: eliminar el artículo de prueba
	_, err = DB.Exec("DELETE FROM articles WHERE title='Artículo de Prueba'")
	if err != nil {
		t.Logf("Error al limpiar artículo de prueba: %v", err)
	}

	// Limpiar: eliminar el usuario de prueba
	_, err = DB.Exec("DELETE FROM users WHERE email='test@example.com'")
	if err != nil {
		t.Logf("Error al limpiar usuario de prueba: %v", err)
	}
}