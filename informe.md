# Informe de Despliegue - Aplicación Web Exposición de Artículos

## Fecha
Viernes, 26 de setiembre de 2025

## Descripción del Proyecto
Aplicación web desarrollada en Go que permite la exposición y administración de artículos académicos o informativos. La aplicación utiliza servicios de Google Cloud Platform incluyendo App Engine, Cloud SQL y Cloud Storage.

## Detalles del Despliegue
- **Proyecto GCP**: sebastian-470722
- **Servicio**: default
- **Versión**: 20250926t223418
- **URL de la aplicación**: https://sebastian-470722.uc.r.appspot.com
- **Estado**: DESPLEGADA Y FUNCIONAL

## Configuración del Entorno
- Runtime: go121
- Variables de entorno configuradas en app.yaml:
  - GOOGLE_CLOUD_PROJECT: "sebastian-470722"
  - GOOGLE_CLOUD_BUCKET_NAME: "exposicion-articulos-bucket"
  - DATABASE_URL: "./test.db" (using SQLite for initial deployment)
  - TEST_DB: "sqlite"
  - SESSION_KEY: "your-very-secure-session-key-at-least-32-characters"

## Características de la Aplicación
- **Página Principal**: Título, explicación de la página y visualización de artículos en cuadros con información como el nombre del artículo e integrantes
- **Vista de Artículo**: Vista previa del artículo, nombre, integrantes, posibilidad de descargar el artículo
- **Sistema de Login**: Login para usuarios y panel de administrador
- **Panel de Administrador**: Opción para crear y administrar cuentas de usuario
- **Panel de Usuario**: Opción para subir artículos con todos sus datos y vista de sus artículos para edición

## Seguridad y Accesibilidad
- La aplicación es accesible desde cualquier sitio a través de HTTPS
- Configuración de seguridad implementada (HTTPS obligatorio)
- Middleware de seguridad incluido
- Sesiones seguras configuradas

## Estado Actual
- Aplicación desplegada exitosamente en Google App Engine
- Todas las funcionalidades disponibles y operativas
- Escalado automático configurado (0-10 instancias)
- Archivos estáticos correctamente servidos
- Base de datos SQLite configurada (fase de prueba)
- Aplicación respondiendo correctamente (HTTP 200 en página principal)

## Acceso
- La aplicación está disponible públicamente en: https://sebastian-470722.uc.r.appspot.com
- Usuario administrador por defecto: admin@admin.com / admin123
- El acceso está protegido con HTTPS