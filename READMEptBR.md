# 📝 Notes System Backend (notes-back)

[![Go Version](https://img.shields.io/badge/go-1.23%2B-blue)](https://golang.org/) [![Build](https://img.shields.io/badge/build-passing-brightgreen)]() [![Swagger Docs](https://img.shields.io/badge/docs-Swagger-orange)](http://localhost:8080/swagger/index.html#/)

Uma API RESTful simples para gerenciar usuários e suas notas, construída com Go, GORM e Gorilla Mux, usando SQLite. Inclui migrações, seeders e documentação Swagger.

> ⚡ **Nota Pessoal:**
> - Escolhi SQLite porque estou apenas testando Go. Minha stack principal é Java e TypeScript, mas gosto de explorar outras linguagens.
> - Go (Golang) é bem diferente do que estou acostumado é um experimento divertido!

## 🚀 Início Rápido
1. **Clone & Instale:**
   ```bash
   git clone <repo-url>
   cd notes-back
   go mod download
   ```
2. **Execute:**
   ```bash
   make run
   # ou: make build && ./notes-back
   ```
3. **Docs da API:**
   - [Swagger UI](http://localhost:8080/swagger/index.html#/)

## 🔑 Endpoints Principais
- `POST   /api/clients` — Criar usuário
- `GET    /api/clients` — Listar usuários
- `GET    /api/clients/{id}` — Buscar usuário
- `PATCH  /api/clients/{id}` — Atualizar usuário
- `DELETE /api/clients/{id}` — Remover usuário
- `GET/POST/PUT/DELETE /api/clients/{clientId}/notes` — Gerenciar notas

## 🗂️ Estrutura
```
notes-back/
├── src/           # Código-fonte
├── db.sqlite      # Banco SQLite
├── docs/          # Swagger/OpenAPI
├── Makefile       # Build/run
└── README.md
```

## ⚙️ Funcionalidades
- CRUD de usuários e notas
- Paginação
- Hash de senha
- Migrações e seeders
- Documentação Swagger
