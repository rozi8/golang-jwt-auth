# Golang JWT Auth

Implementasi sederhana autentikasi berbasis JWT.

## Fitur

* Register & Login
* Generate dan verifikasi JWT
* Protected routes

## Teknologi

* Go 1.22+
* Gin
* JWT (golang-jwt)
* GORM + SQLite

## Cara Menjalankan

```bash
go mod
go run main.go
```

## Struktur

```
.
├── controllers

├── middleware

├── models

├── routes

└── main.go
```

## Endpoints

* `POST /register`
* `POST /login`
* `GET /protected` (JWT required)

## Environment

```
JWT_SECRET=your_secret
```

