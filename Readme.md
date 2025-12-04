# 📦 Backend Service — Compliance Report API
This backend service is built using **Golang**, **Gin Gonic**, and **PostgreSQL**.  
Its purpose is to provide API endpoints for generating **Area Chart** and **Brand Grid** data based on:

- Filter area
- Filter date from - date to

---

##  Tech Stack
- **Go 1.21+**
- **Gin Gonic**
- **PostgreSQL**
- **Go SQL Driver** (`lib/pq`)
- **Golang Clean Architecture pattern**
- `.env` configuration


---

##  Environment Variables
File: `.env`


DB_HOST=DB_HOST
DB_PORT=DB_PORT
DB_USER=DB_USER
DB_PASS=YOUR_PASSWORD
DB_NAME=YOURE_DB_NAME
SERVER_PORT=PORT


---

##  Install & Run

### Install dependencies
```go
go mod tidy
```

go run main.go

Test API via Postman

CORS Support

Author

Backend Documentation Imanul Aufa © 2025


