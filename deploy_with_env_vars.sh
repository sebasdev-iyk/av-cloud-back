#!/bin/bash

# Script de despliegue para la aplicación av-cloud en Google App Engine usando variables de entorno

set -e  # Salir si hay un error

echo "Iniciando despliegue de la aplicación av-cloud..."

# Verificar que las variables de entorno estén definidas
if [ -z "$GOOGLE_CLOUD_PROJECT_ID" ] || [ -z "$GOOGLE_CLOUD_BUCKET_NAME" ] || [ -z "$DATABASE_URL" ] || [ -z "$SESSION_KEY" ]; then
    echo "Error: Una o más variables de entorno requeridas no están definidas."
    echo "Por favor, define las siguientes variables de entorno:"
    echo "  GOOGLE_CLOUD_PROJECT_ID"
    echo "  GOOGLE_CLOUD_BUCKET_NAME"
    echo "  DATABASE_URL"
    echo "  SESSION_KEY (debe tener al menos 32 caracteres)"
    exit 1
fi

# Validar que la llave de sesión tenga al menos 32 caracteres
if [ ${#SESSION_KEY} -lt 32 ]; then
    echo "Error: La SESSION_KEY debe tener al menos 32 caracteres."
    exit 1
fi

# Verificar que gcloud esté instalado
if ! command -v gcloud &> /dev/null; then
    echo "gcloud no está instalado. Por favor, instala Google Cloud SDK primero."
    exit 1
fi

# Crear una copia temporal de app.yaml con las variables reales
echo "Creando copia temporal de app.yaml con las variables reales..."
cp app.yaml app.yaml.tmp

# Reemplazar las variables de entorno en la copia temporal
sed -i "s/YOUR_PROJECT_ID/$GOOGLE_CLOUD_PROJECT_ID/g" app.yaml.tmp
sed -i "s/YOUR_BUCKET_NAME/$GOOGLE_CLOUD_BUCKET_NAME/g" app.yaml.tmp
sed -i "s|YOUR_DATABASE_CONNECTION_STRING|$DATABASE_URL|g" app.yaml.tmp
sed -i "s/your-very-secure-session-key-at-least-32-characters/$SESSION_KEY/g" app.yaml.tmp

# Configurar el proyecto en gcloud
echo "Configurando proyecto: $GOOGLE_CLOUD_PROJECT_ID"
gcloud config set project $GOOGLE_CLOUD_PROJECT_ID

# Verificar que el servicio de App Engine esté habilitado
echo "Verificando que App Engine esté habilitado..."
gcloud services enable appengine.googleapis.com

# Desplegar la aplicación con la copia temporal
echo "Desplegando la aplicación..."
gcloud app deploy app.yaml.tmp --quiet

# Eliminar la copia temporal
rm app.yaml.tmp

echo "¡Despliegue completado exitosamente!"
echo "La aplicación ahora está disponible en: https://$GOOGLE_CLOUD_PROJECT_ID.appspot.com"