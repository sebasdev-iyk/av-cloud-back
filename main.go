package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"av-cloud/handlers"
	"av-cloud/models"
	"av-cloud/utils"

	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
	"google.golang.org/api/option"
	"google.golang.org/api/storage/v1"
)

var (
	// Key para firmar las sesiones
	key = []byte("mi-llave-secreta-32-caracteres")
	// Store para manejar las sesiones
	store = sessions.NewCookieStore(key)
	// Variable global para el cliente de Cloud Storage
	storageClient *storage.Service
)

func main() {
	// Configurar el contexto
	ctx := context.Background()
	
	// Obtener variables de entorno
	projectID := os.Getenv("GOOGLE_CLOUD_PROJECT")
	bucketName := os.Getenv("GOOGLE_CLOUD_BUCKET_NAME")
	
	if projectID == "" {
		log.Fatal("La variable de entorno GOOGLE_CLOUD_PROJECT es requerida")
	}
	
	if bucketName == "" {
		log.Fatal("La variable de entorno GOOGLE_CLOUD_BUCKET_NAME es requerida")
	}

	// Inicializar el cliente de Cloud Storage
	var err error
	storageClient, err = storage.NewService(ctx, option.WithScopes(storage.CloudPlatformScope))
	if err != nil {
		log.Fatalf("Error al inicializar el cliente de Cloud Storage: %v", err)
	}

	// Inicializar el router
	r := mux.NewRouter()

	// Rutas públicas
	r.HandleFunc("/", handlers.HomeHandler).Methods("GET")
	r.HandleFunc("/articulo/{id}", handlers.ArticleHandler).Methods("GET")
	r.HandleFunc("/login", handlers.LoginHandler).Methods("GET", "POST")
	r.HandleFunc("/logout", handlers.LogoutHandler).Methods("GET")
	r.HandleFunc("/register", handlers.RegisterHandler).Methods("GET", "POST")  // Solo para desarrollo

	// Rutas protegidas para usuarios
	userRoutes := r.PathPrefix("/user").Subrouter()
	userRoutes.Use(authMiddleware)
	userRoutes.HandleFunc("/", handlers.UserDashboardHandler).Methods("GET")
	userRoutes.HandleFunc("/upload", handlers.UploadHandler).Methods("GET", "POST")
	userRoutes.HandleFunc("/my-articles", handlers.MyArticlesHandler).Methods("GET")
	userRoutes.HandleFunc("/edit-article/{id}", handlers.EditArticleHandler).Methods("GET", "POST")

	// Rutas protegidas para administradores
	adminRoutes := r.PathPrefix("/admin").Subrouter()
	adminRoutes.Use(authMiddleware)
	adminRoutes.Use(adminMiddleware)
	adminRoutes.HandleFunc("/", handlers.AdminDashboardHandler).Methods("GET")
	adminRoutes.HandleFunc("/users", handlers.AdminUsersHandler).Methods("GET", "POST")
	adminRoutes.HandleFunc("/articles", handlers.AdminArticlesHandler).Methods("GET")

	// Servir archivos estáticos
	fs := http.FileServer(http.Dir("./static/"))
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", fs))

	// Inicializar la base de datos
	models.InitDB()

	// Añadir middleware de seguridad
	secureRouter := utils.SecurityHeaders(r)

	// Iniciar el servidor
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Servidor iniciando en el puerto %sn", port)
	log.Fatal(http.ListenAndServe(":"+port, secureRouter))
}

// Middleware para autenticación
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := store.Get(r, "session-name")
		if err != nil {
			http.Error(w, "Error al obtener la sesión", http.StatusInternalServerError)
			return
		}

		// Verificar si el usuario está autenticado
		if auth, ok := session.Values["authenticated"].(bool); !ok || !auth {
			// Redirigir al login si no está autenticado, excepto para ciertas rutas
			if r.URL.Path != "/login" && r.URL.Path != "/register" {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

// Middleware para verificar permisos de administrador
func adminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := store.Get(r, "session-name")
		if err != nil {
			http.Error(w, "Error al obtener la sesión", http.StatusInternalServerError)
			return
		}

		// Verificar si el usuario es administrador
		if admin, ok := session.Values["admin"].(bool); !ok || !admin {
			http.Error(w, "Acceso no autorizado. Se requieren permisos de administrador.", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}