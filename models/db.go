package models

import (
	"database/sql"
	"log"
	"os"

	"av-cloud/utils"

	_ "github.com/lib/pq"   // PostgreSQL driver
	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// User representa un usuario del sistema
type User struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Role     string `json:"role"` // 'user' o 'admin'
}

// Article representa un artículo
type Article struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Description string `json:"description"`
	FilePath    string `json:"file_path"`
	UserID      int    `json:"user_id"`
	UserName    string `json:"user_name"`
	CreatedAt   string `json:"created_at"`
}

// InitDB inicializa la conexión a la base de datos
func InitDB() {
	var err error
	// Usar variable de entorno para la cadena de conexión
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		// Valor por defecto para desarrollo
		connStr = "postgres://postgres:postgres@localhost/avcloud?sslmode=disable"
	}
	
	// Determinar driver según la cadena de conexión
	driver := "postgres"
	if os.Getenv("TEST_DB") == "sqlite" {
		driver = "sqlite3"
		connStr = "./test.db"  // Usar SQLite para pruebas unitarias
	}
	
	DB, err = sql.Open(driver, connStr)
	if err != nil {
		log.Fatal("Error al abrir la conexión a la base de datos:", err)
	}

	// Probar la conexión
	if err = DB.Ping(); err != nil {
		log.Fatal("Error al hacer ping a la base de datos:", err)
	}

	// Crear tablas si no existen
	createTables()
}

// createTables crea las tablas necesarias en la base de datos
func createTables() {
	driver := "postgres"
	if os.Getenv("TEST_DB") == "sqlite" {
		driver = "sqlite3"
	}
	
	var userTable, articleTable, insertAdmin string
	
	if driver == "sqlite3" {
		// Crear tabla de usuarios para SQLite
		userTable = `
			CREATE TABLE IF NOT EXISTS users (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				email TEXT UNIQUE NOT NULL,
				password TEXT NOT NULL,
				name TEXT NOT NULL,
				role TEXT NOT NULL DEFAULT 'user',
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			);
		`

		// Crear tabla de artículos para SQLite
		articleTable = `
			CREATE TABLE IF NOT EXISTS articles (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				title TEXT NOT NULL,
				author TEXT NOT NULL,
				description TEXT,
				file_path TEXT,
				user_id INTEGER,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY (user_id) REFERENCES users (id)
			);
		`

		// Insertar usuario administrador por defecto si no existe para SQLite
		insertAdmin = `
			INSERT OR IGNORE INTO users (email, password, name, role) 
			VALUES ('admin@admin.com', 'admin123', 'Administrador', 'admin');
		`
	} else {
		// Crear tabla de usuarios para PostgreSQL
		userTable = `
			CREATE TABLE IF NOT EXISTS users (
				id SERIAL PRIMARY KEY,
				email VARCHAR(255) UNIQUE NOT NULL,
				password VARCHAR(255) NOT NULL,
				name VARCHAR(255) NOT NULL,
				role VARCHAR(50) NOT NULL DEFAULT 'user'
			);
		`

		// Crear tabla de artículos para PostgreSQL
		articleTable = `
			CREATE TABLE IF NOT EXISTS articles (
				id SERIAL PRIMARY KEY,
				title VARCHAR(255) NOT NULL,
				author VARCHAR(255) NOT NULL,
				description TEXT,
				file_path VARCHAR(255),
				user_id INTEGER REFERENCES users(id),
				created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
			);
		`

		// Insertar usuario administrador por defecto si no existe para PostgreSQL
		insertAdmin = `
			INSERT INTO users (email, password, name, role) 
			SELECT 'admin@admin.com', 'admin123', 'Administrador', 'admin'
			WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = 'admin@admin.com');
		`
	}

	_, err := DB.Exec(userTable)
	if err != nil {
		log.Fatal("Error al crear la tabla de usuarios:", err)
	}

	_, err = DB.Exec(articleTable)
	if err != nil {
		log.Fatal("Error al crear la tabla de artículos:", err)
	}

	_, err = DB.Exec(insertAdmin)
	if err != nil {
		log.Println("Error al insertar usuario administrador:", err)
	} else {
		log.Println("Usuario administrador creado exitosamente o ya existente")
	}
}

// GetUserByEmail busca un usuario por su email
func GetUserByEmail(email string) (*User, error) {
	u := &User{}

	err := DB.QueryRow("SELECT id, email, password, name, role FROM users WHERE email=?", email).Scan(
		&u.ID, &u.Email, &u.Password, &u.Name, &u.Role,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// CreateUser crea un nuevo usuario
func CreateUser(email, password, name, role string) error {
	// Encriptar la contraseña
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return err
	}

	_, err = DB.Exec("INSERT INTO users (email, password, name, role) VALUES (?, ?, ?, ?)",
		email, hashedPassword, name, role)
	return err
}

// UpdateUserRole actualiza el rol de un usuario
func UpdateUserRole(userID int, role string) error {
	_, err := DB.Exec("UPDATE users SET role=? WHERE id=?", role, userID)
	return err
}

// GetUserByID busca un usuario por su ID
func GetUserByID(id int) (*User, error) {
	u := &User{}

	err := DB.QueryRow("SELECT id, email, password, name, role FROM users WHERE id=?", id).Scan(
		&u.ID, &u.Email, &u.Password, &u.Name, &u.Role,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// GetAllArticles obtiene todos los artículos con el nombre del usuario
func GetAllArticles() ([]Article, error) {
	rows, err := DB.Query(`
		SELECT a.id, a.title, a.author, a.description, a.file_path, a.user_id, u.name, a.created_at
		FROM articles a
		JOIN users u ON a.user_id = u.id
		ORDER BY a.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []Article
	for rows.Next() {
		a := Article{}
		err := rows.Scan(&a.ID, &a.Title, &a.Author, &a.Description, &a.FilePath, &a.UserID, &a.UserName, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, nil
}

// GetArticlesByUser obtiene los artículos de un usuario específico
func GetArticlesByUser(userID int) ([]Article, error) {
	rows, err := DB.Query(`
		SELECT a.id, a.title, a.author, a.description, a.file_path, a.user_id, u.name, a.created_at
		FROM articles a
		JOIN users u ON a.user_id = u.id
		WHERE a.user_id=?
		ORDER BY a.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []Article
	for rows.Next() {
		a := Article{}
		err := rows.Scan(&a.ID, &a.Title, &a.Author, &a.Description, &a.FilePath, &a.UserID, &a.UserName, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, nil
}

// CreateArticle crea un nuevo artículo
func CreateArticle(article *Article) error {
	_, err := DB.Exec(`
		INSERT INTO articles (title, author, description, file_path, user_id) 
		VALUES (?, ?, ?, ?, ?)
	`,
		article.Title, article.Author, article.Description, article.FilePath, article.UserID,
	)
	return err
}

// UpdateArticle actualiza un artículo existente
func UpdateArticle(article *Article) error {
	// Determinar el driver de base de datos para usar los placeholders correctos
	driver := "postgres"
	if os.Getenv("TEST_DB") == "sqlite" {
		driver = "sqlite3"
	}
	
	var query string
	if driver == "sqlite3" {
		query = `UPDATE articles SET title=?, author=?, description=? WHERE id=? AND user_id=?`
	} else {
		query = `UPDATE articles SET title=$1, author=$2, description=$3 WHERE id=$4 AND user_id=$5`
	}
	
	_, err := DB.Exec(query, article.Title, article.Author, article.Description, article.ID, article.UserID)
	return err
}