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

// TestEditArticleHandlerGET tests the edit article handler for GET requests
func TestEditArticleHandlerGET(t *testing.T) {
	// Set up test database
	os.Setenv("TEST_DB", "sqlite")
	models.InitDB()
	defer os.Setenv("TEST_DB", "")

	// Create a test user
	password, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	_, err := models.DB.Exec("INSERT OR REPLACE INTO users (id, email, password, name, role) VALUES (1, 'test@example.com', ?, 'Test User', 'user')", password)
	assert.NoError(t, err)

	// Create a test article for the user
	_, err = models.DB.Exec("INSERT OR REPLACE INTO articles (id, title, author, description, user_id, created_at) VALUES (1, 'Original Title', 'Original Author', 'Original Description', 1, CURRENT_TIMESTAMP)")
	assert.NoError(t, err)

	// Create request
	req, err := http.NewRequest("GET", "/user/edit-article/1", nil)
	assert.NoError(t, err)

	// Create response recorder
	rr := httptest.NewRecorder()

	// Save original store
	originalStore := handlers.Store

	// Create and set a mock store for testing
	testKey := []byte("test-secret-key-32-charactersxx")
	mockStore := sessions.NewCookieStore(testKey)
	handlers.Store = mockStore

	// Set up session for the user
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
	handlers.EditArticleHandler(rr, req)

	// Restore original store
	handlers.Store = originalStore

	// Check the status code
	assert.Equal(t, http.StatusOK, rr.Code)

	// Check if the response contains expected content
	body, _ := io.ReadAll(rr.Body)
	bodyStr := string(body)
	assert.Contains(t, bodyStr, "Editar Artículo")
	assert.Contains(t, bodyStr, "Original Title")
	assert.Contains(t, bodyStr, "Original Author")
	assert.Contains(t, bodyStr, "Original Description")

	// Clean up
	models.DB.Exec("DELETE FROM articles WHERE id = 1")
	models.DB.Exec("DELETE FROM users WHERE email = 'test@example.com'")
}

// TestEditArticleHandlerPOST tests the edit article handler for POST requests
func TestEditArticleHandlerPOST(t *testing.T) {
	// Set up test database
	os.Setenv("TEST_DB", "sqlite")
	models.InitDB()
	defer os.Setenv("TEST_DB", "")

	// Create a test user
	password, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	_, err := models.DB.Exec("INSERT OR REPLACE INTO users (id, email, password, name, role) VALUES (1, 'test@example.com', ?, 'Test User', 'user')", password)
	assert.NoError(t, err)

	// Create a test article for the user
	_, err = models.DB.Exec("INSERT OR REPLACE INTO articles (id, title, author, description, user_id, created_at) VALUES (1, 'Original Title', 'Original Author', 'Original Description', 1, CURRENT_TIMESTAMP)")
	assert.NoError(t, err)

	// Create POST request with form data
	formData := "title=Updated Title&author=Updated Author&description=Updated Description"
	req, err := http.NewRequest("POST", "/user/edit-article/1", bytes.NewBufferString(formData))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Save original store
	originalStore := handlers.Store

	// Create and set a mock store for testing
	testKey := []byte("test-secret-key-32-charactersxx")
	mockStore := sessions.NewCookieStore(testKey)
	handlers.Store = mockStore

	// Set up session for the user
	session, err := handlers.Store.Get(req, "session-name")
	assert.NoError(t, err)
	session.Values["authenticated"] = true
	session.Values["user_id"] = 1
	session.Values["admin"] = false
	rrSession := httptest.NewRecorder()
	err = session.Save(req, rrSession)
	assert.NoError(t, err)

	// Get the session cookie from the response
	cookies := rrSession.Result().Cookies()
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	// Create new response recorder for the actual handler call
	rr := httptest.NewRecorder()

	// Call the handler
	handlers.EditArticleHandler(rr, req)

	// Restore original store
	handlers.Store = originalStore

	// Check the status code - should be redirect after successful update
	assert.Equal(t, http.StatusFound, rr.Code)

	// Check that the redirect is to the my-articles page
	assert.Equal(t, "/user/my-articles", rr.Header().Get("Location"))

	// Verify that the article was updated in the database
	var title, author, description string
	err = models.DB.QueryRow("SELECT title, author, description FROM articles WHERE id = 1").Scan(&title, &author, &description)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Title", title)
	assert.Equal(t, "Updated Author", author)
	assert.Equal(t, "Updated Description", description)

	// Clean up
	models.DB.Exec("DELETE FROM articles WHERE id = 1")
	models.DB.Exec("DELETE FROM users WHERE email = 'test@example.com'")
}

// TestEditArticleHandlerUnauthorized tests that users cannot edit articles they don't own
func TestEditArticleHandlerUnauthorized(t *testing.T) {
	// Set up test database
	os.Setenv("TEST_DB", "sqlite")
	models.InitDB()
	defer os.Setenv("TEST_DB", "")

	// Create two test users
	password, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	_, err := models.DB.Exec("INSERT OR REPLACE INTO users (id, email, password, name, role) VALUES (1, 'user1@example.com', ?, 'User 1', 'user')", password)
	assert.NoError(t, err)
	_, err = models.DB.Exec("INSERT OR REPLACE INTO users (id, email, password, name, role) VALUES (2, 'user2@example.com', ?, 'User 2', 'user')", password)
	assert.NoError(t, err)

	// Create a test article for user 2
	_, err = models.DB.Exec("INSERT OR REPLACE INTO articles (id, title, author, description, user_id, created_at) VALUES (1, 'Test Article', 'Test Author', 'Test Description', 2, CURRENT_TIMESTAMP)")
	assert.NoError(t, err)

	// Create request to edit user 2's article while logged in as user 1
	req, err := http.NewRequest("GET", "/user/edit-article/1", nil)
	assert.NoError(t, err)

	// Create response recorder
	rr := httptest.NewRecorder()

	// Save original store
	originalStore := handlers.Store

	// Create and set a mock store for testing
	testKey := []byte("test-secret-key-32-charactersxx")
	mockStore := sessions.NewCookieStore(testKey)
	handlers.Store = mockStore

	// Set up session for user 1 (not the owner of the article)
	session, err := handlers.Store.Get(req, "session-name")
	assert.NoError(t, err)
	session.Values["authenticated"] = true
	session.Values["user_id"] = 1  // User 1, not the owner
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
	handlers.EditArticleHandler(rr, req)

	// Restore original store
	handlers.Store = originalStore

	// Check the status code - should be 403 Forbidden since user doesn't own the article
	assert.Equal(t, http.StatusForbidden, rr.Code)

	// Clean up
	models.DB.Exec("DELETE FROM articles WHERE id = 1")
	models.DB.Exec("DELETE FROM users WHERE email = 'user1@example.com'")
	models.DB.Exec("DELETE FROM users WHERE email = 'user2@example.com'")
}