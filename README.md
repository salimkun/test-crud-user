# Go Fiber User Registration API

This project demonstrates a user registration API built with Go and the Fiber web framework, implementing a clean architecture, Redis caching, and RabbitMQ for asynchronous messaging.

## Features

- **Clean Architecture**: Separates concerns into `delivery`, `usecase`, and `repository` layers.
- **User Registration**: API endpoint for user registration with password hashing.
- **Redis Caching**: Caches user data for faster retrieval.
- **RabbitMQ**: Publishes user registration events to a RabbitMQ queue.
- **API Rate Limiting**: Implemented using Fiber middleware to prevent abuse.
- **Docker Compose**: Easily set up the development environment with Docker.
- **Environment Variables**: Configuration loaded from `.env` file.

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go         # Main application entry point
├── internal/
│   ├── config/
│   │   └── config.go       # Environment variable loading
│   └── platform/
│       ├── cache/
│       │   └── redis.go        # Redis client initialization
│       │   └── redis_cache.go  # Redis Cache implementation
│       └── queue/
│           ├── rabbitmq.go       # RabbitMQ client initialization
│           └── user_publisher.go # User registration event publisher
└── pkg/
    └── user/
        ├── delivery/
        │   └── http/
        │       └── user_handler.go # Fiber handlers for user operations
        ├── repository/
        │   └── mock_repository.go  # Mock user repository (in-memory)
        ├── usecase/
        │   └── user_usecase.go   # User business logic
        └── user.go             # User model and interfaces (Repository, UseCase, Cache, Publisher)
├── Dockerfile              # Dockerfile for the Go application
├── docker-compose.yml      # Docker Compose for services
├── go.mod
└── go.sum
```

## Getting Started

### Prerequisites

- [Go](https://golang.org/doc/install)
- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)

### Setup

1.  **Clone the repository:**

    ```bash
    git clone <repository-url>
    cd <repository-name>
    ```

2.  **Create a `.env` file:**

    Create a file named `.env` in the project root with the following content:

    ```env
    DB_URL="postgres://user:password@postgres:5432/user_db?sslmode=disable"
    REDIS_ADDR="redis:6379" # Use service name for Docker Compose
    RABBITMQ_URL="amqp://guest:guest@rabbitmq:5672/" # Use service name for Docker Compose
    APP_PORT="8080"
    ```

3.  **Run with Docker Compose:**

    ```bash
    docker-compose up --build
    ```

    This will build the Go application, start Redis, RabbitMQ, and the Go API server.

### Running Locally (without Docker Compose)

1.  **Install Go dependencies:**

    ```bash
    go mod tidy
    ```

2.  **Ensure Redis and RabbitMQ are running locally:**

    You will need to have Redis and RabbitMQ installed and running on their default ports (6379 for Redis, 5672 for RabbitMQ).

3.  **Create a `.env` file (if not already created for Docker Compose):**

    Adjust `REDIS_ADDR` and `RABBITMQ_URL` to point to your local instances if they are not `localhost`:

    ```env
    DB_URL="postgres://user:password@localhost:5432/user_db?sslmode=disable"
    REDIS_ADDR="localhost:6379"
    RABBITMQ_URL="amqp://guest:guest@localhost:5672/"
    APP_PORT="8080"
    ```

4.  **Run the application:**

    ```bash
    go run cmd/api/main.go
    ```

## API Endpoints

-   **POST /register**
    -   Registers a new user.
    -   **Sample Request:**
        ```bash
        curl -X POST -H "Content-Type: application/json" \
        -d '{"username": "testuser", "email": "test@example.com", "password": "password123"}' \
        http://localhost:8080/register
        ```
    -   **Request Body:**
        ```json
        {
            "username": "testuser",
            "email": "test@example.com",
            "password": "password123"
        }
        ```
    -   **Response:**
        ```json
        {
            "message": "User registered successfully",
            "user_id": "<uuid>"
        }
        ```

-   **GET /users/:id**
    -   Retrieves a user by ID.
    -   **Sample Request:**
        ```bash
        curl -X GET http://localhost:8080/users/<user_id>
        ```
    -   **Response:**
        ```json
        {
            "id": "<uuid>",
            "username": "testuser",
            "email": "test@example.com",
            "password": "<hashed_password>"
        }
        ```

## Clean Architecture Layers

-   **Delivery (pkg/user/delivery/http)**: Handles HTTP requests and responses. It marshals/unmarshals data and calls the appropriate use case.
-   **Use Case (pkg/user/usecase)**: Contains the business logic. It orchestrates interactions between repositories and other services (e.g., cache, message queue).
-   **Repository (pkg/user/repository)**: Defines the contract for data persistence. The current implementation uses an in-memory mock, but this can be easily swapped for a database implementation (e.g., MongoDB).
-   **Platform (internal/platform)**: Contains infrastructure-level concerns like Redis client, RabbitMQ client, etc.
-   **Config (internal/config)**: Handles loading environment variables.

## Future Improvements

-   Replace mock repository with a persistent database (e.g., MongoDB, PostgreSQL).
-   Implement user login and authentication (JWT).
-   Add more CRUD operations (Update, Delete) for users.
-   Implement a RabbitMQ consumer for user registration events.
-   Add comprehensive unit and integration tests.
-   Implement structured logging.
