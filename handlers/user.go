package handlers

import (
	"av-cloud/models"
	"av-cloud/utils"
	"context"
	"database/sql"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gorilla/mux"
)

// UserDashboardHandler maneja el panel de control del usuario
func UserDashboardHandler(w http.ResponseWriter, r *http.Request) {
	session, err := Store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "Error al obtener sesión", http.StatusInternalServerError)
		return
	}
	
	userID, ok := session.Values["user_id"].(int)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	
	user, err := models.GetUserByID(userID)
	if err != nil {
		http.Error(w, "Usuario no encontrado", http.StatusUnauthorized)
		return
	}
	
	articles, err := models.GetArticlesByUser(userID)
	if err != nil {
		http.Error(w, "Error al obtener artículos del usuario", http.StatusInternalServerError)
		return
	}
	
	data := struct {
		User     *models.User
		Articles []models.Article
	}{
		User:     user,
		Articles: articles,
	}
	
	tmpl := template.Must(template.ParseFiles("templates/user_dashboard.html"))
	tmpl.Execute(w, data)
}

// UploadHandler maneja la subida de artículos
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	session, err := Store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "Error al obtener sesión", http.StatusInternalServerError)
		return
	}

	userID, ok := session.Values["user_id"].(int)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	if r.Method == "GET" {
		tmpl := template.Must(template.ParseFiles("templates/upload.html"))
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == "POST" {
		// Parsear el formulario con el archivo
		err := r.ParseMultipartForm(10 << 20) // 10 MB
		if err != nil {
			http.Error(w, "Error al parsear el formulario", http.StatusBadRequest)
			return
		}
		
		title := r.FormValue("title")
		author := r.FormValue("author")
		description := r.FormValue("description")
		
		file, fileHeader, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "Error al obtener el archivo", http.StatusBadRequest)
			return
		}
		defer file.Close()
		
		// Validar tipo de archivo
		allowedExtensions := map[string]bool{
			".pdf":  true,
			".doc":  true,
			".docx": true,
			".txt":  true,
			".rtf":  true,
		}
		
		ext := filepath.Ext(fileHeader.Filename)
		if !allowedExtensions[ext] {
			http.Error(w, "Tipo de archivo no permitido", http.StatusBadRequest)
			return
		}
		
		// Obtener el nombre del bucket de las variables de entorno
		bucketName := os.Getenv("GOOGLE_CLOUD_BUCKET_NAME")
		if bucketName == "" {
			http.Error(w, "Configuración de Cloud Storage no disponible", http.StatusInternalServerError)
			return
		}
		
		// Generar un nombre único para el archivo en Cloud Storage
		objectName := filepath.Join("articles", time.Now().Format("20060102150405_"), fileHeader.Filename)
		
		// Crear el cliente de Cloud Storage
		ctx := context.Background()
		storageManager, err := utils.NewCloudStorageManager(ctx, bucketName)
		if err != nil {
			http.Error(w, "Error al inicializar Cloud Storage", http.StatusInternalServerError)
			return
		}
		defer storageManager.Client.Close()
		
		// Subir el archivo a Cloud Storage
		contentType := "application/octet-stream" // Tipo de contenido por defecto
		if ext == ".pdf" {
			contentType = "application/pdf"
		} else if ext == ".txt" {
			contentType = "text/plain"
		} else if ext == ".doc" {
			contentType = "application/msword"
		} else if ext == ".docx" {
			contentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
		}
		
		err = storageManager.UploadFile(objectName, file, contentType)
		if err != nil {
			http.Error(w, "Error al subir archivo a Cloud Storage", http.StatusInternalServerError)
			return
		}
		
		// Guardar la referencia del artículo en la base de datos
		article := &models.Article{
			Title:       title,
			Author:      author,
			Description: description,
			FilePath:    objectName, // Guardar la ruta en Cloud Storage
			UserID:      userID,
		}
		
		err = models.CreateArticle(article)
		if err != nil {
			// Si falla al guardar en la db, eliminar el archivo de Cloud Storage
			storageManager.DeleteFile(objectName)
			http.Error(w, "Error al guardar artículo en la base de datos", http.StatusInternalServerError)
			return
		}
		
		http.Redirect(w, r, "/user/my-articles", http.StatusFound)
	}
}

// MyArticlesHandler maneja la vista de artículos del usuario
func MyArticlesHandler(w http.ResponseWriter, r *http.Request) {
	session, err := Store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "Error al obtener sesión", http.StatusInternalServerError)
		return
	}

	userID, ok := session.Values["user_id"].(int)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	articles, err := models.GetArticlesByUser(userID)
	if err != nil {
		http.Error(w, "Error al obtener artículos del usuario", http.StatusInternalServerError)
		return
	}

	data := struct {
		Articles []models.Article
	}{
		Articles: articles,
	}

	tmpl := template.Must(template.ParseFiles("templates/my_articles.html"))
	tmpl.Execute(w, data)
}

// EditArticleHandler maneja la edición de un artículo existente
func EditArticleHandler(w http.ResponseWriter, r *http.Request) {
	session, err := Store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "Error al obtener sesión", http.StatusInternalServerError)
		return
	}

	userID, ok := session.Values["user_id"].(int)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	// Obtener el ID del artículo de la URL
	vars := mux.Vars(r)
	articleIDStr := vars["id"]
	
	// Convertir el ID a entero para la consulta SQL
	articleID := 0
	fmt.Sscanf(articleIDStr, "%d", &articleID)
	
	// Determinar el driver de base de datos para usar los placeholders correctos
	driver := "postgres"
	if os.Getenv("TEST_DB") == "sqlite" {
		driver = "sqlite3"
	}
	
	var query string
	if driver == "sqlite3" {
		query = `SELECT id, title, author, description, file_path, user_id 
		         FROM articles 
		         WHERE id=? AND user_id=?`
	} else {
		query = `SELECT id, title, author, description, file_path, user_id 
		         FROM articles 
		         WHERE id=$1 AND user_id=$2`
	}
	
	var article models.Article
	err = models.DB.QueryRow(query, articleID, userID).Scan(
		&article.ID, &article.Title, &article.Author, &article.Description, &article.FilePath, &article.UserID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Artículo no encontrado o no tienes permiso para editarlo", http.StatusForbidden)
			return
		}
		http.Error(w, "Error al obtener artículo", http.StatusInternalServerError)
		return
	}

	if r.Method == "GET" {
		// Mostrar formulario de edición
		user, err := models.GetUserByID(userID)
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusUnauthorized)
			return
		}
		
		data := struct {
			Article models.Article
			User    *models.User
		}{
			Article: article,
			User:    user,
		}

		tmpl := template.Must(template.ParseFiles("templates/edit_article.html"))
		tmpl.Execute(w, data)
		return
	}

	if r.Method == "POST" {
		// Procesar actualización del artículo
		title := r.FormValue("title")
		author := r.FormValue("author")
		description := r.FormValue("description")

		// Validar que el artículo pertenece al usuario
		if article.UserID != userID {
			http.Error(w, "No tienes permiso para editar este artículo", http.StatusForbidden)
			return
		}

		// Actualizar el artículo en la base de datos
		article.Title = title
		article.Author = author
		article.Description = description
		
		err = models.UpdateArticle(&article)
		if err != nil {
			http.Error(w, "Error al actualizar artículo", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/user/my-articles", http.StatusFound)
	}
}