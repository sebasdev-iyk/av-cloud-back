# Aplicación Web para Exposición de Artículos

## Descripción del Proyecto

Esta es una aplicación web desarrollada en Go que permite la exposición y administración de artículos académicos o informativos. La aplicación utiliza servicios de Google Cloud Platform incluyendo App Engine, Cloud SQL y Cloud Storage.

## Características

- **Página Principal**: Título, explicación de la página y visualización de artículos en cuadros con información como el nombre del artículo e integrantes
- **Vista de Artículo**: Vista previa del artículo, nombre, integrantes, posibilidad de descargar el artículo
- **Sistema de Login**: Login para usuarios y panel de administrador (sin registro público)
- **Panel de Administrador**: Opción para crear y administrar cuentas de usuario
- **Panel de Usuario**: Opción para subir artículos con todos sus datos y vista de sus artículos para edición

## Cómo Usar la Página Web

### Acceso a la Aplicación
1. Accede a la URL de la aplicación desplegada en Google App Engine
2. Verás la página principal con una introducción al sitio y los artículos disponibles

### Navegación General
- **Página Principal**: Muestra una visión general del sitio y la lista de artículos disponibles
- **Vista de Artículo**: Haz clic en cualquier artículo para ver su contenido detallado, información de los autores y opciones de descarga
- **Login**: Accede al sistema a través del enlace de inicio de sesión en la esquina superior derecha

### Para Usuarios Registrados
1. **Iniciar Sesión**: Usa tus credenciales para acceder al panel de usuario
2. **Subir Artículos**: En el panel de usuario, encontrarás un formulario para subir nuevos artículos
3. **Gestionar Artículos**: Accede a la sección "Mis Artículos" para ver, editar o gestionar los artículos que has subido

### Para Administradores
1. **Iniciar Sesión**: Usa tus credenciales de administrador
2. **Panel de Administrador**: Accede a funcionalidades especiales como la gestión de usuarios y artículos
3. **Gestión de Usuarios**: Crea y administra cuentas de usuario desde la sección correspondiente

### Cierre de Sesión
- Siempre puedes cerrar sesión a través del enlace en la esquina superior derecha cuando hayas terminado

## Tecnologías Utilizadas

- Lenguaje de programación: Go
- Plataforma: Google Cloud Platform
  - App Engine (hosting)
  - Cloud SQL (base de datos)
  - Cloud Storage (almacenamiento de archivos)