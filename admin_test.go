package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"av-cloud/handlers"
	"av-cloud/models"

	"github.com/gorilla/sessions"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

// TestAdminDashboardHandler tests the admin dashboard handler
func TestAdminDashboardHandler(t *testing.T) {
	// Set up test database
	os.Setenv("TEST_DB", "sqlite")
	models.InitDB()
	defer os.Setenv("TEST_DB", "")

	// Create a test admin user
	password, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	_, err := models.DB.Exec("INSERT OR REPLACE INTO users (id, email, password, name, role) VALUES (1, 'admin@test.com', ?, 'Test Admin', 'admin')", password)
	assert.NoError(t, err)

	// Create request
	req, err := http.NewRequest("GET", "/admin", nil)
	assert.NoError(t, err)

	// Create response recorder
	rr := httptest.NewRecorder()

	// Save original store
	originalStore := handlers.Store

	// Create and set a mock store for testing
	testKey := []byte("test-secret-key-32-charactersxx")
	mockStore := sessions.NewCookieStore(testKey)
	handlers.Store = mockStore

	// Set up session for admin user
	session, err := handlers.Store.Get(req, "session-name")
	assert.NoError(t, err)
	session.Values["authenticated"] = true
	session.Values["user_id"] = 1
	session.Values["admin"] = true
	err = session.Save(req, rr)
	assert.NoError(t, err)

	// Get the session cookie from the response
	cookies := rr.Result().Cookies()
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	// Create new response recorder for the actual handler call
	rr = httptest.NewRecorder()

	// Call the handler
	handlers.AdminDashboardHandler(rr, req)

	// Restore original store
	handlers.Store = originalStore

	// Check the status code
	assert.Equal(t, http.StatusOK, rr.Code)

	// Check if the response contains expected content
	body, _ := io.ReadAll(rr.Body)
	bodyStr := string(body)
	assert.Contains(t, bodyStr, "Panel de Administrador")
	assert.Contains(t, bodyStr, "Gestionar Usuarios")
	assert.Contains(t, bodyStr, "Gestionar Artículos")

	// Clean up
	models.DB.Exec("DELETE FROM users WHERE email = 'admin@test.com'")
}

// TestAdminUsersHandlerGET tests the admin users handler for GET requests
func TestAdminUsersHandlerGET(t *testing.T) {
	// Set up test database
	os.Setenv("TEST_DB", "sqlite")
	models.InitDB()
	defer os.Setenv("TEST_DB", "")

	// Create a test admin user
	password, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	_, err := models.DB.Exec("INSERT OR REPLACE INTO users (id, email, password, name, role) VALUES (1, 'admin@test.com', ?, 'Test Admin', 'admin')", password)
	assert.NoError(t, err)

	// Create request
	req, err := http.NewRequest("GET", "/admin/users", nil)
	assert.NoError(t, err)

	// Create response recorder
	rr := httptest.NewRecorder()

	// Save original store
	originalStore := handlers.Store

	// Create and set a mock store for testing
	testKey := []byte("test-secret-key-32-charactersxx")
	mockStore := sessions.NewCookieStore(testKey)
	handlers.Store = mockStore

	// Set up session for admin user
	session, err := handlers.Store.Get(req, "session-name")
	assert.NoError(t, err)
	session.Values["authenticated"] = true
	session.Values["user_id"] = 1
	session.Values["admin"] = true
	err = session.Save(req, rr)
	assert.NoError(t, err)

	// Get the session cookie from the response
	cookies := rr.Result().Cookies()
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	// Create new response recorder for the actual handler call
	rr = httptest.NewRecorder()

	// Call the handler
	handlers.AdminUsersHandler(rr, req)

	// Restore original store
	handlers.Store = originalStore

	// Check the status code
	assert.Equal(t, http.StatusOK, rr.Code)

	// Check if the response contains expected content
	body, _ := io.ReadAll(rr.Body)
	bodyStr := string(body)
	assert.Contains(t, bodyStr, "Gestión de Usuarios")
	assert.Contains(t, bodyStr, "Crear Nuevo Usuario")
	assert.Contains(t, bodyStr, "Usuarios Existentes")

	// Clean up
	models.DB.Exec("DELETE FROM users WHERE email = 'admin@test.com'")
}

// TestAdminUsersHandlerPOST tests the admin users handler for POST requests
func TestAdminUsersHandlerPOST(t *testing.T) {
	// Set up test database
	os.Setenv("TEST_DB", "sqlite")
	models.InitDB()
	defer os.Setenv("TEST_DB", "")

	// Create a test admin user
	password, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	_, err := models.DB.Exec("INSERT OR REPLACE INTO users (id, email, password, name, role) VALUES (1, 'admin@test.com', ?, 'Test Admin', 'admin')", password)
	assert.NoError(t, err)

	// Create POST request with form data
	formData := "email=testuser@example.com&password=password123&name=Test User&role=user"
	req, err := http.NewRequest("POST", "/admin/users", bytes.NewBufferString(formData))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Save original store
	originalStore := handlers.Store

	// Create and set a mock store for testing
	testKey := []byte("test-secret-key-32-charactersxx")
	mockStore := sessions.NewCookieStore(testKey)
	handlers.Store = mockStore

	// Set up session for admin user
	session, err := handlers.Store.Get(req, "session-name")
	assert.NoError(t, err)
	session.Values["authenticated"] = true
	session.Values["user_id"] = 1
	session.Values["admin"] = true
	rr := httptest.NewRecorder()
	err = session.Save(req, rr)
	assert.NoError(t, err)

	// Get the session cookie from the response
	cookies := rr.Result().Cookies()
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	// Create new response recorder for the actual handler call
	rr = httptest.NewRecorder()

	// Call the handler
	handlers.AdminUsersHandler(rr, req)

	// Restore original store
	handlers.Store = originalStore

	// Check the status code - should be redirect after successful creation
	assert.Equal(t, http.StatusFound, rr.Code)

	// Check that the redirect is to the admin users page
	assert.Equal(t, "/admin/users", rr.Header().Get("Location"))

	// Verify that the user was created in the database
	var userID int
	var email, name, role string
	err = models.DB.QueryRow("SELECT id, email, name, role FROM users WHERE email = 'testuser@example.com'").Scan(&userID, &email, &name, &role)
	assert.NoError(t, err)
	assert.Equal(t, "testuser@example.com", email)
	assert.Equal(t, "Test User", name)
	assert.Equal(t, "user", role)

	// Clean up
	models.DB.Exec("DELETE FROM users WHERE email = 'admin@test.com'")
	models.DB.Exec("DELETE FROM users WHERE email = 'testuser@example.com'")
}

// TestAdminArticlesHandler tests the admin articles handler
func TestAdminArticlesHandler(t *testing.T) {
	// Set up test database
	os.Setenv("TEST_DB", "sqlite")
	models.InitDB()
	defer os.Setenv("TEST_DB", "")

	// Create a test admin user
	password, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	_, err := models.DB.Exec("INSERT OR REPLACE INTO users (id, email, password, name, role) VALUES (1, 'admin@test.com', ?, 'Test Admin', 'admin')", password)
	assert.NoError(t, err)

	// Create a test article
	_, err = models.DB.Exec("INSERT INTO articles (id, title, author, description, user_id, created_at) VALUES (1, 'Test Article', 'Test Author', 'Test Description', 1, CURRENT_TIMESTAMP)")
	assert.NoError(t, err)

	// Create request
	req, err := http.NewRequest("GET", "/admin/articles", nil)
	assert.NoError(t, err)

	// Create response recorder
	rr := httptest.NewRecorder()

	// Save original store
	originalStore := handlers.Store

	// Create and set a mock store for testing
	testKey := []byte("test-secret-key-32-charactersxx")
	mockStore := sessions.NewCookieStore(testKey)
	handlers.Store = mockStore

	// Set up session for admin user
	session, err := handlers.Store.Get(req, "session-name")
	assert.NoError(t, err)
	session.Values["authenticated"] = true
	session.Values["user_id"] = 1
	session.Values["admin"] = true
	err = session.Save(req, rr)
	assert.NoError(t, err)

	// Get the session cookie from the response
	cookies := rr.Result().Cookies()
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	// Create new response recorder for the actual handler call
	rr = httptest.NewRecorder()

	// Call the handler
	handlers.AdminArticlesHandler(rr, req)

	// Restore original store
	handlers.Store = originalStore

	// Check the status code
	assert.Equal(t, http.StatusOK, rr.Code)

	// Check if the response contains expected content
	body, _ := io.ReadAll(rr.Body)
	bodyStr := string(body)
	assert.Contains(t, bodyStr, "Gestión de Artículos")
	assert.Contains(t, bodyStr, "Test Article")
	assert.Contains(t, bodyStr, "Test Author")

	// Clean up
	models.DB.Exec("DELETE FROM articles WHERE id = 1")
	models.DB.Exec("DELETE FROM users WHERE email = 'admin@test.com'")
}

// TestUnauthorizedAdminAccess tests that non-admin users cannot access admin routes
func TestUnauthorizedAdminAccess(t *testing.T) {
	// Set up test database
	os.Setenv("TEST_DB", "sqlite")
	models.InitDB()
	defer os.Setenv("TEST_DB", "")

	// Create a test regular user
	password, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	_, err := models.DB.Exec("INSERT OR REPLACE INTO users (id, email, password, name, role) VALUES (1, 'user@test.com', ?, 'Test User', 'user')", password)
	assert.NoError(t, err)

	// Test each admin handler
	handlersToTest := []func(http.ResponseWriter, *http.Request){
		handlers.AdminDashboardHandler,
		handlers.AdminUsersHandler,
		handlers.AdminArticlesHandler,
	}

	for _, handler := range handlersToTest {
		// Create request
		req, err := http.NewRequest("GET", "/admin", nil)
		assert.NoError(t, err)

		// Create response recorder
		rr := httptest.NewRecorder()

		// Save original store
		originalStore := handlers.Store

		// Create and set a mock store for testing
		testKey := []byte("test-secret-key-32-charactersxx")
		mockStore := sessions.NewCookieStore(testKey)
		handlers.Store = mockStore

		// Set up session for regular user (not admin)
		session, err := handlers.Store.Get(req, "session-name")
		assert.NoError(t, err)
		session.Values["authenticated"] = true
		session.Values["user_id"] = 1
		session.Values["admin"] = false
		err = session.Save(req, rr)
		assert.NoError(t, err)

		// Get the session cookie from the response
		cookies := rr.Result().Cookies()
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}

		// Create new response recorder for the actual handler call
		rr = httptest.NewRecorder()

		// Call the handler
		handler(rr, req)

		// Restore original store
		handlers.Store = originalStore

		// Check that the status is Forbidden (403)
		assert.Equal(t, http.StatusForbidden, rr.Code, "Handler should return 403 for non-admin users")
	}

	// Clean up
	models.DB.Exec("DELETE FROM users WHERE email = 'user@test.com'")
}

// TestAdminAccessWithoutLogin tests that unauthenticated users cannot access admin routes
func TestAdminAccessWithoutLogin(t *testing.T) {
	// Set up test database
	os.Setenv("TEST_DB", "sqlite")
	models.InitDB()
	defer os.Setenv("TEST_DB", "")

	// Test each admin handler
	handlersToTest := []func(http.ResponseWriter, *http.Request){
		handlers.AdminDashboardHandler,
		handlers.AdminUsersHandler,
		handlers.AdminArticlesHandler,
	}

	for _, handler := range handlersToTest {
		// Create request
		req, err := http.NewRequest("GET", "/admin", nil)
		assert.NoError(t, err)

		// Create response recorder
		rr := httptest.NewRecorder()

		// Save original store
		originalStore := handlers.Store

		// Create and set a mock store for testing
		testKey := []byte("test-secret-key-32-charactersxx")
		mockStore := sessions.NewCookieStore(testKey)
		handlers.Store = mockStore

		// Call the handler without authentication
		handler(rr, req)

		// Restore original store
		handlers.Store = originalStore

		// Check that the status is Forbidden since the user is not authenticated as admin
		// Either Forbidden (403) or Internal Server Error (500) if session handling fails
		assert.Contains(t, []int{http.StatusForbidden, http.StatusInternalServerError}, rr.Code, 
			"Handler should deny access to unauthenticated users")
	}
}