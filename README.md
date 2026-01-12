# Message Meta Connector

API REST desarrollada en Go para enviar mensajes de WhatsApp a través de la API de Meta (Facebook). Esta aplicación actúa como un intermediario que recibe solicitudes de mensajes y las envía a la API oficial de WhatsApp Business.

## 📋 Características

- Envío de mensajes de WhatsApp usando templates
- Integración con la API de Meta (WhatsApp Business API)
- API REST con Gin Framework
- Soporte para múltiples parámetros en templates
- Validación de requests
- Manejo de errores robusto

## 🚀 Requisitos

- Go 1.23 o superior
- Docker (opcional, para ejecutar con contenedores)
- Cuenta de WhatsApp Business API con:
  - URL de la API de Meta
  - Phone Number ID
  - Access Token

## ⚙️ Variables de Entorno

Crea un archivo `.env` en la raíz del proyecto con las siguientes variables:

```env
# Puerto del servidor
PORT=8080

# Entorno de ejecución (development, production)
APP_ENV=development

# URL base de la API de WhatsApp (Meta)
WHATSAPP_API_URL=https://graph.facebook.com/v18.0

# ID del número de teléfono de WhatsApp Business
WHATSAPP_PHONE_NUMBER_ID=tu_phone_number_id

# Token de acceso de WhatsApp Business API
WHATSAPP_ACCESS_TOKEN=tu_access_token
```

### Ejemplo de `.env`

```env
PORT=8080
APP_ENV=development
WHATSAPP_API_URL=https://graph.facebook.com/v18.0
WHATSAPP_PHONE_NUMBER_ID=123456789012345
WHATSAPP_ACCESS_TOKEN=EAABwzLixnjYBO7ZC...
```

## 📦 Instalación y Ejecución Local

### 1. Clonar el repositorio

```bash
git clone <repository-url>
cd msg-meta-conn
```

### 2. Instalar dependencias

```bash
go mod download
```

### 3. Configurar variables de entorno

Crea un archivo `.env` con las variables mencionadas anteriormente.

### 4. Ejecutar la aplicación

```bash
go run cmd/api/main.go
```

La aplicación estará disponible en `http://localhost:8080`

## 🐳 Docker

### Construir la imagen

```bash
docker build -t msg-meta-conn .
```

### Ejecutar el contenedor

#### Opción 1: Usando archivo .env

```bash
docker run --env-file .env -p 8080:8080 msg-meta-conn
```

#### Opción 2: Pasando variables de entorno directamente

```bash
docker run \
  -e PORT=8080 \
  -e APP_ENV=production \
  -e WHATSAPP_API_URL=https://graph.facebook.com/v18.0 \
  -e WHATSAPP_PHONE_NUMBER_ID=tu_phone_number_id \
  -e WHATSAPP_ACCESS_TOKEN=tu_access_token \
  -p 8080:8080 \
  msg-meta-conn
```

#### Opción 3: Usando docker-compose

Crea un archivo `docker-compose.yml`:

```yaml
version: '3.8'

services:
  msg-meta-conn:
    build: .
    ports:
      - "8080:8080"
    env_file:
      - .env
    restart: unless-stopped
```

Luego ejecuta:

```bash
docker-compose up -d
```

### Ver logs del contenedor

```bash
docker logs -f <container-id>
```

### Detener el contenedor

```bash
docker stop <container-id>
```

## 📡 Endpoints

### Health Check

Verifica el estado del servidor.

```http
GET /health
```

**Respuesta:**
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Version

Obtiene la versión de la API.

```http
GET /version
```

**Respuesta:**
```json
{
  "version": "1.0.0",
  "go": "go1.23.3"
}
```

### Crear Mensaje

Envía un mensaje de WhatsApp usando un template.

```http
POST /api/v1/messages
Content-Type: application/json
```

**Request Body:**
```json
{
  "to": "1234567890",
  "name": "hello_world",
  "code": "en_US",
  "parameters": [
    {
      "type": "text",
      "text": "John"
    }
  ]
}
```

**Campos del Request:**
- `to` (string, requerido): Número de teléfono del destinatario (formato internacional sin el +)
- `name` (string, requerido): Nombre del template de WhatsApp
- `code` (string, requerido): Código de idioma del template (ej: `en_US`, `es_MX`)
- `parameters` (array, requerido): Array de parámetros para el template
  - `type` (string): Tipo de parámetro (generalmente `"text"`)
  - `text` (string): Valor del parámetro

**Respuesta Exitosa (201 Created):**
```json
{
  "messaging_product": "whatsapp",
  "to": "1234567890",
  "type": "template",
  "template": {
    "name": "hello_world",
    "language": {
      "code": "en_US"
    },
    "components": [
      {
        "type": "body",
        "parameters": [
          {
            "type": "text",
            "text": "John"
          }
        ]
      }
    ]
  }
}
```

**Errores:**

- `400 Bad Request`: Request inválido o campos faltantes
- `500 Internal Server Error`: Error al comunicarse con la API de WhatsApp

## 📝 Ejemplos de Uso

### Ejemplo 1: Mensaje Simple

```bash
curl -X POST http://localhost:8080/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "to": "1234567890",
    "name": "hello_world",
    "code": "en_US",
    "parameters": [
      {
        "type": "text",
        "text": "John"
      }
    ]
  }'
```

### Ejemplo 2: Mensaje con Múltiples Parámetros

```bash
curl -X POST http://localhost:8080/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "to": "1234567890",
    "name": "sample_shipping_confirmation",
    "code": "en_US",
    "parameters": [
      {
        "type": "text",
        "text": "12345"
      },
      {
        "type": "text",
        "text": "John Doe"
      },
      {
        "type": "text",
        "text": "2024-01-15"
      }
    ]
  }'
```

### Ejemplo 3: Mensaje en Español

```bash
curl -X POST http://localhost:8080/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "to": "1234567890",
    "name": "hello_world",
    "code": "es_MX",
    "parameters": [
      {
        "type": "text",
        "text": "Juan"
      }
    ]
  }'
```

## 🏗️ Estructura del Proyecto

```
msg-meta-conn/
├── cmd/
│   └── api/
│       └── main.go              # Punto de entrada de la aplicación
├── internal/
│   ├── handlers/
│   │   ├── message.go          # Handlers de mensajes
│   │   └── routes.go           # Configuración de rutas
│   ├── models/
│   │   └── message.go          # Modelos de datos
│   ├── repository/
│   │   └── repository.go        # Repositorio para comunicación con API externa
│   └── service/
│       └── message.go          # Lógica de negocio
├── pkg/
│   └── config/
│       └── config.go           # Configuración y variables de entorno
├── Dockerfile                  # Configuración de Docker
├── go.mod                      # Dependencias de Go
├── go.sum                      # Checksums de dependencias
└── README.md                   # Documentación
```

## 🔧 Desarrollo

### Ejecutar en modo desarrollo

```bash
APP_ENV=development go run cmd/api/main.go
```

### Ejecutar tests (si existen)

```bash
go test ./...
```

### Formatear código

```bash
go fmt ./...
```

### Verificar el código

```bash
go vet ./...
```

## 📚 Dependencias Principales

- [Gin](https://github.com/gin-gonic/gin): Framework web HTTP
- [godotenv](https://github.com/joho/godotenv): Carga de variables de entorno desde archivo .env

## 🔒 Seguridad

- **Nunca** commits el archivo `.env` con tokens reales
- Usa variables de entorno en producción
- Valida y sanitiza todos los inputs
- Implementa rate limiting en producción
- Usa HTTPS en producción

## 📄 Licencia

Ver archivo [LICENSE](LICENSE) para más detalles.

## 🤝 Contribuciones

Las contribuciones son bienvenidas. Por favor:

1. Fork el proyecto
2. Crea una rama para tu feature (`git checkout -b feature/AmazingFeature`)
3. Commit tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push a la rama (`git push origin feature/AmazingFeature`)
5. Abre un Pull Request

## 📞 Soporte

Para problemas o preguntas, por favor abre un issue en el repositorio.
