# User Age API

A simple REST API built using Go and Fiber to manage users and calculate age from date of birth.

## Features
- Create user (POST)
- Get user by ID with age calculation (GET)
- Update user details (PUT)
- Delete user (DELETE)

## Tech Stack
- Go
- Fiber framework

## How to Run
1. Install Go
2. Clone the repository
3. Run the server:
   go run cmd/server/main.go

Server runs at:
http://127.0.0.1:3000

## API Endpoints

### Create User
POST /users  
Body:
{
  "name": "Alice",
  "dob": "1990-05-10"
}

### Get User
GET /users/{id}

### Update User
PUT /users/{id}

### Delete User
DELETE /users/{id}

## Note
This project uses in-memory storage. Data will reset when the server restarts.
