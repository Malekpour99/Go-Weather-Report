# Go-Weather-Report

A RESTful API service built with Go that fetches weather data from OpenWeatherMap API and stores it in PostgreSQL database.

## Features

- Fetch current weather data from OpenWeatherMap API
- Store weather records in PostgreSQL database
- RESTful API endpoints for CRUD operations
- Database migrations using sql-migrate
- Dockerized application with multi-stage builds
- Docker Compose for easy deployment

## Tech Stack

- **Language**: Go 1.25
- **Web Framework**: Echo
- **Database**: PostgreSQL 15
- **Migrations**: sql-migrate
- **Containerization**: Docker & Docker Compose

## Project Structure

```yml
weather-api/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── adapter/
│   │   └── ...                  # External Connection adapters (e.g. Database)
│   ├── config/
│   │   └── ...                  # Configuration management
│   ├── delivery/
│   │   └── ...                  # HTTP request handlers
│   ├── models/
│   │   └── ...                  # Database models
│   ├── repository/
│   │   └── ...                  # Database operations
│   ├── schemata/
│   │   └── ...                  # I/O schemas, DTO
│   ├── service/
│   │   └── ...                  # business logic
│   └── validator/
│       └── ...                  # Validation operations
├── migrations/
│   └── ...                      # Database migrations
├── logger/
│   └── ...                      # Project logger and logging configuration
├── logs/
│   └── ...                      # Project logs (will be created automatically)
├── pkg/
│   └── ...                      # Project global packages used in different layers
├── docker-compose.yml           # Docker Compose configuration
├── Dockerfile                   # Multi-stage Docker build
├── dbconfig.yml                 # sql-migrate configuration
├── go.mod                       # Go dependencies
├── go.sum                       # Go dependencies checksums
├── Makefile                     # Build automation
└── README.md                    # This file
```

## Prerequisites

- Docker and Docker Compose installed
- OpenWeatherMap API key (get it from https://openweathermap.org/api)

## Setup

1. **Clone the repository**

2. **Set up environment variables**

Create a `config.yml` file in the root directory:

```bash
cp config example.yml config.yml
```

Edit `config.yml` and add your OpenWeatherMap API key:

```env
OPENWEATHER_API_KEY=your_actual_api_key_here
```

3. **Build and run with Docker Compose**

```bash
# Build and start all services
docker-compose up --build

# Or use the Makefile
make setup
```

The API will be available at `http://localhost:8080`

## API Endpoints

### 1. Get All Weather Records

**pagination query parameters**:

- page -> number of current page
- page_size -> number of current page size

```http
GET /weathers
```

**Response**: Array of weather objects

### 2. Get Weather by ID

```http
GET /weathers/:id
```

**Response**: Single weather object

### 3. Fetch and Store Weather Data

```http
POST /weathers
Content-Type: application/json

{
  "city-name": "London",
  "country": "UK"
}
```

**Response**: Stored weather object

### 4. Update Weather Record

```http
PUT /weathers/:id
Content-Type: application/json

{
  "temperature": 22.5,
  "humidity": 65,
  "description": "partly cloudy"
}
```

**Response**: Updated weather object

### 5. Delete Weather Record

```http
DELETE /weathers/:id
```

**Response**: Success message

### 6. Get Latest Weather by City

```http
GET /weathers/latest/:cityName
```

**Response**: Most recent weather object for the specified city

## Example Usage

### Fetch weather for London

```bash
curl -X POST http://localhost:8080/weathers \
  -H "Content-Type: application/json" \
  -d '{"cityName": "London", "country": "UK"}'
```

### Get all weather records

```bash
curl http://localhost:8080/weathers
```

### Get latest weather for a city

```bash
curl http://localhost:8080/weathers/latest/London
```

### Update a weather record

```bash
curl -X PUT http://localhost:8080/weather/1 \
  -H "Content-Type: application/json" \
  -d '{"temperature": 23.5, "humidity": 70}'
```

### Delete a weather record

```bash
curl -X DELETE http://localhost:8080/weather/1
```

## Database Migrations

Migrations are automatically run when the application starts. To manage migrations manually:

```bash
# Run migrations
make migrate-up

# Rollback migrations
make migrate-down
```

## Development

### Running locally (without Docker)

1. Start PostgreSQL database
2. Set environment variables (e.g. postgres HOST = localhost)
3. Run the application:

```bash
go run cmd/api/main.go
```

### Code formatting

```bash
make fmt
```

## Docker Commands

```bash
# Build images
make docker-build

# Start services
make docker-up

# Stop services
make docker-down

# View logs
make logs

# Clean up (including volumes)
make docker-clean
```

## Environment Variables

| Variable              | Description            | Default               |
| --------------------- | ---------------------- | --------------------- |
| `DB_HOST`             | PostgreSQL host        | `postgres`            |
| `DB_PORT`             | PostgreSQL port        | `5432`                |
| `DB_USER`             | Database user          | `weatherapp_user`     |
| `DB_PASSWORD`         | Database password      | `weatherapp_password` |
| `DB_NAME`             | Database name          | `weatherapp_db`       |
| `OPENWEATHER_API_KEY` | OpenWeatherMap API key | (required)            |
| `PORT`                | API server port        | `8080`                |

## Multi-stage Docker Build

The Dockerfile uses multi-stage builds to:

- Compile the Go application in a builder stage
- Copy only the binary to a minimal Alpine image
- Reduce final image size significantly
- Improve security by minimizing attack surface

## License

MIT
