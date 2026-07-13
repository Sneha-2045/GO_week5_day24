# Blog API - Day 4 (Role-Based Access Control)

A RESTful Blog API built using **Go**, **Gin**, **PostgreSQL**, **GORM**, and **JWT Authentication**. This version extends the authentication system by implementing **Role-Based Access Control (RBAC)**, allowing different permissions for **Admin** and **User** roles.

---

## Features

- User Registration
- User Login
- Password Hashing using bcrypt
- JWT Authentication
- Authentication Middleware
- Role-Based Access Control (RBAC)
- Admin and User Roles
- CRUD Operations for Blogs
- Blog Ownership Verification
- Admin-only Endpoints
- PostgreSQL Database
- GORM ORM
- Environment Variables

---

## Tech Stack

- Go
- Gin Web Framework
- PostgreSQL
- GORM
- JWT
- bcrypt
- godotenv

---

# Project Structure

```
blog-api/
│
├── config/
│   └── database.go
│
├── controllers/
│   ├── auth.go
│   ├── blog.go
│   └── admin.go
│
├── middleware/
│   ├── auth.go
│   └── role.go
│
├── models/
│   ├── user.go
│   └── blog.go
│
├── routes/
│   └── routes.go
│
├── utils/
│   └── jwt.go
│
├── .env
├── go.mod
├── go.sum
├── main.go
└── README.md
```

---

# Installation

Clone the repository

```bash
git clone <repository-url>
cd blog-api
```

Install dependencies

```bash
go mod tidy
```

or

```bash
go get github.com/gin-gonic/gin
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get github.com/joho/godotenv
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
```

---

# PostgreSQL Setup

Create a database

```sql
CREATE DATABASE blogdb;
```

---

# Environment Variables

Create a `.env` file in the project root.

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_username
DB_PASSWORD=your_password
DB_NAME=blogdb
DB_SSLMODE=disable

JWT_SECRET=mysecretkey
```

---

# Run the Project

```bash
go run .
```

Server starts on

```
http://localhost:8080
```

---

# Authentication Endpoints

## Register User

**POST**

```
/register
```

Request

```json
{
    "name":"John",
    "email":"john@gmail.com",
    "password":"123456"
}
```

Create an admin user

```json
{
    "name":"Admin",
    "email":"admin@gmail.com",
    "password":"123456",
    "role":"admin"
}
```

Response

```json
{
    "message":"User registered successfully"
}
```

---

## Login

**POST**

```
/login
```

Request

```json
{
    "email":"john@gmail.com",
    "password":"123456"
}
```

Response

```json
{
    "token":"<jwt-token>",
    "role":"user"
}
```

---

# Authorization Header

All protected endpoints require a JWT.

```
Authorization: Bearer <your_token>
```

---

# Blog Endpoints

## Create Blog

**POST**

```
/blogs
```

Request

```json
{
    "title":"My First Blog",
    "content":"Hello World"
}
```

---

## Get All Blogs

**GET**

```
/blogs
```

---

## Get Blog By ID

**GET**

```
/blogs/:id
```

---

## Update Blog

**PUT**

```
/blogs/:id
```

Request

```json
{
    "title":"Updated Title",
    "content":"Updated Content"
}
```

Permission:

- Blog Owner
- Admin

---

## Delete Blog

**DELETE**

```
/blogs/:id
```

Permission:

- Blog Owner
- Admin

---

# Admin Endpoints

## Get All Users

**GET**

```
/admin/users
```

Permission:

- Admin Only

---

## Delete User

**DELETE**

```
/admin/users/:id
```

Permission:

- Admin Only

---

# Role-Based Access Control

The API supports two roles:

## User

- Register
- Login
- Create Blogs
- View Blogs
- Update Own Blogs
- Delete Own Blogs

---

## Admin

- All User Permissions
- View All Users
- Delete Users
- Edit Any Blog
- Delete Any Blog

---

# Authentication Flow

1. Register a new account.
2. Login with email and password.
3. Receive a JWT token.
4. Include the token in the Authorization header.
5. Access protected endpoints.

---

# Authorization Flow

- Every request passes through the Authentication Middleware.
- JWT is validated.
- User ID and Role are extracted.
- Admin middleware verifies if the logged-in user has the `admin` role.
- Protected resources are returned only if permissions are satisfied.

---

# Password Security

Passwords are hashed using **bcrypt** before being stored in PostgreSQL.

---

# JWT Payload

Each generated JWT stores:

- User ID
- User Role
- Issued At
- Expiration Time

---

# HTTP Status Codes

| Code | Meaning |
|------|---------|
| 200 | OK |
| 201 | Created |
| 400 | Bad Request |
| 401 | Unauthorized |
| 403 | Forbidden |
| 404 | Not Found |
| 500 | Internal Server Error |

---

# Example Workflow

1. Register a normal user.
2. Register an admin user.
3. Login to obtain a JWT.
4. Create a blog.
5. Update your own blog.
6. Attempt to delete another user's blog:
   - User → 403 Forbidden
   - Admin → Success
7. Access `/admin/users`:
   - User → 403 Forbidden
   - Admin → Success

---

# Future Improvements

- Refresh Tokens
- Email Verification
- Password Reset
- Pagination
- Search and Filtering
- Swagger Documentation
- Docker Support
- Unit Testing
- CI/CD Pipeline
- API Rate Limiting
- Logging and Monitoring

---

# Author

Sneha Gupta

Developed using Go, Gin, PostgreSQL, GORM, JWT Authentication, and Role-Based Access Control (RBAC).
