# 📝 Notes System Backend (notes-back)

[![Go Version](https://img.shields.io/badge/go-1.23%2B-blue)](https://golang.org/) [![Build](https://img.shields.io/badge/build-passing-brightgreen)]() [![Swagger Docs](https://img.shields.io/badge/docs-Swagger-orange)](http://localhost:8080/swagger/index.html#/)

A simple RESTful API for managing users and their notes, built with Go, GORM, and Gorilla Mux, using SQLite. Includes migrations, seeding, and Swagger docs.

> ⚡ **Personal Note:**
> - I chose SQLite because I'm just trying out Go. My main stack is Java and TypeScript, but I like to explore other languages.
> - Go (Golang) feels very different from what I'm used to—it's a fun experiment!

## 🚀 Quick Start
1. **Clone & Install:**
   ```bash
   git clone <repo-url>
   cd notes-back
   go mod download
   ```
2. **Run:**
   ```bash
   make run
   # or build: make build && ./notes-back
   ```
3. **API Docs:**
   - [Swagger UI](http://localhost:8080/swagger/index.html#/)

## 🔑 Main Endpoints
- `POST   /api/clients` — Create user
- `GET    /api/clients` — List users
- `GET    /api/clients/{id}` — Get user
- `PATCH  /api/clients/{id}` — Update user
- `DELETE /api/clients/{id}` — Delete user
- `GET/POST/PUT/DELETE /api/clients/{clientId}/notes` — Manage notes

## 🗂️ Structure
```
notes-back/
├── src/           # Source code
├── db.sqlite      # SQLite DB
├── docs/          # Swagger/OpenAPI
├── Makefile       # Build/run
└── README.md
```

## ⚙️ Features
- User & notes CRUD
- Pagination
- Password hashing
- Migrations & seeders
- Swagger docs
