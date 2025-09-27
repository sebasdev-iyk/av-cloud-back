package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"av-cloud/handlers"
	"av-cloud/models"

	"github.com/stretchr/testify/assert"
)

func TestUserViews(t *testing.T) {
	// Inicializar base de datos para pruebas
	models.InitDB()
	
	t.Run("Test Home Handler", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/", nil)
		assert.NoError(t, err)

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handlers.HomeHandler)
		
		handler.ServeHTTP(rr, req)
		
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Contains(t, rr.Body.String(), "Aplicación de Artículos")
		assert.Contains(t, rr.Body.String(), "Explora los artículos")
	})
	
	t.Run("Test Article Handler", func(t *testing.T) {
		// Crear una solicitud para la vista de artículo (sin ID real, debería devolver 404)
		req, err := http.NewRequest("GET", "/articulo/999999", nil)
		assert.NoError(t, err)

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handlers.ArticleHandler)
		
		handler.ServeHTTP(rr, req)
		
		// Puede devolver 404 si el artículo no existe, o 200 si está bien formado
		// Lo importante es que no haya error interno (500)
		assert.NotEqual(t, http.StatusInternalServerError, rr.Code, "No debería haber error interno")
	})

	t.Run("Test Template Contains Static Assets", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/", nil)
		assert.NoError(t, err)

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handlers.HomeHandler)
		
		handler.ServeHTTP(rr, req)
		
		responseBody := rr.Body.String()
		assert.Contains(t, responseBody, "/static/css/style.css")
		assert.Contains(t, responseBody, "/static/js/main.js")
	})
}