# Aplicación Web para Exposición de Artículos

## Descripción del Proyecto

Este proyecto es una aplicación web desarrollada en Go que permite la exposición y administración de artículos académicos o informativos. La aplicación utiliza servicios de Google Cloud Platform incluyendo App Engine, Cloud SQL y Cloud Storage.

## Características

- **Página Principal**: Título, explicación de la página y visualización de artículos en cuadros con información como el nombre del artículo e integrantes
- **Vista de Artículo**: Vista previa del artículo, nombre, integrantes, posibilidad de descargar el artículo
- **Sistema de Login**: Login para usuarios y panel de administrador (sin registro público)
- **Panel de Administrador**: Opción para crear y administrar cuentas de usuario
- **Panel de Usuario**: Opción para subir artículos con todos sus datos y vista de sus artículos para edición

## Tecnologías Utilizadas

- Lenguaje de programación: Go
- Plataforma: Google Cloud Platform
  - App Engine (hosting)
  - Cloud SQL (base de datos)
  - Cloud Storage (almacenamiento de archivos)

## Estado del Proyecto

Este proyecto se encuentra en fase de desarrollo. A continuación se detallan los pasos planificados para su implementación:

1. ~~Configuración del proyecto en Google Cloud~~
2. ~~Preparar el entorno de desarrollo~~
3. ~~Implementar autenticación~~
4. ~~Configurar Cloud SQL~~
5. ~~Configurar Cloud Storage~~
6. ~~Desarrollar vistas de usuario~~
7. Desarrollar panel de administrador
8. Implementar funcionalidades de usuario
9. Implementar la interfaz de usuario
10. Desplegar en App Engine
11. Configurar dominio y seguridad

## Estructura del Proyecto

```
av-cloud/
├── main.go                 # Punto de entrada de la aplicación
├── go.mod                  # Dependencias del módulo Go
├── app.yaml                # Configuración para App Engine
├── Dockerfile              # Configuración para contenedorización
├── cloudbuild.yaml         # Configuración para Google Cloud Build
├── handlers/               # Controladores para las rutas HTTP
│   ├── auth.go             # Manejo de autenticación
│   ├── user.go             # Rutas para usuarios
│   └── admin.go            # Rutas para administradores
├── models/                 # Modelos de datos y lógica de base de datos
│   └── db.go               # Modelo de usuario/artículo y conexión a DB
├── utils/                  # Funciones de utilidad
│   ├── cloud_storage.go    # Funciones para manejo de Cloud Storage
│   └── security.go         # Funciones de seguridad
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

## Variables de Entorno

- `GOOGLE_CLOUD_PROJECT`: ID del proyecto en Google Cloud
- `GOOGLE_CLOUD_BUCKET_NAME`: Nombre del bucket en Cloud Storage
- `DATABASE_URL`: Cadena de conexión a la base de datos
- `SESSION_KEY`: Llave para firmar las sesiones (debe tener al menos 32 caracteres)
- `PORT`: Puerto en el que correrá la aplicación (por defecto 8080)

## Despliegue en Google App Engine

### Requisitos previos

1. Tener instalado Google Cloud SDK
2. Haber iniciado sesión con `gcloud auth login`
3. Haber configurado el proyecto con `gcloud config set project PROJECT_ID`
4. Tener habilitadas las APIs de App Engine, Cloud Storage y Cloud SQL
5. Contar con un bucket en Cloud Storage para almacenar los artículos
6. Tener configurada una instancia de Cloud SQL si se va a usar PostgreSQL

### Variables de entorno

Antes de desplegar, debes configurar las siguientes variables en `app.yaml`:

- `GOOGLE_CLOUD_PROJECT`: ID del proyecto en Google Cloud
- `GOOGLE_CLOUD_BUCKET_NAME`: Nombre del bucket en Cloud Storage
- `DATABASE_URL`: Cadena de conexión a la base de datos
- `SESSION_KEY`: Llave para firmar las sesiones (debe tener al menos 32 caracteres)

### Despliegue

#### Opción 1: Despliegue interactivo con script

1. Asegúrate de tener instalado `gcloud` y haber iniciado sesión
2. Ejecuta el script de despliegue:
```bash
./deploy.sh
```
Este script te pedirá los valores requeridos y actualizará temporalmente el archivo `app.yaml` antes del despliegue.

#### Opción 2: Despliegue con variables de entorno predefinidas

1. Define las variables de entorno en tu sistema:
```bash
export GOOGLE_CLOUD_PROJECT_ID="tu-project-id"
export GOOGLE_CLOUD_BUCKET_NAME="tu-bucket-name"
export DATABASE_URL="tu-cadena-de-conexion-a-la-base-de-datos"
export SESSION_KEY="tu-llave-segura-de-al-menos-32-caracteres"
```

2. Ejecuta el script de despliegue:
```bash
./deploy_with_env_vars.sh
```

#### Opción 3: Despliegue directo (manual)

1. Actualiza manualmente los valores en `app.yaml`
2. Ejecuta el comando:
```bash
gcloud app deploy
```

#### Opción 4: Despliegue con Cloud Build (contenedorizado)

```bash
gcloud builds submit --config cloudbuild.yaml .
```

#### Opción 5: Despliegue con Docker directamente

1. Construir la imagen (reemplaza PROJECT_ID con tu ID real):
```bash
docker build -t gcr.io/PROJECT_ID/av-cloud-app .
```

2. Subir la imagen:
```bash
docker push gcr.io/PROJECT_ID/av-cloud-app
```

3. Desplegar a App Engine:
```bash
gcloud app deploy --image-url=gcr.io/PROJECT_ID/av-cloud-app
```

### Configuración de base de datos

La aplicación soporta PostgreSQL (Cloud SQL) y SQLite. Para producción en App Engine, se recomienda usar Cloud SQL con conexión a través de socket de Cloud SQL. La cadena de conexión debe tener el siguiente formato:

```
postgres://user:password@/database_name?host=/cloudsql/project:region:instance
```

### Configuración de Cloud Storage

Asegúrate de haber creado un bucket para almacenar los artículos y tener los permisos adecuados configurados.

## Contexto para IA

Cuando se realicen preguntas específicas sobre este proyecto a un asistente de IA, se debe proporcionar este archivo README.md como contexto para que el asistente tenga toda la información necesaria sobre el proyecto, sus objetivos, tecnologías utilizadas y el estado actual del desarrollo. Cada vez que se complete un paso del desarrollo, este README.md debe actualizarse para reflejar el progreso actual del proyecto.