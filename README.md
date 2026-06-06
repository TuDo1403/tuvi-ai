# TuVi Chart Analysis System

A comprehensive Tử Vi (Vietnamese astrology) chart analysis system with dual operation modes: API server for ChatGPT Custom GPT integration and CLI tool for local usage.

## 🏗️ Architecture Overview

The system is built with a clean, modular architecture supporting two distinct operation modes:

### 🌐 Server Mode (API)

- **Purpose**: Provides HTTP API endpoints for ChatGPT Custom GPT integration
- **Port**: 8081 (configurable)
- **Features**: RESTful API, Swagger documentation, CORS support
- **Endpoints**:
  - `/lookup-tuvi` - Query the Tử Vi knowledge base
  - `/generate-tuvi-chart` - Generate complete Tử Vi charts
  - `/shift-time` - Date/time manipulation utilities
  - `/swagger/` - Interactive API documentation

### 💻 CLI Mode (Local)

- **Purpose**: Interactive command-line tool for local usage
- **Features**: REPL interface, single-question mode, comprehensive error handling
- **Usage**: Direct interaction with the Tử Vi analysis system

## 📁 Project Structure

```
tuvi/
├── cmd/                          # Application entry points
│   ├── server/                   # API server for ChatGPT Custom GPT
│   │   └── main.go
│   └── cli/                      # CLI tool for local usage
│       └── main.go
├── internal/                     # Internal packages
│   ├── agent/                    # AI agent implementations
│   │   ├── agent.go             # Base agent interface and types
│   │   ├── client.go            # OpenAI client management
│   │   ├── errors.go            # Custom error types
│   │   ├── factory.go           # Agent factory pattern
│   │   ├── knowledge_agent.go       # Knowledge base agent  
│   │   ├── planner_agent.go         # Planner agent
│   │   └── agent.go                 # Base agent interface
│   ├── config/                   # Configuration management
│   │   └── config.go
│   ├── server/                   # HTTP server logic
│   │   └── server.go            # Request handlers and routing
│   ├── tool/                     # Business logic tools
│   │   ├── chart/               # Chart calculation engine
│   │   ├── datetime/            # Date/time utilities
│   │   ├── lunar_solar/         # Lunar-solar calendar conversion
│   │   └── handlers.go          # Tool orchestration
│   └── util/                     # Utility functions
├── deployments/                  # Docker and deployment files
│   ├── Dockerfile.server        # Server container image
│   ├── Dockerfile.cli           # CLI container image
│   └── docker-compose.yml       # Multi-service orchestration
├── bin/                          # Built binaries (created by make build)
├── data/                         # Data files and resources
└── tools/                        # Development and utility scripts
```

## 🚀 Quick Start

### Prerequisites

- Go 1.23 or later
- OpenAI API keys
- Docker (optional, for containerized deployment)

### 1. Environment Setup

```bash
# Clone the repository
git clone <repository-url>
cd tuvi

# Setup development environment (creates .env and downloads dependencies)
make setup
```

### 2. Required Environment Variables

Edit the `.env` file with your API keys:

```bash
# Essential configuration
OPENAI_API_KEY=your_openai_api_key_here
SEMANTIC_SEARCH_API_KEY=your_semantic_search_api_key_here
TUVI_VECTOR_STORE_ID=your_vector_store_id_here
```

### 3. Build and Run

#### Quick Commands

```bash
# Build both server and CLI for current platform
make build

# Run server (default)
make run

# Run CLI
make run COMPONENT=cli

# Show all available commands
make help
```

#### Server Mode (API)

```bash
# Build and run server
make build COMPONENT=server
make run COMPONENT=server

# Or run directly without building
make run
```

#### CLI Mode (Local)

```bash
# Build and run CLI
make build COMPONENT=cli
make run COMPONENT=cli

# Or run directly
go run ./cmd/cli
```

## 🛠️ Flexible Build System

The Makefile supports flexible building with flags for different components and platforms:

### Variables

- **COMPONENT**: `all` (default), `server`, `cli`
- **PLATFORM**: `local` (default), `linux`, `windows`, `darwin`
- **VERBOSE**: `false` (default), `true`

### Build Examples

```bash
# Basic builds
make build                                    # Both components, current platform
make build COMPONENT=server                   # Server only
make build COMPONENT=cli                      # CLI only

# Cross-platform builds
make build PLATFORM=linux                    # Both for Linux
make build PLATFORM=windows                  # Both for Windows
make build PLATFORM=darwin                   # Both for macOS

# Combined flags
make build COMPONENT=server PLATFORM=linux   # Server for Linux
make build COMPONENT=cli PLATFORM=windows    # CLI for Windows

# Build for all platforms
make build-all-platforms                      # All components, all platforms
make build-all-platforms COMPONENT=server    # Server for all platforms
```

### Binary Naming Convention

- **Local builds**: `tuvi-server`, `tuvi-cli`
- **Cross-platform**: `tuvi-server-linux`, `tuvi-cli-windows.exe`
- **Windows**: Automatic `.exe` suffix

### Run Examples

```bash
make run                    # Run server (default)
make run COMPONENT=server   # Run server explicitly
make run COMPONENT=cli      # Run CLI
```

### Test Examples

```bash
make test                   # Normal tests
make test VERBOSE=true      # Verbose tests
make test-coverage          # Generate coverage report
```

### Docker Examples

```bash
# Build Docker images
make docker-build                    # Both images
make docker-build COMPONENT=server   # Server image only
make docker-build COMPONENT=cli      # CLI image only

# Run Docker containers
make docker-run COMPONENT=server     # Run server container
make docker-run COMPONENT=cli        # Run CLI container (interactive)

# Docker Compose
make docker                          # Build and run with docker-compose
make docker-down                     # Stop services
```

### Clean Examples

```bash
make clean                    # Clean everything
make clean COMPONENT=server   # Clean only server binaries
make clean COMPONENT=cli      # Clean only CLI binaries
```

## 🐳 Docker Deployment

### Server Deployment

```bash
# Build and run server
make docker-build COMPONENT=server
make docker-run COMPONENT=server

# Or use docker-compose for full stack
make docker
```

### CLI Usage

```bash
# Build and run CLI interactively
make docker-build COMPONENT=cli
make docker-run COMPONENT=cli
```

### Full Stack with Docker Compose

```bash
# Start all services
cd deployments
docker-compose up -d

# Or use make command
make docker
```

## 🔧 Configuration

The system supports comprehensive configuration through environment variables:

### Core Configuration

### Required Environment Variables (Sensitive Data)

- `OPENAI_API_KEY` - OpenAI API key for general operations (required)
- `SEMANTIC_SEARCH_API_KEY` - OpenAI API key for semantic search (required)

### Optional Environment Variable Overrides

- `TUVI_VECTOR_STORE_ID` - Vector store ID for knowledge base (deployment-specific)
- `PORT` - Server port (default: 8081)
- `TUVI_PRODUCTION` - Production mode flag
- `TUVI_LOG_LEVEL` - Log level override (trace, debug, info, warn, error, crit)
- `TUVI_LOG_FORMAT` - Log format override (terminal, json)

### YAML Configuration

Most configuration is now managed via `config.yaml` for consistency:

- Model settings (knowledge_model, planner_model, base_model)
- Token limits (max_output_tokens, knowledge_max_tokens, etc.)
- Timeouts (default_timeout, knowledge_timeout, planner_timeout)
- Server settings (read_timeout, write_timeout, etc.)
- File paths (instruction_file_path)
- Buffer sizes, agent configuration, rate limiting, and more

See `config.yaml` and `CONFIG.md` for complete configuration options.

## 📚 API Documentation

### Interactive Documentation

Visit `http://localhost:8081/swagger/` for interactive API documentation when running the server.

### Key Endpoints

#### Lookup Tử Vi Knowledge

```bash
POST /lookup-tuvi
Content-Type: application/json

{
  "question": "What does the Purple Star represent in Tử Vi?"
}
```

#### Generate Tử Vi Chart

```bash
POST /generate-tuvi-chart
Content-Type: application/json

{
  "minute": 30,
  "hour": 13,
  "day": 14,
  "month": 3,
  "year": 2000,
  "birth_date_solar": true,
  "male": true,
  "asking_day": 0,
  "asking_month": 0,
  "asking_year": 0,
  "asking_date_solar": false
}
```

## 🛠️ Development

### Available Make Commands

#### Build Commands
```bash
make build                          # Build applications (supports COMPONENT and PLATFORM flags)
make build-all-platforms            # Build for all platforms
```

#### Run Commands
```bash
make run                            # Run application (supports COMPONENT flag)
```

#### Test Commands
```bash
make test                           # Run tests (supports VERBOSE flag)
make test-coverage                  # Generate coverage report
make qa                             # Run quality checks (format, vet, test)
```

#### Docker Commands
```bash
make docker                         # Build and run with docker-compose
make docker-build                   # Build Docker images (supports COMPONENT flag)
make docker-run                     # Run Docker container (supports COMPONENT flag)
make docker-down                    # Stop docker services
```

#### Utility Commands
```bash
make clean                          # Clean build artifacts (supports COMPONENT flag)
make deps                           # Install and update dependencies
make setup                          # Setup development environment
make info                           # Show project and build information
make list                           # List built binaries
make help                           # Show all commands with usage examples
```

### Testing

```bash
# Run all tests
make test

# Run with verbose output
make test VERBOSE=true

# Run with coverage
make test-coverage

# Run specific package tests
go test ./internal/tool/chart/...
```

### Quality Assurance

```bash
# Run all quality checks
make qa

# Individual checks
go fmt ./...
go vet ./...
go test ./...
```

## 🔍 Troubleshooting

### Common Issues

1. **Missing API Keys**
   ```
   Error: OPENAI_API_KEY not set
   ```
   **Solution**: Run `make setup` and edit `.env` with your API keys

2. **Port Already in Use**
   ```
   Error: bind: address already in use
   ```
   **Solution**: Change `PORT` in `.env` or stop the conflicting service

3. **Vector Store Not Found**
   ```
   Error: vector store not accessible
   ```
   **Solution**: Verify `TUVI_VECTOR_STORE_ID` is correct and accessible in environment variables or `config.yaml`

4. **Build Failures**
   ```
   Error: cannot find package
   ```
   **Solution**: Run `make deps` to update dependencies

### Debugging

Enable debug logging:

```bash
export TUVI_LOG_LEVEL=debug
export TUVI_LOG_FORMAT=terminal
```

Analysis and MCP trace logs are enabled by default in `docker-compose.yml` through `TUVI_TRACE_LOGS=1`.
They are emitted as `tuvi_trace` JSON lines and are visible from Docker:

```bash
docker compose logs -f api | grep tuvi_trace
```

The trace includes incoming analysis questions, selected mode, analysis run lifecycle, OpenCode tool calls/results, MCP tool arguments/results, validation, memory updates, and safe text previews. Raw hidden model reasoning is not logged; only observable state/tool events and explicit output deltas are available. Set `TUVI_TRACE_LOG_DELTAS=1` to include streamed answer delta previews.

Note: Most logging settings are now configured in `config.yaml`. Environment variables only override log level and format.

### Getting Help

```bash
# Show all available commands with examples
make help

# Show project information
make info

# List built binaries
make list
```

## 📊 Project Status

Use these commands to check the project status:

```bash
# Show project information
make info

# List built binaries
make list

# Check if everything compiles
go build ./...

# Run quality checks
make qa
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Make your changes
4. Run quality checks: `make qa`
5. Build for all platforms: `make build-all-platforms`
6. Test thoroughly: `make test VERBOSE=true`
7. Commit your changes: `git commit -m 'Add amazing feature'`
8. Push to the branch: `git push origin feature/amazing-feature`
9. Submit a pull request

### Development Workflow

```bash
# Setup development environment
make setup

# Make changes to code
# ...

# Run quality checks
make qa

# Test your changes
make test VERBOSE=true

# Build to ensure everything compiles
make build

# Clean up
make clean
```

## 📄 License

[Add your license information here]

## 🙏 Acknowledgments

- OpenAI for AI capabilities
- Go community for excellent tooling
- Tử Vi astrology practitioners for domain knowledge

---

For more detailed information, see the documentation in the `docs/` directory or visit the interactive API documentation at `/swagger/` when running the server.
