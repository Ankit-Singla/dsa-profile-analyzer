# DSA Profile Analyzer

A production-ready Go backend service for analyzing coding platform profiles (LeetCode) to help interviewers assess candidates' data structures and algorithms expertise.

## Features

- **Profile Analysis**: Fetch and analyze user profiles from LeetCode
- **Problem Statistics**: Get detailed stats on specific coding problems
- **Interview Set Creation**: Create curated problem sets for interviews
- **Clean Architecture**: Well-organized code with separation of concerns
- **Dependency Injection**: Loosely coupled, testable components
- **Structured Logging**: Comprehensive logging with Zap logger
- **Error Handling**: Graceful error handling with meaningful messages
- **Unit Tests**: Comprehensive test coverage for services and handlers
- **Docker Support**: Production-ready Dockerfile for containerization
- **CI/CD Ready**: GitHub Actions workflow included

## Tech Stack

- **Go 1.21**: Modern Go with modules
- **Gin**: High-performance web framework
- **Zap**: Structured logging
- **Docker**: Containerization
- **GitHub Actions**: CI/CD pipeline

## Project Structure

```
dsa-profile-analyzer/
├── cmd/
│   └── server/
│       └── main.go                    # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go                  # Configuration management
│   ├── models/
│   │   └── models.go                  # Data models and DTOs
│   ├── clients/
│   │   └── leetcode.go                # LeetCode API client
│   ├── services/
│   │   └── profile_service.go         # Business logic
│   ├── handlers/
│   │   └── profile_handler.go         # HTTP request handlers
│   ├── middleware/
│   │   └── logging.go                 # Middleware (logging, CORS)
│   └── logger/
│       └── logger.go                  # Logger initialization
├── tests/
│   ├── services/
│   │   └── profile_service_test.go   # Service tests
│   └── handlers/
│       └── profile_handler_test.go   # Handler tests
├── .github/
│   └── workflows/
│       └── ci.yml                     # GitHub Actions CI pipeline
├── Dockerfile                          # Container image definition
├── Makefile                            # Build and run commands
├── go.mod                              # Go module definition
├── go.sum                              # Dependency lock file
├── .gitignore                          # Git ignore rules
└── README.md                           # This file
```

## API Endpoints

### Health Check
```bash
GET /health
```
Response: `200 OK`
```json
{
  "status": "healthy",
  "service": "dsa-profile-analyzer"
}
```

### Get User Profile
```bash
GET /profile/:username
```
Response: `200 OK`
```json
{
  "username": "user123",
  "realName": "John Doe",
  "ranking": 1500,
  "reputation": 850,
  "totalAccepted": 345,
  "totalSubmits": 500,
  "totalQuestions": 150,
  "easyAccepted": 100,
  "mediumAccepted": 35,
  "hardAccepted": 8
}
```

### Check Problem Status
```bash
GET /problem-check/:username/:problemSlug
```
Response: `200 OK`
```json
{
  "problemSlug": "two-sum",
  "problemTitle": "Two Sum",
  "difficulty": "Easy",
  "acceptedRate": 0.47,
  "submitCount": 1500000,
  "acceptedCount": 700000
}
```

### Create Interview Set
```bash
POST /interview-set
```
Request Body:
```json
{
  "title": "Round 1 - Easy Problems",
  "problems": ["two-sum", "add-two-numbers", "longest-substring"],
  "difficulty": "Easy",
  "description": "Initial screening round"
}
```
Response: `201 Created`
```json
{
  "title": "Round 1 - Easy Problems",
  "problems": ["two-sum", "add-two-numbers", "longest-substring"],
  "difficulty": "Easy",
  "description": "Initial screening round"
}
```

## Configuration

Configuration is managed via environment variables. Create a `.env` file in the project root:

```env
PORT=8080
ENV=development
LOG_LEVEL=info
LEETCODE_API_URL=https://leetcode.com/graphql
READ_TIMEOUT_SECS=10
WRITE_TIMEOUT_SECS=10
```

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | 8080 | Server port |
| `ENV` | development | Environment (development/production) |
| `LOG_LEVEL` | info | Logging level (debug/info/warn/error) |
| `LEETCODE_API_URL` | https://leetcode.com/graphql | LeetCode API endpoint |
| `READ_TIMEOUT_SECS` | 10 | HTTP read timeout in seconds |
| `WRITE_TIMEOUT_SECS` | 10 | HTTP write timeout in seconds |

## Installation

### Prerequisites

- Go 1.21 or higher
- Make (optional, but recommended)
- Docker (for containerization)

### Setup

1. Clone the repository:
```bash
git clone https://github.com/AnkitSingla/dsa-profile-analyzer.git
cd dsa-profile-analyzer
```

2. Install dependencies:
```bash
make install-deps
# or
go mod download
go mod tidy
```

## Building

### Local Build
```bash
make build
```

### Docker Build
```bash
make docker-build
```

## Running

### Local Development
```bash
make dev
```

### Production Mode
```bash
make run
```

### Docker Container
```bash
make docker-run
```

### With Custom Port
```bash
PORT=3000 make run
```

## Testing

### Run All Tests
```bash
make test
```

### Run Tests with Coverage
```bash
make test-coverage
```

### Run Specific Test Suite
```bash
go test -v ./internal/services/...
go test -v ./internal/handlers/...
```

## Code Quality

### Format Code
```bash
make fmt
```

### Run Linter
```bash
make lint
```

## Architecture

### Clean Architecture Layers

1. **Models Layer** (`internal/models/`)
   - Data structures and DTOs
   - Contains no business logic

2. **Client Layer** (`internal/clients/`)
   - External API integrations
   - LeetCode API communication

3. **Service Layer** (`internal/services/`)
   - Business logic implementation
   - Input validation
   - Data orchestration

4. **Handler Layer** (`internal/handlers/`)
   - HTTP request handling
   - Response formatting
   - Status code management

5. **Middleware** (`internal/middleware/`)
   - Request logging
   - CORS handling
   - Recovery from panics

### Dependency Injection

All components use constructor injection for testability:

```go
leetCodeClient := clients.NewLeetCodeClient(cfg.LeetCodeAPIURL, log)
profileService := services.NewProfileService(leetCodeClient, log)
profileHandler := handlers.NewProfileHandler(profileService, log)
```

### Error Handling

- Errors are handled at boundaries (HTTP handlers)
- Services return descriptive errors
- Errors are logged with context
- HTTP responses include error codes and messages

## Logging

The application uses structured logging with Zap:

```go
logger.Info("successfully retrieved user profile",
    zap.String("username", username),
    zap.Int("ranking", profile.Ranking),
)
```

Log levels:
- `debug`: Detailed debugging information
- `info`: General informational messages
- `warn`: Warning messages
- `error`: Error messages

## Deployment

### Render.com Deployment

1. Push your code to GitHub
2. Create a new Web Service on Render.com
3. Connect your GitHub repository
4. Set environment variables:
   - `PORT`: 8080
   - `ENV`: production
   - `LOG_LEVEL`: info
5. Set the build command: `make build`
6. Set the start command: `./bin/server`
7. Deploy!

### Docker Deployment

```bash
# Build image
docker build -t dsa-profile-analyzer .

# Run container
docker run -p 8080:8080 \
  -e ENV=production \
  -e PORT=8080 \
  dsa-profile-analyzer:latest
```

## CI/CD Pipeline

The project includes a GitHub Actions workflow (`.github/workflows/ci.yml`) that:

- Runs on every push and pull request
- Executes all tests
- Checks code formatting
- Builds the Docker image
- Generates coverage reports

## Contributing

1. Create a feature branch
2. Make your changes
3. Run tests and linter: `make test lint`
4. Format code: `make fmt`
5. Create a pull request

## Known Limitations

- Currently supports LeetCode only
- Authentication not yet implemented
- User problem completion status verification pending

## Future Enhancements

- [ ] Support additional platforms (CodeSignal, HackerRank, etc.)
- [ ] User authentication and authorization
- [ ] Interview history tracking
- [ ] Candidate scoring algorithms
- [ ] Real-time interview feedback
- [ ] WebSocket support for live sessions
- [ ] Database integration for persistent storage
- [ ] Advanced filtering and search capabilities

## Troubleshooting

### Port Already in Use
```bash
PORT=3000 make run
```

### Docker Build Fails
```bash
# Clear Docker cache
docker system prune -a

# Rebuild
make docker-build
```

### Tests Failing
```bash
# Ensure dependencies are installed
make install-deps

# Run tests with verbose output
go test -v ./...
```

## License

This project is open source and available under the MIT License.

## Support

For issues, questions, or suggestions, please:
- Create an issue on GitHub
- Review the API documentation above
- Check the logs for error details

## Author

**Ankit Singla**
- GitHub: [@AnkitSingla](https://github.com/AnkitSingla)

---

**Last Updated**: 2024
**Go Version**: 1.21+
**Status**: Production Ready ✅
