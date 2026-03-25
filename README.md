# RBAC App — Go + Fiber + PostgreSQL

A Role-Based Access Control (RBAC) REST API built with Go, Fiber, GORM, and PostgreSQL. Supports JWT authentication, role and permission management, and per-route authorization.

---

## Table of contents

- [Concepts](#concepts)
- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Setup](#setup)
- [Running the app](#running-the-app)
- [API reference](#api-reference)
- [Project structure](#project-structure)

---

## Concepts

### What is RBAC?

Role-Based Access Control restricts what actions a user can perform based on the roles assigned to them. Rather than attaching permissions directly to users, permissions are grouped into roles, and roles are assigned to users.

```
User  ──── assigned ────►  Role  ──── has ────►  Permission
alice                      admin                  users:read
                                                  users:write
                                                  roles:manage
```

### The three entities

| Entity | Example values | Description |
|--------|---------------|-------------|
| `User` | alice, bob | A person with credentials |
| `Role` | admin, editor, viewer | A named group of permissions |
| `Permission` | `users:read`, `users:write`, `roles:manage` | A single allowed action |

### How authorization works in this app

1. User logs in → receives a JWT containing their permissions
2. Every protected request sends this JWT in the `Authorization` header
3. The auth middleware verifies the JWT and injects permissions into the request context
4. Route-level RBAC middleware checks if the required permission is present
5. Access is granted or denied before the handler runs

---

## Architecture

```
┌─────────────┐     JWT      ┌──────────────────────────────────────────┐
│   Client    │ ──────────► │              Fiber App                    │
└─────────────┘             │                                           │
                            │  Public routes    Protected routes        │
                            │  /auth/register   /api/*                  │
                            │  /auth/login      │                        │
                            │                  ├── Auth middleware       │
                            │                  │   (verify JWT)         │
                            │                  │                        │
                            │                  ├── RBAC middleware       │
                            │                  │   (check permission)   │
                            │                  │                        │
                            │                  └── Handler              │
                            └──────────────────────────────────────────┘
                                                        │
                                               ┌────────▼────────┐
                                               │   PostgreSQL     │
                                               │  users           │
                                               │  roles           │
                                               │  permissions     │
                                               │  user_roles      │
                                               │  role_permissions│
                                               └─────────────────┘
```

### Request lifecycle

```
Incoming request
      │
      ▼
Logger middleware (all routes)
      │
      ├── /auth/* ──────────────────► Handler (no auth needed)
      │
      └── /api/* ──► Auth middleware ──► RBAC middleware ──► Handler
                         │                    │
                     401 if invalid       403 if missing
                     or missing JWT       permission
```

### Database schema

```
users                    roles                  permissions
─────────────────        ───────────────        ────────────────
id (PK)                  id (PK)                id (PK)
name                     name (unique)          name (unique)
email (unique)           description            description
password                 created_at             created_at
created_at               updated_at             updated_at
updated_at               deleted_at             deleted_at
deleted_at

user_roles (join)        role_permissions (join)
─────────────────        ───────────────────────
user_id (FK)             role_id (FK)
role_id (FK)             permission_id (FK)
```

---

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [PostgreSQL 14+](https://www.postgresql.org/download/)
- Git

---

## Setup

### 1. Clone the repository

```bash
git clone https://github.com/yourname/rbac-app.git
cd rbac-app
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Create the database

```bash
psql -U postgres -c "CREATE DATABASE rbac_db;"
```

### 4. Configure environment variables

Copy the example env file and fill in your values:

```bash
cp .env.example .env
```

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=rbac_db

JWT_SECRET=your_super_secret_key_change_this_in_production

APP_PORT=3000
```

> **Note:** The app auto-migrates all tables on startup — no SQL scripts to run manually.

---

## Running the app

```bash
go run cmd/main.go
```

You should see:

```
Database connected
Server running on :3000
```

### Seed initial data (optional)

To get started quickly, create an admin role with full permissions via the API after registering your first user:

```bash
# 1. Register
curl -X POST localhost:3000/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Admin","email":"admin@example.com","password":"secret123"}'

# 2. Login — copy the token from the response
curl -X POST localhost:3000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"secret123"}'

# 3. Create the admin role (use your token)
curl -X POST localhost:3000/api/roles \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"admin","description":"Full access"}'
```

---

## API reference

### Base URL

```
http://localhost:3000
```

### Authentication

All protected routes require a Bearer token in the `Authorization` header:

```
Authorization: Bearer <jwt_token>
```

---

### Auth

#### `POST /auth/register`

Register a new user.

**Request body:**
```json
{
  "name": "Alice",
  "email": "alice@example.com",
  "password": "secret123"
}
```

**Response `201`:**
```json
{
  "message": "User created",
  "id": 1
}
```

---

#### `POST /auth/login`

Login and receive a JWT.

**Request body:**
```json
{
  "email": "alice@example.com",
  "password": "secret123"
}
```

**Response `200`:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

The JWT payload contains:
```json
{
  "user_id": 1,
  "email": "alice@example.com",
  "permissions": ["users:read", "roles:manage"],
  "exp": 1234567890
}
```

---

### Users

#### `GET /api/me`

Get the currently authenticated user's profile and roles.

**Auth required:** Yes  
**Permission required:** None

**Response `200`:**
```json
{
  "id": 1,
  "name": "Alice",
  "email": "alice@example.com",
  "roles": [{ "id": 1, "name": "admin" }]
}
```

---

#### `GET /api/users`

List all users.

**Auth required:** Yes  
**Permission required:** `users:read`

**Response `200`:**
```json
[
  {
    "id": 1,
    "name": "Alice",
    "email": "alice@example.com",
    "roles": [{ "id": 1, "name": "admin" }]
  }
]
```

---

#### `POST /api/users`

Create a new user.

**Auth required:** Yes  
**Permission required:** `users:write`

**Request body:**
```json
{
  "name": "Bob",
  "email": "bob@example.com",
  "password": "secret123"
}
```

---

### Roles

#### `GET /api/roles`

List all roles with their permissions.

**Auth required:** Yes  
**Permission required:** `roles:manage`

**Response `200`:**
```json
[
  {
    "id": 1,
    "name": "admin",
    "description": "Full access",
    "permissions": [
      { "id": 1, "name": "users:read" },
      { "id": 2, "name": "users:write" }
    ]
  }
]
```

---

#### `POST /api/roles`

Create a new role.

**Auth required:** Yes  
**Permission required:** `roles:manage`

**Request body:**
```json
{
  "name": "editor",
  "description": "Can read and write content"
}
```

---

#### `POST /api/roles/:roleId/permissions`

Assign a permission to a role.

**Auth required:** Yes  
**Permission required:** `roles:manage`

**Request body:**
```json
{
  "permission_id": 2
}
```

---

#### `POST /api/roles/assign`

Assign a role to a user.

**Auth required:** Yes  
**Permission required:** `roles:manage`

**Request body:**
```json
{
  "user_id": 2,
  "role_id": 1
}
```

**Response `200`:**
```json
{
  "message": "Role assigned"
}
```

---

### Error responses

All errors follow this shape:

```json
{
  "error": "description of what went wrong"
}
```

| Status | Meaning |
|--------|---------|
| `400` | Invalid request body or parameters |
| `401` | Missing or invalid JWT |
| `403` | Valid JWT but insufficient permissions |
| `404` | Resource not found |
| `500` | Internal server error |

---

## Project structure

```
rbac-app/
├── cmd/
│   └── main.go               # Entry point — wires everything together
│
├── internal/
│   ├── config/
│   │   └── config.go         # Loads env vars, builds DB DSN
│   │
│   ├── database/
│   │   └── database.go       # Opens GORM connection
│   │
│   ├── models/
│   │   ├── user.go           # User struct + GORM tags
│   │   ├── role.go           # Role struct + many2many to permissions
│   │   └── permission.go     # Permission struct
│   │
│   ├── handlers/
│   │   ├── auth.go           # Register, Login
│   │   ├── user.go           # GetMe, GetUsers, CreateUser
│   │   └── role.go           # GetRoles, CreateRole, AssignRole
│   │
│   ├── middleware/
│   │   ├── auth.go           # JWT verification, injects user_id + permissions
│   │   └── rbac.go           # RequirePermission(permission string) factory
│   │
│   ├── repository/
│   │   ├── user_repo.go      # DB queries for users (implements interface)
│   │   └── role_repo.go      # DB queries for roles
│   │
│   └── services/
│       ├── auth_service.go   # Business logic: hash password, generate JWT
│       └── user_service.go   # Business logic: user operations
│
├── .env                      # Local environment variables (never commit)
├── .env.example              # Template — safe to commit
├── go.mod
└── go.sum
```

### Layer responsibilities

| Layer | Responsibility |
|-------|---------------|
| `handlers/` | Parse request, call service, return HTTP response |
| `services/` | Business logic — validation, hashing, JWT generation |
| `repository/` | All database queries — nothing else |
| `middleware/` | Cross-cutting concerns — auth, RBAC, logging |
| `models/` | Struct definitions and GORM configuration |
| `config/` | Environment and application configuration |

---

## Key dependencies

| Package | Purpose |
|---------|---------|
| `github.com/gofiber/fiber/v2` | HTTP framework |
| `gorm.io/gorm` | ORM |
| `gorm.io/driver/postgres` | PostgreSQL driver |
| `github.com/golang-jwt/jwt/v4` | JWT creation and verification |
| `golang.org/x/crypto` | bcrypt password hashing |
| `github.com/joho/godotenv` | Load `.env` files |
