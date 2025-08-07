# Go Backend API

A modern Go backend built with Gin framework for the vmTry1 project.

## Features

- RESTful API endpoints
- CORS support for frontend integration
- Request logging and error handling
- Health check endpoint
- Structured project layout

## Project Structure

```
backend/
├── main.go              # Application entry point
├── go.mod               # Go module dependencies
├── handlers/
│   └── handlers.go      # API endpoint handlers
├── routes/
│   └── routes.go        # Route definitions
├── middleware/
│   └── middleware.go    # Middleware functions
└── README.md           # This file
```

## Setup

1. **Install Go** (if not already installed)
   - Download from https://golang.org/dl/
   - Make sure Go is in your PATH

2. **Install dependencies**
   ```bash
   cd backend
   go mod tidy
   ```

3. **Run the server**
   ```bash
   go run main.go
   ```

The server will start on `http://localhost:8080`

## API Endpoints

### Health Check
- **GET** `/health` - Server health status

### Data Management
- **GET** `/api/data` - Get all data items
- **GET** `/api/data/:id` - Get specific data item
- **POST** `/api/data` - Create new data item
- **PUT** `/api/data/:id` - Update data item
- **DELETE** `/api/data/:id` - Delete data item

### Example
- **GET** `/api/hello` - Simple hello endpoint

## Environment Variables

- `PORT` - Server port (default: 8080)
- `GIN_MODE` - Set to "release" for production

## Example API Usage

### Get all data
```bash
curl http://localhost:8080/api/data
```

### Create new data
```bash
curl -X POST http://localhost:8080/api/data \
  -H "Content-Type: application/json" \
  -d '{"title": "New Item", "body": "This is a new item"}'
```

### Get specific item
```bash
curl http://localhost:8080/api/data/1
```

### Update item
```bash
curl -X PUT http://localhost:8080/api/data/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Updated Item", "body": "This is updated"}'
```

### Delete item
```bash
curl -X DELETE http://localhost:8080/api/data/1
```

## Development

### Adding New Endpoints

1. Add handler functions in `handlers/handlers.go`
2. Add route definitions in `routes/routes.go`
3. The endpoints will be automatically available

### Adding Middleware

1. Create middleware functions in `middleware/middleware.go`
2. Add them to the middleware chain in `main.go`

## Production Deployment

1. Set environment variables:
   ```bash
   export GIN_MODE=release
   export PORT=8080
   ```

2. Build the application:
   ```bash
   go build -o server main.go
   ```

3. Run the binary:
   ```bash
   ./server
   ```

## CORS Configuration

The backend is configured to allow requests from:
- `http://localhost:3000` (Next.js development server)
- `http://127.0.0.1:3000`

You can modify the CORS settings in `middleware/middleware.go` if needed. 