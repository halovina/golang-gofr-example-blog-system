# golang-gofr-example-blog-system
Example RESTful API for a simple blog system with GoFr framework

## Setup and Running Instructions
To set up and run the project, execute the following command:
```bash
docker-compose up -d
```

## Architecture Explanation
This project utilizes a Hexagonal Architecture (also known as Ports and Adapters architecture). This approach aims to create loosely coupled application components that can be easily tested, maintained, and adapted to changing external dependencies (such as databases, UI frameworks, or third-party services).

**Core (Domain Layer):** Contains the business logic and domain models, completely independent of external concerns. It defines "ports" (interfaces) for incoming (driven) and outgoing (driving) interactions.

**Ports:**
*   **Input Ports (Driving Ports):** Interfaces defined by the core business logic, implemented by the application layer. Handlers (like HTTP or CLI) "drive" the application through these ports.
*   **Output Ports (Driven Ports):** Interfaces defined by the core business logic, implemented by the infrastructure layer. The application "drives" external systems (like databases or message queues) through these ports.

**Adapters (Infrastructure Layer):** Implement the ports defined by the core. They adapt external technologies to the core's interfaces.
*   **Driving Adapters:** Implement input ports (e.g., HTTP handlers, gRPC servers). They translate external requests into calls to the core business logic.
*   **Driven Adapters:** Implement output ports (e.g., database repositories, external API clients). They translate calls from the core into specific technology interactions.

This architecture ensures that the core business logic remains isolated and testable, protected from changes in external technologies.

## Technology Choices Justification

*   **Go (Golang):** Chosen for its excellent performance, strong concurrency model (goroutines and channels), and static typing. It's well-suited for building efficient and scalable backend services and APIs. The `gofr` framework provides a lightweight and opinionated way to build web services in Go.
*   **PostgreSQL:** Selected as the primary database due to its robustness, reliability, advanced features (e.g., JSONB, full-text search), and strong support for relational data integrity. It's a mature and widely-used open-source relational database.

## Known Limitations and Future Improvements

**Known Limitations:**
*   **Basic Authentication:** The current authentication is a basic JWT implementation without refresh tokens or advanced security features like OAuth2.
*   **No Caching Layer:** There is no caching mechanism implemented, which might impact performance under high load for frequently accessed data.
*   **Limited Error Handling Detail:** Error responses might be generic and lack specific details for clients to handle different error types gracefully.
*   **No API Versioning:** The API does not explicitly support versioning, which can be a challenge for long-term API evolution.

**Future Improvements:**
*   **Implement OAuth2/OpenID Connect:** Enhance authentication with a more robust and standard-compliant solution.
*   **Add a Caching Layer (e.g., Redis):** Introduce Redis for caching frequently accessed data to improve response times and reduce database load.
*   **Implement a Request Validator:** Use a library like `go-playground/validator` for more comprehensive request payload validation in handlers.
*   **API Rate Limiting:** Implement rate limiting to protect the API from abuse and ensure fair usage.
*   **Container Orchestration (Kubernetes):** Prepare for deployment on Kubernetes by externalizing configurations and implementing health checks.
*   **More Comprehensive Unit and Integration Tests:** Increase test coverage, especially for edge cases and integration points.
*   **Asynchronous Processing:** For long-running tasks (e.g., sending emails), consider using message queues (e.g., RabbitMQ, Kafka) for asynchronous processing.

## Test Coverage Report

To run unit tests:
```bash
make test
```

To generate a test coverage report:
```bash
make test-cover
```

