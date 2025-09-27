package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"av-cloud/models"

	"github.com/stretchr/testify/assert"
)



func TestDatabaseConnection(t *testing.T) {
	// Configurar entorno de prueba con SQLite
	os.Setenv("TEST_DB", "sqlite")
	os.Setenv("DATABASE_URL", "./test.db")
	models.InitDB()
	
	if models.DB == nil {
		t.Fatal("La base de datos no está inicializada")
	}

	err := models.DB.Ping()
	assert.NoError(t, err, "Debe poder hacer ping a la base de datos")
}

func TestAppHealth(t *testing.T) {
	req, err := http.NewRequest("GET", "/health", nil)
	assert.NoError(t, err)

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(healthHandler)
	
	handler.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "OK", rr.Body.String())
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}