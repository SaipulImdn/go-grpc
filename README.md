# Go gRPC Project

A clean architecture implementation of a gRPC service in Go with user management functionality.

## Project Structure

```
├── cmd/
│   ├── client/          # gRPC client example
│   └── server/          # gRPC server
├── internal/
│   ├── config/          # Configuration management
│   ├── delivery/grpc/   # gRPC handlers
│   ├── domain/          # Domain entities and interfaces
│   ├── repository/      # Data access layer
│   └── usecase/         # Business logic layer
├── proto/               # Protocol buffer definitions
└── pkg/                 # Public packages
```

## Features

- Clean Architecture implementation
- gRPC with Protocol Buffers
- In-memory user repository
- CRUD operations for users
- Server reflection enabled
- Configuration management
- Example client implementation

## Getting Started

### Prerequisites

- Go 1.23 or later
- Protocol Buffers compiler (protoc)

### Installation

1. Clone the repository
2. Install dependencies:
   ```bash
   make deps
   ```

3. Generate protobuf files:
   ```bash
   make proto
   ```

### Running the Application

1. Start the gRPC server:
   ```bash
   make run-server
   ```

2. In another terminal, run the client example:
   ```bash
   make run-client
   ```

### Building

Build both server and client binaries:
```bash
make build
```

### Testing

Run tests:
```bash
make test
```

## Configuration

The server can be configured using environment variables:

- `GRPC_PORT`: gRPC server port (default: 50051)

## API Endpoints

The UserService provides the following gRPC methods:

- `CreateUser`: Create a new user
- `GetUser`: Retrieve a user by ID
- `UpdateUser`: Update an existing user
- `DeleteUser`: Delete a user
- `ListUsers`: List users with pagination
