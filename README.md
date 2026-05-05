# auth-api-go

A lightweight authentication API built with Go and Gin, featuring user registration, login, and password hashing with bcrypt.

## 🚀 Features

- **User Registration** – Create new user accounts with secure password hashing
- **User Authentication** – Login with first name, last name, and password verification
- **User Retrieval** – Fetch all registered users
- **Password Security** – Passwords hashed with bcrypt
- **Request Logging** – Middleware that logs request duration, method, and status code

## 🛠 Tech Stack

- **Language:** Go 1.25+
- **Framework:** Gin Web Framework
- **Database:** In-memory (Users slice)
- **Security:** Bcrypt for password hashing

## 📦 Dependencies

- `github.com/gin-gonic/gin` – Web framework
- `golang.org/x/crypto/bcrypt` – Password hashing

## 🔧 Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/AuthSysGo.git
cd AuthSysGo

# Download dependencies
go mod download

# Run the application
go run ./internal/main/main.go
```

The server will start on `http://localhost:8080`

## 📌 API Endpoints

### Create Account
**POST** `/accounts/create/`

Request body:
```json
{
  "firstname": "John",
  "lastname": "Doe",
  "password": "securepassword123"
}
```

Response:
```json
{
  "status": "success",
  "message": "Created New User"
}
```

### Fetch All Users
**GET** `/accounts/fetchusers/`

Response:
```json
[
  {
    "firstname": "John",
    "lastname": "Doe",
    "password": "hashed_password_here"
  }
]
```

### Login
**POST** `/accounts/login/`

Form data:
```
firstname: John
lastname: Doe
password: securepassword123
```

Response:
```json
{
  "status": "success",
  "message": "Successfully Authenticated"
}
```

## 📁 Project Structure

```
AuthSysGo/
├── internal/
│   ├── DB/
│   │   └── db.go              # User model and in-memory storage
│   ├── handlers/
│   │   └── authhandler.go     # API endpoint handlers
│   ├── middleware/
│   │   └── middleware.go      # Request logging middleware
│   └── main/
│       └── main.go            # Application entry point
├── go.mod                     # Go module definition
└── README.md
```

## 🔐 Security Notes

⚠️ **This is a learning project.** For production use:
- Replace in-memory storage with a persistent database (PostgreSQL, MongoDB)
- Add JWT token-based authentication
- Implement input validation and sanitization
- Add rate limiting
- Use environment variables for configuration
- Add HTTPS/TLS support
- Implement proper error handling and logging

## 🚀 Future Improvements

- [ ] Persistent database (PostgreSQL)
- [ ] JWT token authentication
- [ ] User roles and permissions
- [ ] Refresh tokens
- [ ] Email verification
- [ ] Password reset functionality
- [ ] API documentation (Swagger)
- [ ] Unit tests

## 👤 Author

Kindness Adediji

## 📄 License

MIT License

## 🤝 Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.
