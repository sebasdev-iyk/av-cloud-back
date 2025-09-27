package handlers

import (
	"os"

	"github.com/gorilla/sessions"
)

var (
	// Store para manejar las sesiones
	Store = sessions.NewCookieStore([]byte(os.Getenv("SESSION_KEY")))
)