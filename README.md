# Go Todo API Microservice

A simple and efficient RESTful API for managing todo items, built with Go, SQLite, and Docker.

## 📋 What This Project Does

This is a **Todo API microservice** that allows you to:
- ✅ Create new todo tasks
- 📖 View all your todos
- ✏️ Update existing todos
- 🗑️ Delete completed todos

The API stores all data in a SQLite database and provides JSON responses for easy integration with web and mobile applications.

## 🏗️ Architecture

```
┌─────────────────┐    ┌──────────────┐    ┌─────────────┐
│   HTTP Client   │───▶│  Go API      │───▶│  SQLite DB  │
│ (Browser/App)   │    │  Server      │    │ (todos.db)  │
└─────────────────┘    └──────────────┘    └─────────────┘
```

- **Frontend**: Any HTTP client (browser, mobile app, Postman)
- **Backend**: Go HTTP server with RESTful endpoints
- **Database**: SQLite for lightweight, file-based storage
- **ORM**: GORM for database operations
- **Containerization**: Docker for easy deployment

## 🚀 Quick Start

### Prerequisites
- [Go 1.25+](https://golang.org/dl/) installed on your system
- [Docker](https://www.docker.com/get-started) (optional, for containerized deployment)

### Option 1: Run Locally

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd go-microservice
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Run the application**
   ```bash
   go run main.go
   ```

4. **Access the API**
   - Server runs on: `http://localhost:8080`
   - Database file: `todos.db` (created automatically)

### Option 2: Run with Docker

1. **Build and run with Docker Compose**
   ```bash
   docker-compose up --build
   ```

2. **Access the API**
   - Server runs on: `http://localhost:8080`
   - Database persists in: `./data/todos.db`

## 📚 API Documentation

### Base URL
```
http://localhost:8080
```

### Endpoints

#### 1. Get All Todos
```http
GET /todos
```

**Response:**
```json
[
  {
    "id": 1,
    "task": "Learn Go programming"
  },
  {
    "id": 2,
    "task": "Build a REST API"
  }
]
```

#### 2. Create a New Todo
```http
POST /todos
Content-Type: application/json

{
  "task": "Your todo task here"
}
```

**Response:**
```json
{
  "id": 3,
  "task": "Your todo task here"
}
```

#### 3. Update a Todo
```http
PUT /todos/{id}
Content-Type: application/json

{
  "task": "Updated task description"
}
```

**Response:**
```json
{
  "id": 1,
  "task": "Updated task description"
}
```

#### 4. Delete a Todo
```http
DELETE /todos/{id}
```

**Response:** `204 No Content`

### Example Usage with curl

```bash
# Create a new todo
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"task": "Learn Docker"}'

# Get all todos
curl http://localhost:8080/todos

# Update todo with ID 1
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"task": "Master Docker containers"}'

# Delete todo with ID 1
curl -X DELETE http://localhost:8080/todos/1
```

## 🧪 Testing

Run the included tests to verify everything works:

```bash
# Run all tests
go test -v

# Run tests with coverage
go test -v -cover
```

The test suite includes:
- ✅ Creating todos via POST requests
- ✅ Retrieving todos via GET requests
- ✅ Database integration testing
- ✅ HTTP handler validation

## 📁 Project Structure

```
go-microservice/
├── main.go              # Main application code
├── main_test.go         # Test suite
├── go.mod              # Go module dependencies
├── go.sum              # Dependency checksums
├── Dockerfile          # Docker build instructions
├── docker-compose.yml  # Docker Compose configuration
├── data/               # Database storage directory
│   └── todos.db        # SQLite database file
└── README.md           # This documentation
```

## 🛠️ Technology Stack

| Component | Technology | Purpose |
|-----------|------------|---------|
| **Language** | Go 1.25 | Backend API development |
| **Database** | SQLite | Lightweight data storage |
| **ORM** | GORM | Database operations |
| **HTTP Router** | Go standard library | HTTP request handling |
| **Containerization** | Docker | Application packaging |
| **Testing** | Go testing package | Unit and integration tests |

## 🔧 Configuration

### Environment Variables
Currently, the application uses default configurations. Future versions may support:
- `PORT`: Server port (default: 8080)
- `DB_PATH`: Database file path (default: todos.db)

### Database
- **Type**: SQLite
- **File**: `todos.db` (created automatically)
- **Schema**: Auto-migrated using GORM

## 🚀 Deployment

### Local Development
```bash
go run main.go
```

### Production with Docker
```bash
# Build image
docker build -t go-todo-api .

# Run container
docker run -p 8080:8080 -v $(pwd)/data:/app go-todo-api
```

### Using Docker Compose
```bash
docker-compose up -d
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is open source and available under the [MIT License](LICENSE).

## 🆘 Troubleshooting

### Common Issues

**Issue**: `Failed to connect database`
- **Solution**: Ensure the application has write permissions in the current directory

**Issue**: `Port 8080 already in use`
- **Solution**: Stop other services using port 8080 or modify the port in the code

**Issue**: `CGO compilation errors`
- **Solution**: Ensure you have a C compiler installed (gcc on Linux/Mac, TDM-GCC on Windows)

### Getting Help

- Check the [Issues](../../issues) page for known problems
- Create a new issue if you encounter bugs
- Review the test files for usage examples

## 🎯 Next Steps

After getting the API running, you might want to:
1. Build a frontend application that consumes this API
2. Add user authentication and authorization
3. Implement todo categories and priorities
4. Add due dates and reminders
5. Deploy to cloud platforms (AWS, GCP, Azure)

---

**Happy coding! 🎉**