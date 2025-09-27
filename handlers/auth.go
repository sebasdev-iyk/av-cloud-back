package handlers

import (
	"av-cloud/models"
	"context"
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	"av-cloud/utils"

	"github.com/gorilla/sessions"
)



// LoginHandler maneja el login de usuarios
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	session, err := Store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "Error al obtener sesión", http.StatusInternalServerError)
		return
	}

	// Si el usuario ya está autenticado, redirigir según rol
	if auth, ok := session.Values["authenticated"].(bool); ok && auth {
		if admin, ok := session.Values["admin"].(bool); ok && admin {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
			return
		} else {
			http.Redirect(w, r, "/user", http.StatusSeeOther)
			return
		}
	}

	if r.Method == "POST" {
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Validaciones de entrada
		if email == "" || password == "" {
			http.Error(w, "Email y contraseña son requeridos", http.StatusBadRequest)
			return
		}

		user, err := models.GetUserByEmail(email)
		if err != nil {
			if err == sql.ErrNoRows {
				// Para prevenir el timing attack, usamos el mismo tiempo de espera
				utils.CheckPasswordHash(password, "$2a$10$invalidhashfortimingattacks")
				http.Error(w, "Credenciales inválidas", http.StatusUnauthorized)
				return
			}
			log.Printf("Error al buscar usuario: %v", err)
			http.Error(w, "Error al procesar la solicitud", http.StatusInternalServerError)
			return
		}

		// Verificar contraseña
		if !utils.CheckPasswordHash(password, user.Password) {
			http.Error(w, "Credenciales inválidas", http.StatusUnauthorized)
			return
		}

		// Crear sesión
		session.Values["authenticated"] = true
		session.Values["user_id"] = user.ID
		session.Values["user_name"] = user.Name
		session.Values["admin"] = user.Role == "admin"
		session.Values["email"] = user.Email

		// Establecer opciones de seguridad para la cookie
		session.Options = &sessions.Options{
			Path:     "/",
			MaxAge:   86400 * 7, // 7 días
			HttpOnly: true,
			Secure:   false, // Cambiar a true en producción con HTTPS
			SameSite: http.SameSiteStrictMode,
		}

		err = session.Save(r, w)
		if err != nil {
			log.Printf("Error al guardar sesión: %v", err)
			http.Error(w, "Error al guardar sesión", http.StatusInternalServerError)
			return
		}

		// Redirigir según rol
		if user.Role == "admin" {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/user", http.StatusSeeOther)
		}
		return
	}

	// Método GET - mostrar formulario de login
	tmpl := template.Must(template.ParseFiles("templates/login.html"))
	tmpl.Execute(w, nil)
}

// LogoutHandler maneja el cierre de sesión
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	session, err := Store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "Error al obtener sesión", http.StatusInternalServerError)
		return
	}
	
	// Limpiar todos los valores de la sesión
	session.Values = make(map[interface{}]interface{})
	
	// Establecer MaxAge a -1 para eliminar la cookie
	session.Options.MaxAge = -1
	
	err = session.Save(r, w)
	if err != nil {
		http.Error(w, "Error al cerrar sesión", http.StatusInternalServerError)
		return
	}
	
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// HomeHandler maneja la página principal
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	articles, err := models.GetAllArticles()
	if err != nil {
		http.Error(w, "Error al obtener artículos", http.StatusInternalServerError)
		return
	}
	
	data := struct {
		Articles []models.Article
		User     interface{}
	}{
		Articles: articles,
		User:     nil,
	}
	
	// Intentar obtener la información del usuario de la sesión
	session, err := Store.Get(r, "session-name")
	if err == nil {
		if userID, ok := session.Values["user_id"]; ok {
			user, err := models.GetUserByID(userID.(int))
			if err == nil {
				data.User = user
			}
		}
	}
	
	tmpl := template.Must(template.ParseFiles("templates/home.html"))
	tmpl.Execute(w, data)
}

// ArticleHandler maneja la vista detallada de un artículo
func ArticleHandler(w http.ResponseWriter, r *http.Request) {
	articleID := r.PathValue("id")
	
	// Verificar si la solicitud es para descargar el archivo
	if r.URL.Query().Get("download") == "true" {
		downloadArticleFile(w, r, articleID)
		return
	}
	
	var article models.Article
	err := models.DB.QueryRow(`
		SELECT a.id, a.title, a.author, a.description, a.file_path, a.user_id, u.name, a.created_at
		FROM articles a
		JOIN users u ON a.user_id = u.id
		WHERE a.id=$1
	`, articleID).Scan(&article.ID, &article.Title, &article.Author, &article.Description, &article.FilePath, &article.UserID, &article.UserName, &article.CreatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Error al obtener artículo", http.StatusInternalServerError)
		return
	}
	
	data := struct {
		Article models.Article
		User    interface{}
	}{
		Article: article,
		User:    nil,
	}
	
	// Intentar obtener la información del usuario de la sesión
	session, err := Store.Get(r, "session-name")
	if err == nil {
		if userID, ok := session.Values["user_id"]; ok {
			user, err := models.GetUserByID(userID.(int))
			if err == nil {
				data.User = user
			}
		}
	}
	
	tmpl := template.Must(template.ParseFiles("templates/article.html"))
	tmpl.Execute(w, data)
}

// downloadArticleFile maneja la descarga del archivo de un artículo
func downloadArticleFile(w http.ResponseWriter, r *http.Request, articleID string) {
	var filePath string
	err := models.DB.QueryRow("SELECT file_path FROM articles WHERE id=$1", articleID).Scan(&filePath)
	if err != nil {
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Error al obtener información del artículo", http.StatusInternalServerError)
		return
	}
	
	// Obtener el nombre del bucket de las variables de entorno
	bucketName := os.Getenv("GOOGLE_CLOUD_BUCKET_NAME")
	if bucketName == "" {
		http.Error(w, "Configuración de Cloud Storage no disponible", http.StatusInternalServerError)
		return
	}
	
	// Crear el cliente de Cloud Storage
	ctx := context.Background()
	storageManager, err := utils.NewCloudStorageManager(ctx, bucketName)
	if err != nil {
		http.Error(w, "Error al inicializar Cloud Storage", http.StatusInternalServerError)
		return
	}
	defer storageManager.Client.Close()
	
	// Verificar si el archivo existe en Cloud Storage
	exists, err := storageManager.FileExists(filePath)
	if err != nil || !exists {
		http.Error(w, "Archivo no encontrado", http.StatusNotFound)
		return
	}
	
	// Establecer los headers para la descarga
	w.Header().Set("Content-Disposition", "attachment; filename="+getFileNameFromPath(filePath))
	w.Header().Set("Content-Type", "application/octet-stream")
	
	// Descargar el archivo desde Cloud Storage directamente al ResponseWriter
	err = storageManager.DownloadFile(filePath, w)
	if err != nil {
		http.Error(w, "Error al descargar el archivo", http.StatusInternalServerError)
		return
	}
}

// getFileNameFromPath extrae el nombre del archivo de la ruta completa
func getFileNameFromPath(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return path
}