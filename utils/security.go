package utils

import (
	"net/http"
	"strings"
)

// SecurityHeaders middleware para añadir cabeceras de seguridad
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevenir XSS
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		// Prevenir clickjacking
		w.Header().Set("X-Frame-Options", "DENY")
		// Prevenir MIME type sniffing
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Política de contenido (básica)
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		
		next.ServeHTTP(w, r)
	})
}

// IsAdmin verifica si un usuario tiene rol de administrador basado en el contexto
func IsAdmin(userRole string) bool {
	return strings.ToLower(userRole) == "admin"
}

// IsValidRole verifica si un rol es válido
func IsValidRole(role string) bool {
	validRoles := map[string]bool{
		"user":  true,
		"admin": true,
	}
	return validRoles[role]
}