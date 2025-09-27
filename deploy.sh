#!/bin/bash

# Script de despliegue para la aplicación av-cloud en Google App Engine

set -e  # Salir si hay un error

echo "Iniciando despliegue de la aplicación av-cloud..."

# Verificar que gcloud esté instalado
if ! command -v gcloud &> /dev/null; then
    echo "gcloud no está instalado. Por favor, instala Google Cloud SDK primero."
    exit 1
fi

# Verificar que estemos logueados
echo "Verificando autenticación con Google Cloud..."
gcloud auth list

# Permitir al usuario ingresar los valores para las variables de entorno
read -p "Ingrese su PROJECT_ID de Google Cloud: " PROJECT_ID
read -p "Ingrese el nombre de su BUCKET de Cloud Storage: " BUCKET_NAME
read -p "Ingrese la cadena de conexión a su base de datos (DATABASE_URL): " DATABASE_URL
read -s -p "Ingrese la llave de sesión (SESSION_KEY - debe tener al menos 32 caracteres): " SESSION_KEY
echo  # Nueva línea después de ocultar la entrada

# Validar que la llave de sesión tenga al menos 32 caracteres
if [ ${#SESSION_KEY} -lt 32 ]; then
    echo ""
    echo "Error: La SESSION_KEY debe tener al menos 32 caracteres."
    exit 1
fi

echo ""

# Actualizar el archivo app.yaml con los valores reales
echo "Actualizando archivo app.yaml con los valores proporcionados..."
sed -i "s/YOUR_PROJECT_ID/$PROJECT_ID/g" app.yaml
sed -i "s/YOUR_BUCKET_NAME/$BUCKET_NAME/g" app.yaml
sed -i "s|YOUR_DATABASE_CONNECTION_STRING|$DATABASE_URL|g" app.yaml
sed -i "s/your-very-secure-session-key-at-least-32-characters/$SESSION_KEY/g" app.yaml

# Configurar el proyecto en gcloud
echo "Configurando proyecto: $PROJECT_ID"
gcloud config set project $PROJECT_ID

# Verificar que el servicio de App Engine esté habilitado
echo "Verificando que App Engine esté habilitado..."
gcloud services enable appengine.googleapis.com

# Desplegar la aplicación
echo "Desplegando la aplicación..."
gcloud app deploy app.yaml --quiet

# Restaurar valores de ejemplo en app.yaml
echo "Restaurando valores de ejemplo en app.yaml..."
sed -i "s/$PROJECT_ID/YOUR_PROJECT_ID/g" app.yaml
sed -i "s/$BUCKET_NAME/YOUR_BUCKET_NAME/g" app.yaml
sed -i "s|$DATABASE_URL|YOUR_DATABASE_CONNECTION_STRING|g" app.yaml
sed -i "s/$SESSION_KEY/your-very-secure-session-key-at-least-32-characters/g" app.yaml

echo "¡Despliegue completado exitosamente!"
echo "La aplicación ahora está disponible en: https://$PROJECT_ID.appspot.com"