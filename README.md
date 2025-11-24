# Bookstore API (Golang + Gin + PostgreSQL)

A clean and well-structured **RESTful Bookstore Backend API** built using **Golang**, **Gin Web Framework**, **GORM**, and **PostgreSQL**. This project provides endpoints for managing **Books**, **Authors**, and their relationships.

---

## 📘 Features

- Create, Read, Update, Delete **Books**
- Create, Read, Update, Delete **Authors**
- Author–Book relationship support
- PostgreSQL database integration
- Auto migration using GORM
- Environment-based configuration (`.env`)
- Clean folder structure (MVC-like)

---

## 🛠️ Technologies Used

- **Go 1.22+**
- **Gin Web Framework**
- **GORM ORM**
- **PostgreSQL**
- **godotenv**

---

## 📂 Project Structure

```
Bookstore/
├── cmd/
├── config/
├── handlers/
├── database/
├── models/
├── routes/
├── go.mod
├── go.sum
├── .gitignore
├── README.md
└── .env.example
```

---

## ⚙️ Environment Variables

Create a `.env` file in your root directory and provide the following values.

### `.env.example`

```
HOST=localhost
DB_PORT=5432
SERVER_PORT=8080
USER=postgres
PASSWORD=your_db_password
DB_NAME=bookstore_db
DB_SSLMODE=disable


```

---

## 🚀 Getting Started

### 1. Clone the repository

```
git clone https://github.com/yourusername/bookstore-api.git
cd bookstore-api
```

### 2. Install dependencies

```
go mod tidy
```

### 3. Create your `.env` file

Copy the example env:

```
cp .env.example .env
```

Fill in your DB credentials.

### 4. Run the server

```
go run main.go
```

Server will run on:

```
http://localhost:8080
```

---

## 📚 API Endpoints

### **Authors**

| Method | Endpoint     | Description         |
| ------ | ------------ | ------------------- |
| GET    | /authors     | Get all authors     |
| POST   | /authors     | Create a new author |
| GET    | /authors/:id | Get author by ID    |
| PUT    | /authors/:id | Update an author    |
| DELETE | /authors/:id | Delete an author    |

### **Books**

| Method | Endpoint   | Description       |
| ------ | ---------- | ----------------- |
| GET    | /books     | Get all books     |
| POST   | /books     | Create a new book |
| GET    | /books/:id | Get book by ID    |
| PUT    | /books/:id | Update a book     |
| DELETE | /books/:id | Delete a book     |

---

## 📄 License

This project is open-source and available for personal or educational use.

---

## 👤 Author

Your Name (replace with your actual name or GitHub username)
