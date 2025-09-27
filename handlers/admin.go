package handlers

import (
	"av-cloud/models"
	"html/template"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

// AdminDashboardHandler maneja el panel de control del administrador
func AdminDashboardHandler(w http.ResponseWriter, r *http.Request) {
	session, err := Store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "Error al obtener sesión", http.StatusInternalServerError)
		return
	}
	
	// Verificar que el usuario es administrador
	if admin, ok := session.Values["admin"].(bool); !ok || !admin {
		http.Error(w, "Acceso no autorizado", http.StatusForbidden)
		return
	}
	
	// Obtener todos los artículos
	articles, err := models.GetAllArticles()
	if err != nil {
		http.Error(w, "Error al obtener artículos", http.StatusInternalServerError)
		return
	}
	
	// Obtener todos los usuarios
	rows, err := models.DB.Query("SELECT id, email, name, role FROM users ORDER BY id DESC")
	if err != nil {
		http.Error(w, "Error al obtener usuarios", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	
	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Role)
		if err != nil {
			http.Error(w, "Error al escanear usuarios", http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}
	
	data := struct {
		Articles []models.Article
		Users    []models.User
	}{
		Articles: articles,
		Users:    users,
	}
	
	tmpl := template.Must(template.ParseFiles("templates/admin_dashboard.html"))
	tmpl.Execute(w, data)
}

// AdminUsersHandler maneja la gestión de usuarios por parte del administrador
func AdminUsersHandler(w http.ResponseWriter, r *http.Request) {
	session, err := Store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "Error al obtener sesión", http.StatusInternalServerError)
		return
	}
	
	// Verificar que el usuario es administrador
	if admin, ok := session.Values["admin"].(bool); !ok || !admin {
		http.Error(w, "Acceso no autorizado", http.StatusForbidden)
		return
	}
	
	if r.Method == "GET" {
		// Obtener todos los usuarios
		rows, err := models.DB.Query("SELECT id, email, name, role FROM users ORDER BY id DESC")
		if err != nil {
			http.Error(w, "Error al obtener usuarios", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		
		var users []models.User
		for rows.Next() {
			var u models.User
			err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Role)
			if err != nil {
				http.Error(w, "Error al escanear usuarios", http.StatusInternalServerError)
				return
			}
			users = append(users, u)
		}
		
		data := struct {
			Users []models.User
		}{
			Users: users,
		}
		
		tmpl := template.Must(template.ParseFiles("templates/admin_users.html"))
		tmpl.Execute(w, data)
		return
	}
	
	if r.Method == "POST" {
		// Crear nuevo usuario
		email := r.FormValue("email")
		password := r.FormValue("password")
		name := r.FormValue("name")
		role := r.FormValue("role")
		
		// Validar rol
		if role != "user" && role != "admin" {
			role = "user"
		}
		
		// Encriptar contraseña
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Error al encriptar contraseña", http.StatusInternalServerError)
			return
		}
		
		// Insertar usuario en la base de datos
		_, err = models.DB.Exec(
			"INSERT INTO users (email, password, name, role) VALUES ($1, $2, $3, $4)",
			email, string(hashedPassword), name, role,
		)
		if err != nil {
			http.Error(w, "Error al crear usuario", http.StatusInternalServerError)
			return
		}
		
		http.Redirect(w, r, "/admin/users", http.StatusFound)
	}
}

// AdminArticlesHandler maneja la gestión de artículos por parte del administrador
func AdminArticlesHandler(w http.ResponseWriter, r *http.Request) {
	session, err := Store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "Error al obtener sesión", http.StatusInternalServerError)
		return
	}
	
	// Verificar que el usuario es administrador
	if admin, ok := session.Values["admin"].(bool); !ok || !admin {
		http.Error(w, "Acceso no autorizado", http.StatusForbidden)
		return
	}
	
	// Obtener todos los artículos
	articles, err := models.GetAllArticles()
	if err != nil {
		http.Error(w, "Error al obtener artículos", http.StatusInternalServerError)
		return
	}
	
	data := struct {
		Articles []models.Article
	}{
		Articles: articles,
	}
	
	tmpl := template.Must(template.ParseFiles("templates/admin_articles.html"))
	tmpl.Execute(w, data)
}