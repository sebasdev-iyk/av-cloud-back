# Usa una imagen base de Go para compilar la aplicación
FROM golang:1.21-alpine AS builder

# Establece el directorio de trabajo dentro del contenedor
WORKDIR /app

# Copia los archivos go.mod y go.sum al directorio de trabajo
COPY go.mod go.sum ./

# Descarga las dependencias de Go
RUN go mod download

# Copia el código fuente al directorio de trabajo
COPY . .

# Compila la aplicación
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Usa una imagen base ligera para la imagen final
FROM alpine:latest

# Instala ca-certificates para conectarse a servicios externos
RUN apk --no-cache add ca-certificates

# Establece el directorio de trabajo
WORKDIR /root/

# Copia el binario compilado desde la etapa del builder
COPY --from=builder /app/main .

# Copia los directorios necesarios
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Expone el puerto que usará la aplicación
EXPOSE 8080

# Comando para ejecutar la aplicación
CMD ["./main"]