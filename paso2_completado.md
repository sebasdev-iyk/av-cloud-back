# Documentación del Paso 2: Preparación del Entorno de Desarrollo

## Resumen
Se ha completado la preparación del entorno de desarrollo para la aplicación web de exposición de artículos. Se ha creado la estructura básica del proyecto Go con todos los componentes necesarios para comenzar la implementación de las funcionalidades.

## Componentes Creados

### Estructura de Directorios
```
av-cloud/
├── main.go                 # Punto de entrada de la aplicación
├── go.mod                  # Dependencias del módulo Go
├── app.yaml                # Configuración para App Engine
├── .env                    # Variables de entorno (solo desarrollo)
├── handlers/               # Controladores para las rutas HTTP
│   ├── auth.go             # Manejo de autenticación
│   ├── user.go             # Rutas para usuarios
│   └── admin.go            # Rutas para administradores
├── models/                 # Modelos de datos y lógica de base de datos
│   └── db.go               # Modelo de usuario/artículo y conexión a DB
├── utils/                  # Funciones de utilidad
│   └── cloud_storage.go    # Funciones para manejo de Cloud Storage
├── templates/              # Plantillas HTML
│   ├── login.html          # Página de inicio de sesión
│   ├── home.html           # Página principal
│   ├── article.html        # Vista detallada de artículo
│   ├── user_dashboard.html # Panel de usuario
│   ├── upload.html         # Formulario de subida de artículos
│   ├── my_articles.html    # Artículos del usuario
│   ├── admin_dashboard.html# Panel de administrador
│   ├── admin_users.html    # Gestión de usuarios
│   └── admin_articles.html # Gestión de artículos
├── static/                 # Archivos estáticos (CSS, JS, imágenes)
│   ├── css/
│   ├── js/
│   └── images/
└── README.md
```

### Dependencias Configuradas
- gorilla/mux: Para manejo de rutas HTTP
- gorilla/sessions: Para manejo de sesiones de usuario
- lib/pq: Driver de PostgreSQL
- golang.org/x/crypto: Para funcionalidades de criptografía (bcrypt)
- google.golang.org/api: Para APIs de Google Cloud

### Variables de Entorno Configuradas
- `GOOGLE_CLOUD_PROJECT`: ID del proyecto en Google Cloud
- `GOOGLE_CLOUD_BUCKET_NAME`: Nombre del bucket en Cloud Storage
- `DATABASE_URL`: Cadena de conexión a la base de datos
- `SESSION_KEY`: Llave para firmar las sesiones
- `PORT`: Puerto en el que correrá la aplicación

## Pruebas Realizadas
- Compilación exitosa del proyecto
- Verificación de estructura de archivos
- Configuración de dependencias Go
- Preparación de archivos de plantilla HTML

## Estado Actual
La estructura del proyecto está completamente configurada y lista para comenzar con la implementación del Paso 3: Implementar autenticación.