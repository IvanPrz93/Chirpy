# Chirpy API

**Chirpy** is a backend REST API written in Go that mimics core functionality of a social media platform like Twitter.

It supports user authentication, posting short messages (“chirps”), token-based authorization using JWTs, and premium feature handling via webhook integration.

---

# Features

* User registration and login with **secure password hashing (Argon2id)**
* JWT-based authentication (**access + refresh tokens**)
* Token revocation and refresh flow
* CRUD operations for posts ("chirps")
* Authorization checks for protected actions
* Webhook support for external billing system (Polka)
* PostgreSQL database integration

---

# Tech Stack

* **Go (Golang)**
* **PostgreSQL**
* **JWT (JSON Web Tokens)**
* **Argon2id password hashing**

---

# Requirements

Before running Chirpy, make sure you have:

* **Go installed**
  [https://go.dev/doc/install](https://go.dev/doc/install)

* **PostgreSQL installed**
  [https://www.postgresql.org/download/](https://www.postgresql.org/download/)

---

# Environment Variables

Chirpy requires a `.env` file with the following variables:

```env
DB_URL=postgres://username:password@localhost:5432/chirpy?sslmode=disable
PLATFORM=dev
SECRET=your_32_byte_random_secret
POLKA_KEY=your_polka_api_key
```

### Variable Details

* **DB_URL** → PostgreSQL connection string
* **PLATFORM** → must be `"dev"` to enable admin endpoints
* **SECRET** → 32-byte random string used to sign JWTs
* **POLKA_KEY** → API key used to validate webhook requests

---

# Installation & Running

Clone the repository:

```bash
git clone https://github.com/YOUR_USERNAME/chirpy.git
cd chirpy
```

Install dependencies:

```bash
go mod tidy
```

Run the server:

```bash
go run main.go
```

By default, the server will start on:

```
http://localhost:8080
```

---

# Authentication Overview

Chirpy uses two types of tokens:

### Access Token

* Sent in headers:

  ```
  Authorization: Bearer <access_token>
  ```
* Valid for **1 hour**
* Required for protected endpoints

### Refresh Token

* Used to generate new access tokens
* Stored in database
* Can be revoked

---

# API Endpoints

---

## Admin

### Reset Database

```
POST /admin/reset
```

* Deletes all data
* Only works if `PLATFORM=dev`

---

## Users

### Create User

```
POST /api/users
```

**Request:**

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

* Password is hashed using Argon2id
* Returns user data (without password)

---

### Login

```
POST /api/login
```

**Request:**

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**

* User data
* Access token
* Refresh token

---

### Update User

```
PUT /api/users
```

**Headers:**

```
Authorization: Bearer <access_token>
```

**Request:**

```json
{
  "email": "new@email.com",
  "password": "newpassword"
}
```

* Updates authenticated user only
* Returns updated user (without password)
* `401` if token invalid/missing

---

## Chirps

### Create Chirp

```
POST /api/chirps
```

**Headers:**

```
Authorization: Bearer <access_token>
```

**Request:**

```json
{
  "body": "Hello world!"
}
```

Rules:

* Max **140 characters**
* Filters inappropriate words

---

### Get All Chirps

```
GET /api/chirps
```

**Optional Query Params:**

* `author_id`
* `sort` → `asc` or `desc`

---

### Get Chirp by ID

```
GET /api/chirps/{chirpID}
```

---

### Delete Chirp

```
DELETE /api/chirps/{chirpID}
```

**Headers:**

```
Authorization: Bearer <access_token>
```

Responses:

* `204` → success
* `403` → not the author
* `404` → not found

---

## Tokens

### Refresh Access Token

```
POST /api/refresh
```

**Headers:**

```
Authorization: Bearer <refresh_token>
```

* Returns new valid token
* `401` if invalid, expired, or revoked

---

### Revoke Refresh Token

```
POST /api/revoke
```

**Headers:**

```
Authorization: Bearer <refresh_token>
```

* Marks token as revoked in DB

---

## Webhooks (Polka Integration)

### Upgrade User to Chirpy Red

```
POST /api/polka/webhooks
```

**Headers:**

```
Authorization: ApiKey <POLKA_KEY>
```

**Request:**

```json
{
  "event": "user.upgraded",
  "data": {
    "user_id": "uuid"
  }
}
```

Behavior:

* Ignores all events except `user.upgraded`
* Marks user as **Chirpy Red (premium)**

Responses:

* `204` → success or ignored event
* `401` → invalid API key
* `404` → user not found

---

# Example Workflow

```bash
# Create user
curl -X POST http://localhost:8080/api/users \
-d '{"email":"test@test.com","password":"123456"}'

# Login
curl -X POST http://localhost:8080/api/login \
-d '{"email":"test@test.com","password":"123456"}'

# Create chirp
curl -X POST http://localhost:8080/api/chirps \
-H "Authorization: Bearer TOKEN" \
-d '{"body":"My first chirp"}'
```

---

# Security Notes

* Passwords are hashed using **Argon2id**
* JWTs are signed using a secret key
* Refresh tokens are:

  * Stored in DB
  * Expirable
  * Revocable
* Protected routes require valid authentication headers

---
