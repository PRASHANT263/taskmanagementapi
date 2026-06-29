# Task Management API

A simple Go REST API for managing tasks built with Gin.

## Project Structure

- `main.go` - application entry point
- `gateway/` - HTTP handlers and route registration
- `service/` - business logic for task operations
- `repository/` - task storage implementation
- `models/` - shared data models and errors
- `integration_test.go` - integration tests for the API

## Features

- Create a task
- Get a task by ID
- Update a task
- Delete a task
- List all tasks

## API Endpoints

Base URL: `http://localhost:8080`

- `POST /tasks` - create a task
- `GET /tasks` - list all tasks
- `GET /tasks/:id` - get a task
- `PUT /tasks/:id` - update a task
- `DELETE /tasks/:id` - delete a task

## Running the Project

1. Install dependencies:
   ```bash
   go mod tidy
   ```

2. Start the server:
   ```bash
   go run main.go
   ```

3. The API will run on port `8080`.

## Example Request

Create a task:

```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Buy groceries",
    "description": "Milk and bread",
    "status": "PENDING",
    "due_date": "2026-06-30"
  }'
```

## Testing

Run the test suite:

```bash
go test ./...
```
