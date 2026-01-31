# Project Structure

codesage/
├── cmd/                         # Entry points for the application
│   └── jira-ingestion/          # Sub-folder per service
│       └── main.go              # The actual entry point
├── internal/                    # Private code (cannot be imported by other projects)
│   ├── api/                     # HTTP/gRPC handlers and routing
│   ├── ingestion/               # Core business logic for Jira syncing
│   └── models/                  # Internal data structures
├── deployments/                 # Orchestration (Docker Compose, Kubernetes)
│   └── docker-compose.yaml      # Docker Compose configuration file
|-- .zed                         # Zed IDE configuration files
├── go.mod                       # Root module file
├── go.sum                       # Dependency checksums
|-- ProjectStructure.md          # Project structure documentation
|-- Setup.md                     # Setup instructions for the project
|-- README.md                    # Project README file
└── go                           # Automation for build/test/docker commands
