package handlers

import (
	"av-cloud/models"
	"html/template"
	"net/http"
	"strings"
)

// RegisterHandler maneja el registro de nuevos usuarios (solo para pruebas/desarrollo)
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl := template.Must(template.ParseFiles("templates/register.html"))
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == "POST" {
		email := r.FormValue("email")
		password := r.FormValue("password")
		name := r.FormValue("name")
		// Por defecto, todos los usuarios registrados son 'user', no 'admin'
		role := "user"

		// Validaciones
		if email == "" || password == "" || name == "" {
			http.Error(w, "Todos los campos son requeridos", http.StatusBadRequest)
			return
		}

		// Validar formato de email
		if !strings.Contains(email, "@") {
			http.Error(w, "Email inválido", http.StatusBadRequest)
			return
		}

		// Validar longitud de contraseña
		if len(password) < 6 {
			http.Error(w, "La contraseña debe tener al menos 6 caracteres", http.StatusBadRequest)
			return
		}

		// Intentar crear el usuario
		err := models.CreateUser(email, password, name, role)
		if err != nil {
			http.Error(w, "Error al crear usuario: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Redirigir al login después del registro
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}