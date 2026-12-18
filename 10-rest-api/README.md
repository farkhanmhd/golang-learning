# Simple Go REST API

A simple RESTful API built in Go (Golang) for managing categories. This project is created for learning Go web development concepts such as layered architecture (Repository, Service, Controller), database connection with MySQL, middleware, request validation, and error handling.

---

## 🛠️ Tech Stack & Dependencies

- **Language:** Go (Golang)
- **Router:** [HttpRouter](https://github.com/julienschmidt/httprouter)
- **Validation:** [Go Playground Validator](https://github.com/go-playground/validator)
- **Database Driver:** [Go MySQL Driver](https://github.com/go-sql-driver/mysql)

---

## 📁 Project Architecture

The project follows a standard layered architecture:

- `app/`: Database setup and route configuration.
- `controller/`: Handles incoming HTTP requests and responses.
- `service/`: Contains business logic and validation.
- `repository/`: Executes database queries (CRUD).
- `model/`: Defines data structures for Domain models and DTOs (Data Transfer Objects).
- `middleware/`: Authentication and CORS headers handling.
- `exception/`: Centralized error handling.
- `helper/`: Utility functions (JSON encoding, error checks, transactions).

---

## 🚀 Getting Started

### 1. Prerequisites

Make sure you have installed:
- [Go](https://go.dev/doc/install) (v1.20+)
- [MySQL Database](https://www.mysql.com/)

### 2. Database Configuration

Create a database named `belajar_golang_restful_api` (or configure your connection parameters in `app/database.go`).

Example SQL table setup:

```sql
CREATE TABLE category (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(200) NOT NULL
);
```

### 3. Run the Application

Clone or open the project folder and run:

```bash
# Download dependencies
go mod download

# Start the server
go run main.go
```

The server will start at: `http://localhost:3001`

---

## 🔌 API Endpoints

All requests require an `X-API-KEY` header set to `RAHASIA` (or whatever secret key is configured in `middleware/auth_middleware.go`).

| Method   | Endpoint                  | Description            |
| -------- | ------------------------- | ---------------------- |
| `GET`    | `/api/categories`         | Get all categories     |
| `POST`   | `/api/categories`         | Create a new category  |
| `GET`    | `/api/categories/:id`     | Get category details   |
| `PUT`    | `/api/categories/:id`     | Update a category      |
| `DELETE` | `/api/categories/:id`     | Delete a category      |

---

## 🧪 Testing

You can use the provided `test.http` file with REST client extensions in your editor, or run tests with:

```bash
go test -v ./test/...
```
