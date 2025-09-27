package utils

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

// CloudStorageManager gestiona operaciones con Cloud Storage
type CloudStorageManager struct {
	Client     *storage.Client
	bucketName string
}

// NewCloudStorageManager crea un nuevo gestor de Cloud Storage
func NewCloudStorageManager(ctx context.Context, bucketName string, opts ...option.ClientOption) (*CloudStorageManager, error) {
	client, err := storage.NewClient(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("error al crear cliente de Cloud Storage: %v", err)
	}

	return &CloudStorageManager{
		Client:     client,
		bucketName: bucketName,
	}, nil
}

// UploadFile sube un archivo a Cloud Storage
func (csm *CloudStorageManager) UploadFile(objectName string, file io.Reader, contentType string) error {
	ctx := context.Background()
	
	// Crear un objeto en el bucket
	wc := csm.Client.Bucket(csm.bucketName).Object(objectName).NewWriter(ctx)
	
	// Establecer el tipo de contenido
	if contentType != "" {
		wc.ObjectAttrs.ContentType = contentType
	}
	
	// Subir el archivo
	if _, err := io.Copy(wc, file); err != nil {
		return fmt.Errorf("error al copiar archivo: %v", err)
	}
	
	// Cerrar el escritor
	if err := wc.Close(); err != nil {
		return fmt.Errorf("error al cerrar escritor: %v", err)
	}

	log.Printf("Archivo %v subido a %v.", objectName, csm.bucketName)
	return nil
}

// DownloadFile descarga un archivo desde Cloud Storage
func (csm *CloudStorageManager) DownloadFile(objectName string, dest io.Writer) error {
	ctx := context.Background()
	
	// Obtener el objeto del bucket
	rc, err := csm.Client.Bucket(csm.bucketName).Object(objectName).NewReader(ctx)
	if err != nil {
		return fmt.Errorf("error al crear lector: %v", err)
	}
	defer rc.Close()

	if _, err := io.Copy(dest, rc); err != nil {
		return fmt.Errorf("error al copiar contenido: %v", err)
	}

	log.Printf("Archivo %v descargado de %v.", objectName, csm.bucketName)
	return nil
}

// DeleteFile elimina un archivo de Cloud Storage
func (csm *CloudStorageManager) DeleteFile(objectName string) error {
	ctx := context.Background()
	
	// Eliminar el objeto del bucket
	if err := csm.Client.Bucket(csm.bucketName).Object(objectName).Delete(ctx); err != nil {
		return fmt.Errorf("error al eliminar archivo: %v", err)
	}

	log.Printf("Archivo %v eliminado de %v.", objectName, csm.bucketName)
	return nil
}

// FileExists verifica si un archivo existe en Cloud Storage
func (csm *CloudStorageManager) FileExists(objectName string) (bool, error) {
	ctx := context.Background()
	
	// Intentar obtener los atributos del objeto
	_, err := csm.Client.Bucket(csm.bucketName).Object(objectName).Attrs(ctx)
	if err != nil {
		if err == storage.ErrObjectNotExist {
			return false, nil
		}
		return false, fmt.Errorf("error al verificar existencia del archivo: %v", err)
	}
	
	return true, nil
}

// GetFileURL obtiene una URL firmada para acceder al archivo (opcional)
func (csm *CloudStorageManager) GetFileURL(objectName string, duration time.Duration) (string, error) {
	// Generar URL firmada para acceso temporal
	signedURL, err := csm.Client.Bucket(csm.bucketName).SignedURL(objectName, &storage.SignedURLOptions{
		Scheme: storage.SigningSchemeV4,
		Method: "GET",
		Expires: time.Now().Add(duration),
	})
	
	if err != nil {
		return "", fmt.Errorf("error al generar URL firmada: %v", err)
	}
	
	return signedURL, nil
}

// Subir archivo a Cloud Storage (función de conveniencia)
func UploadFileToCloudStorage(bucketName, objectName string, file io.Reader) error {
	ctx := context.Background()
	
	client, err := storage.NewClient(ctx)
	if err != nil {
		return fmt.Errorf("error al crear cliente de Cloud Storage: %v", err)
	}
	defer client.Close()

	wc := client.Bucket(bucketName).Object(objectName).NewWriter(ctx)
	if _, err = io.Copy(wc, file); err != nil {
		return fmt.Errorf("error al copiar archivo: %v", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("error al cerrar escritor: %v", err)
	}

	log.Printf("Archivo %v subido a %v.", objectName, bucketName)
	return nil
}

// Descargar archivo desde Cloud Storage (función de conveniencia)
func DownloadFileFromCloudStorage(bucketName, objectName string, dest io.Writer) error {
	ctx := context.Background()
	
	client, err := storage.NewClient(ctx)
	if err != nil {
		return fmt.Errorf("error al crear cliente de Cloud Storage: %v", err)
	}
	defer client.Close()

	rc, err := client.Bucket(bucketName).Object(objectName).NewReader(ctx)
	if err != nil {
		return fmt.Errorf("error al crear lector: %v", err)
	}
	defer rc.Close()

	if _, err := io.Copy(dest, rc); err != nil {
		return fmt.Errorf("error al copiar contenido: %v", err)
	}

	log.Printf("Archivo %v descargado de %v.", objectName, bucketName)
	return nil
}