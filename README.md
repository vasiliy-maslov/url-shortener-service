# URL Shortener Service

A comprehensive, production-ready URL shortener service built in Go. This project is a practical implementation of Clean Architecture (Hexagonal / Ports & Adapters) principles, showcasing a modern, scalable, and maintainable backend system.

The service provides both a public-facing HTTP API for creating and using short links, and an internal gRPC API for inter-service communication. It leverages a full stack of modern technologies, including PostgreSQL for storage, Redis for caching, and NATS for asynchronous event publishing. The entire system is containerized with Docker and orchestrated with Docker Compose.

This project was developed as part of a comprehensive Go mentorship program to achieve a Middle-level engineering proficiency.

## Technology Stack

- **Language:** Go
- **Architecture:** Clean Architecture (Hexagonal / Ports & Adapters), SOLID
- **APIs:**
  - RESTful HTTP (`net/http`)
  - gRPC (`protobuf`)
- **Database:** PostgreSQL
- **Cache:** Redis
- **Message Broker:** NATS
- **Containerization:** Docker & Docker Compose
- **Production-Ready Features:** Multi-stage Docker builds, Graceful Shutdown, Structured Logging (`slog`), Environment-based configuration, Health Checks.

## Architecture Overview

The project strictly follows the Dependency Inversion Principle, ensuring that the core business logic is completely decoupled from external infrastructure concerns.

- **Core (Domain, Services, Ports):** Contains pure business logic without any external dependencies. Defines interfaces (Ports) for interacting with the outside world.
- **Adapters:** Concrete implementations of ports.
  - **Inbound (Driving) Adapters:** `HTTP Server`, `gRPC Server`.
  - **Outbound (Driven) Adapters:** `PostgreSQL Repository`, `Redis Cache`, `NATS Publisher`.
- **Composition Root (`main.go`):** Assembles the application by wiring concrete adapters to the core's ports (Dependency Injection).

## How to Run

> **Prerequisites:** `Docker` and `Docker Compose` must be installed.

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/vasiliy-maslov/url-shortener-service.git
    cd url-shortener-service
    ```

2.  **Run the system with Docker Compose:**
    This command will build the Go application and start all services (app, database, cache, broker) in their respective containers.
    ```bash
    docker-compose up --build
    ```
    The system is now running and available:
    - **HTTP server:** `http://localhost:8080`
    - **gRPC server:** `localhost:8081`

## API Usage

### HTTP API

#### Create a Short URL
- **Request:**
  ```bash
  curl -X POST http://localhost:8080/create \
  -H "Content-Type: application/json" \
  -d '{"url": "https://go.dev/doc/"}'
  ```

#### Redirect to Original URL
- **Request:**
  Replace `YOUR_ALIAS` with an alias received from the create endpoint.
  ```bash
  curl -v http://localhost:8080/redirect/YOUR_ALIAS
  ```

### gRPC API

A sample client is provided to demonstrate inter-service communication.

1.  Ensure the main system is running.
2.  From a separate terminal in the project root, run the client:
    ```bash
    go run ./cmd/client/
    ```

### Asynchronous Events (NATS)

The system publishes a `ClickEvent` for every redirect. A sample subscriber is provided to demonstrate this.

1.  Ensure the main system is running.
2.  From a separate terminal in the project root, run the subscriber:
    ```bash
    go run ./cmd/subscriber/
    ```
3.  Make a redirect request via the HTTP API to see the event in the subscriber's logs.