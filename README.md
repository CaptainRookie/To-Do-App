# To-Do App - REST API using Go & Fiber Framework

A simple and efficient RESTful API for managing to-do tasks, built with Go programming language and the Fiber web framework.

## 📋 Table of Contents
- [Overview](#overview)
- [Features](#features)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Installation](#installation)
- [Running the Application](#running-the-application)
- [API Endpoints](#api-endpoints)
- [Usage Examples](#usage-examples)
- [Code Explanation](#code-explanation)
- [How It Works](#how-it-works)

## 🎯 Overview

This is a lightweight To-Do application that provides a REST API for managing tasks. The application allows you to create, read, update, and delete tasks through HTTP endpoints. It uses in-memory storage, making it perfect for learning and development purposes.

## ✨ Features

- ✅ **Create Tasks**: Add new to-do items with title and description
- 📖 **Read Tasks**: View all tasks or get a specific task by ID
- ✏️ **Update Tasks**: Modify existing task details
- 🗑️ **Delete Tasks**: Remove completed or unwanted tasks
- ✔️ **Toggle Completion**: Mark tasks as complete or incomplete
- 🚀 **Fast & Lightweight**: Built with Fiber, one of the fastest Go web frameworks
- 📦 **In-Memory Storage**: Simple data persistence for quick prototyping

## 🛠️ Tech Stack

- **Language**: Go (Golang)
- **Framework**: Fiber v2 - Express-inspired web framework
- **Storage**: In-memory (slice-based)
- **API Style**: RESTful

## 📁 Project Structure

```
To-Do-App/
├── main.go          # Main application file with all routes and handlers
├── go.mod           # Go module dependencies
├── go.sum           # Dependency checksums
└── README.md        # Project documentation
```

## 🔧 Installation

### Prerequisites
- Go 1.16 or higher installed on your system
- Basic understanding of REST APIs
- Terminal/Command Prompt access

### Steps

1. **Clone the repository** (if you haven't already):
```bash
git clone https://github.com/CaptainRookie/To-Do-App.git
cd To-Do-App
```

2. **Initialize Go module** (if not already done):
```bash
go mod init todo-app
```

3. **Install Fiber framework**:
```bash
go get github.com/gofiber/fiber/v2
```

4. **Download dependencies**:
```bash
go mod tidy
```

## 🚀 Running the Application

1. **Start the server**:
```bash
go run main.go
```

2. **The server will start on port 3000**:
```
🚀 Server starting on http://localhost:3000
```

3. **Access the API**: Open your browser or use tools like Postman, cURL, or Thunder Client to interact with the API at `http://localhost:3000`

## 📡 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/` | Welcome message and API documentation |
| `GET` | `/tasks` | Get all tasks |
| `GET` | `/tasks/:id` | Get a specific task by ID |
| `POST` | `/tasks` | Create a new task |
| `PUT` | `/tasks/:id` | Update an existing task |
| `DELETE` | `/tasks/:id` | Delete a task |
| `PATCH` | `/tasks/:id/complete` | Toggle task completion status |

## 💡 Usage Examples

### 1. Get Welcome Message
```bash
curl http://localhost:3000/
```

**Response**:
```json
{
  "message": "Welcome to To-Do CLI App API",
  "version": "1.0.0",
  "endpoints": {
    "GET /tasks": "Get all tasks",
    "GET /tasks/:id": "Get a specific task",
    "POST /tasks": "Create a new task",
    "PUT /tasks/:id": "Update a task",
    "DELETE /tasks/:id": "Delete a task",
    "PATCH /tasks/:id/complete": "Toggle task completion status"
  }
}
```

### 2. Create a New Task
```bash
curl -X POST http://localhost:3000/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Golang",
    "description": "Complete Go tutorial and build a project",
    "completed": false
  }'
```

**Response**:
```json
{
  "success": true,
  "message": "Task created successfully",
  "data": {
    "id": 1,
    "title": "Learn Golang",
    "description": "Complete Go tutorial and build a project",
    "completed": false
  }
}
```

### 3. Get All Tasks
```bash
curl http://localhost:3000/tasks
```

**Response**:
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "title": "Learn Golang",
      "description": "Complete Go tutorial and build a project",
      "completed": false
    }
  ],
  "count": 1
}
```

### 4. Get a Specific Task
```bash
curl http://localhost:3000/tasks/1
```

**Response**:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "title": "Learn Golang",
    "description": "Complete Go tutorial and build a project",
    "completed": false
  }
}
```

### 5. Update a Task
```bash
curl -X PUT http://localhost:3000/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Master Golang",
    "description": "Complete advanced Go concepts",
    "completed": false
  }'
```

**Response**:
```json
{
  "success": true,
  "message": "Task updated successfully",
  "data": {
    "id": 1,
    "title": "Master Golang",
    "description": "Complete advanced Go concepts",
    "completed": false
  }
}
```

### 6. Toggle Task Completion
```bash
curl -X PATCH http://localhost:3000/tasks/1/complete
```

**Response**:
```json
{
  "success": true,
  "message": "Task completion status toggled",
  "data": {
    "id": 1,
    "title": "Master Golang",
    "description": "Complete advanced Go concepts",
    "completed": true
  }
}
```

### 7. Delete a Task
```bash
curl -X DELETE http://localhost:3000/tasks/1
```

**Response**:
```json
{
  "success": true,
  "message": "Task deleted successfully"
}
```

## 📚 Code Explanation

### Main Components

#### 1. **Task Structure**
```go
type Task struct {
    ID          int    `json:"id"`
    Title       string `json:"title"`
    Description string `json:"description"`
    Completed   bool   `json:"completed"`
}
```
- **Purpose**: Defines the data model for a to-do task
- **Fields**:
  - `ID`: Unique identifier for each task
  - `Title`: The task name (required)
  - `Description`: Additional details about the task
  - `Completed`: Boolean flag to track task completion status
- **JSON Tags**: Enable automatic JSON serialization/deserialization

#### 2. **In-Memory Storage**
```go
var tasks []Task
var nextID = 1
```
- **tasks**: A slice (dynamic array) that stores all tasks
- **nextID**: Counter for generating unique task IDs
- **Note**: Data is lost when the server restarts (not persistent)

#### 3. **Fiber Application Setup**
```go
app := fiber.New(fiber.Config{
    AppName: "To-Do CLI App v1.0.0",
})
```
- Creates a new Fiber instance with configuration
- Fiber is similar to Express.js but for Go
- Extremely fast and memory-efficient

#### 4. **Route Handlers**

**a) Get All Tasks (`getAllTasks`)**
- Retrieves all tasks from memory
- Returns them as a JSON array with count
- Always succeeds (even if empty)

**b) Get Single Task (`getTask`)**
- Extracts task ID from URL parameter
- Searches through tasks slice
- Returns 404 if not found

**c) Create Task (`createTask`)**
- Parses JSON from request body
- Validates that title is provided
- Assigns new ID and adds to tasks slice
- Returns 201 (Created) status

**d) Update Task (`updateTask`)**
- Finds task by ID
- Updates only provided fields
- Preserves unchanged fields
- Returns updated task

**e) Delete Task (`deleteTask`)**
- Locates task by ID
- Uses slice manipulation to remove task
- Returns success message

**f) Toggle Completion (`toggleTaskCompletion`)**
- Flips the completed boolean value
- Useful for marking tasks as done/undone

## 🔍 How It Works

### Request Flow

1. **Client sends HTTP request** → `curl -X POST http://localhost:3000/tasks`
2. **Fiber router matches endpoint** → Finds `/tasks` POST route
3. **Handler function executes** → `createTask()` is called
4. **Data processing** → Parses JSON, validates, creates task
5. **Response sent** → JSON response returned to client

### Key Concepts

#### **RESTful Design**
- Uses HTTP methods semantically:
  - `GET`: Retrieve data (read)
  - `POST`: Create new resources
  - `PUT`: Update entire resources
  - `PATCH`: Partial updates
  - `DELETE`: Remove resources

#### **JSON Communication**
- All requests/responses use JSON format
- Fiber automatically handles serialization
- Content-Type header should be `application/json`

#### **Error Handling**
```go
if err != nil {
    return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
        "success": false,
        "error": "Error message",
    })
}
```
- Consistent error response format
- Appropriate HTTP status codes (400, 404, etc.)
- User-friendly error messages

#### **In-Memory Storage Benefits**
- ✅ Fast read/write operations
- ✅ Simple to implement
- ✅ No database setup needed
- ❌ Data lost on restart
- ❌ Not suitable for production

### Future Enhancements

To make this production-ready, consider:
1. **Database Integration**: PostgreSQL, MongoDB, or SQLite
2. **Authentication**: JWT tokens or OAuth
3. **Validation**: More robust input validation
4. **Pagination**: For large task lists
5. **Filtering**: Search and filter tasks
6. **Persistence**: Save data between restarts
7. **Docker**: Containerize the application
8. **Testing**: Unit and integration tests

## 🎓 Learning Points

### What You've Learned:
1. **Go Basics**: Structs, slices, functions, error handling
2. **Fiber Framework**: Routing, middleware, context handling
3. **REST API Design**: CRUD operations, HTTP methods, status codes
4. **JSON Handling**: Marshaling and unmarshaling data
5. **Web Server**: Setting up and running a Go web server

### Best Practices Demonstrated:
- Clear function names and comments
- Consistent error handling
- RESTful API design principles
- Proper HTTP status codes
- JSON response formatting

## 📝 License

This project is open-source and available for educational purposes.

## 👨‍💻 Author

CaptainRookie

## 🤝 Contributing

Feel free to fork, improve, and submit pull requests!

---

**Happy Coding! 🚀**
