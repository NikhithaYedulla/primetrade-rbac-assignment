# 🔐 Role-Based Access Control (RBAC) Authentication System

A secure and scalable full-stack web application implementing **User Authentication** and **Role-Based Access Control (RBAC)** using **JSON Web Tokens (JWT)**.

The application follows a **Decoupled Architecture**, where the frontend and backend operate independently, enabling better maintainability, scalability, and deployment flexibility.

---

## 🚀 Features

### Authentication

* User Registration (Signup)
* User Login
* JWT-Based Authentication
* Password Hashing using bcrypt
* Secure Token Validation

### Role-Based Access Control (RBAC)

* Multiple User Roles (Admin, User)
* Protected API Routes
* Role-Specific Authorization
* Access Restriction Based on User Permissions

### Backend

* Built with Go and Gin Framework
* GORM ORM Integration
* SQLite Database Support
* Middleware-Based Route Protection
* RESTful API Architecture

### Frontend

* Modern Single Page Application (SPA)
* Responsive Tailwind CSS Interface
* Dynamic Authentication Flow
* Dashboard-Based User Experience

---

# 🏗️ Project Architecture

The project follows a **Decoupled Architecture Layout**:

```text
my-project/
│
├── README.md
│
├── frontend/
│   └── index.html
│
└── backend/
    ├── main.go
    ├── go.mod
    ├── auth.db
    │
    ├── controllers/
    │   └── auth.go
    │
    ├── middleware/
    │   └── requireAuth.go
    │
    └── models/
        └── user.go
```

---

# 📂 Folder Structure Explanation

| Directory/File                    | Purpose                                          |
| --------------------------------- | ------------------------------------------------ |
| frontend/index.html               | Single Page Application UI                       |
| backend/main.go                   | Application entry point and route initialization |
| backend/controllers/auth.go       | Authentication and profile APIs                  |
| backend/middleware/requireAuth.go | JWT validation middleware                        |
| backend/models/user.go            | User database schema                             |
| backend/auth.db                   | SQLite database                                  |
| backend/go.mod                    | Dependency management                            |

---

# 🛠️ Technology Stack

## Backend

* Go
* Gin Framework
* GORM
* SQLite
* JWT Authentication
* bcrypt Password Hashing

## Frontend

* HTML5
* Tailwind CSS
* JavaScript (ES6+)

---

# 🔒 Authentication Workflow

1. User submits signup request.
2. Password is hashed using bcrypt.
3. User data is stored in SQLite database.
4. User logs in with credentials.
5. JWT token is generated upon successful authentication.
6. Token is returned to the client.
7. Protected routes validate the JWT token through middleware.
8. Access is granted based on assigned role.

---

# 👥 User Roles

## Admin

* View all users
* Access admin-only endpoints
* Manage system resources

## User

* Access personal profile
* Use standard application features
* Restricted from admin resources

---

# ⚙️ Installation

## Clone Repository

```bash
git clone https://github.com/your-username/rbac-auth-system.git
cd rbac-auth-system
```

## Backend Setup

```bash
cd backend

go mod tidy

go run main.go
```

Backend runs on:

```text
http://localhost:8080
```

## Frontend Setup

Open:

```text
frontend/index.html
```

Or serve using a local server:

```bash
npx serve frontend
```

---

# 📡 API Endpoints

## Authentication

### Signup

```http
POST /signup
```

Request Body:

```json
{
  "email": "user@example.com",
  "password": "password123",
  "role": "user"
}
```

### Login

```http
POST /login
```

Request Body:

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Response:

```json
{
  "token": "jwt_token"
}
```

---

## Protected Profile Route

```http
GET /profile
```

Headers:

```http
Authorization: Bearer <jwt_token>
```

---

# 🔐 Security Features

* JWT Authentication
* bcrypt Password Hashing
* Route Protection Middleware
* Role-Based Authorization
* CORS Configuration
* Secure API Design

---

# 📈 Future Enhancements

* Refresh Tokens
* Email Verification
* Password Reset Functionality
* PostgreSQL/MySQL Support
* Docker Deployment
* OAuth Integration (Google/GitHub)
* Audit Logging
* User Management Dashboard

---

# 📸 Application Flow

```text
User
  │
  ▼
Frontend (SPA)
  │
  ▼
REST API (Gin)
  │
  ▼
JWT Authentication
  │
  ▼
Authorization Middleware
  │
  ▼
SQLite Database
```

---

