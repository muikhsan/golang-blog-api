# Blogging Platform API - RESTful API with Go, go-zero, and MongoDB

A simple RESTful API for a personal blogging platform built with Go, go-zero framework, and MongoDB.
This Project is my solution to roadmap.sh project: https://roadmap.sh/projects/blogging-platform-api

## Features

- **Create** a new blog post
- **Read** a single blog post by ID
- **Read** all blog posts with optional search functionality
- **Update** an existing blog post
- **Delete** an existing blog post

## API Endpoints

### Create Blog Post
```http
POST /posts
Content-Type: application/json

{
  "title": "My First Blog Post",
  "content": "This is the content of my first blog post.",
  "category": "Technology",
  "tags": ["Tech", "Programming"]
}
```

### Get Single Blog Post
```http
GET /posts/{id}
```

### Get All Blog Posts
```http
GET /posts
```

### Search Blog Posts
```http
GET /posts?term=tech
```

### Update Blog Post
```http
PUT /posts/{id}
Content-Type: application/json

{
  "title": "My Updated Blog Post",
  "content": "This is the updated content of my first blog post.",
  "category": "Technology",
  "tags": ["Tech", "Programming"]
}
```

### Delete Blog Post
```http
DELETE /posts/{id}
```

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose (for MongoDB)
- goctl (go-zero CLI tool)

### Installation

1. **Clone the repository:**
   ```bash
   git clone <repository-url>
   cd golang-blog-api
   ```

2. **Install dependencies:**
   ```bash
   go mod tidy
   ```

3. **Start MongoDB with Docker Compose:**
   ```bash
   docker-compose up -d
   ```

4. **Run the application:**
   ```bash
   go run blog.go
   ```

The API will be available at `http://localhost:8888`

### Alternative MongoDB Setup

If you prefer to use a local MongoDB installation:

1. Install MongoDB locally
2. Update the MongoDB URL in `etc/blog-api.yaml`:
   ```yaml
   Mongo:
     Url: mongodb://localhost:27017
     DB: blog_db
   ```

## Project Structure

```
golang-blog-api/
├── blog.api                    # API definition file
├── blog.go                     # Main application entry point
├── docker-compose.yml          # MongoDB Docker setup
├── etc/
│   └── blog-api.yaml          # Configuration file
├── internal/
│   ├── config/                # Configuration structures
│   ├── handler/               # HTTP handlers
│   ├── logic/                 # Business logic
│   ├── models/                # MongoDB models
│   ├── svc/                   # Service context
│   └── types/                 # Request/Response types
└── go.mod                     # Go module file
```

## Configuration

The application can be configured through the `etc/blog-api.yaml` file:

```yaml
Name: blog-api
Host: 0.0.0.0
Port: 8888

Mongo:
  Url: mongodb://localhost:27017
  DB: blog_db
  Collection: posts

Log:
  ServiceName: blog-api
  Mode: console
  Level: info
```

## Testing with curl

### Create a blog post:
```bash
curl -X POST http://localhost:8888/posts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Blog Post",
    "content": "This is the content of my first blog post.",
    "category": "Technology",
    "tags": ["Tech", "Programming"]
  }'
```

### Get all posts:
```bash
curl http://localhost:8888/posts
```

### Get a specific post:
```bash
curl http://localhost:8888/posts/{post-id}
```

### Search posts:
```bash
curl "http://localhost:8888/posts?term=tech"
```

### Update a post:
```bash
curl -X PUT http://localhost:8888/posts/{post-id} \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Updated Blog Post",
    "content": "This is the updated content.",
    "category": "Technology",
    "tags": ["Tech", "Programming", "Updated"]
  }'
```

### Delete a post:
```bash
curl -X DELETE http://localhost:8888/posts/{post-id}
```

## Development

### Regenerating Code

If you modify the API definition in `blog.api`, regenerate the code:

```bash
goctl api go -api blog.api -dir .
```

### Project Dependencies

- **go-zero**: High-performance microservice framework
- **MongoDB Driver**: Official MongoDB driver for Go

## Error Handling

The API returns appropriate HTTP status codes:

- `200 OK` - Successful GET requests
- `201 Created` - Successful POST requests  
- `204 No Content` - Successful DELETE requests
- `400 Bad Request` - Validation errors
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server errors

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test your changes
5. Submit a pull request

## License

This project is licensed under the MIT License.
