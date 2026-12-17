# MangaHub
MangaHub is a TUI (Text-based User Interface) application that helps users discover manga, keep a personal reading list, track chapters, receive new-chapter notifications, and discuss manga.

This is a project submission for Net-centric Programming course at International University, VNU-HCMC, in fall 2026 semester.

This README provides instruction on how to run this project.

## Prerequisites
- Go 1.25 or later
- protoc
- protoc-gen-go
- protoc-gen-go-grpc
- gcc

Recommended environment: MacOS, Linux, or WSL.

## Prerequisites installation
The following is executed inside Arch Linux/WSL environment.
```bash
sudo pacman -Syu go gcc protobuf
go install google.golang.org/protobuf/cmd/protoc-gen-go
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc
export PATH="$PATH:$(go env GOPATH)/bin"
```

For Ubuntu/WSL, execute the following:
```bash
sudo apt update && sudo apt install -y golang gcc protobuf-compiler
go install google.golang.org/protobuf/cmd/protoc-gen-go
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Project setup
Ensure everything in [Prerequisites](#prerequisites) is installed, then in a terminal, run:

```bash
cd MangaHub
go mod tidy
```

Copy `.env.example` to `.env`, and put JWT Secret Key in `JWT_SECRET_KEY` field. For example:
```bash
JWT_SECRET_KEY="your-secret-key"
```

Replace `your-secret-key` with your key, either generated from a JWT Secret Key Generator website or using `openssl rand -hex 32`.

If necessary, generate Protobuf-related code using the following command:
```bash
protoc -I cmd/catalog \
    --go_out=cmd/catalog/gen --go_opt=paths=source_relative \
    --go-grpc_out=cmd/catalog/gen --go-grpc_opt=paths=source_relative \
    cmd/catalog/catalog.proto
```

## How to run each process
Ensure the project is [properly set up](#project-setup), then run each command below in seperate terminals:

```bash
go run ./cmd/catalog/
go run ./cmd/backend/
go run ./cmd/tui/
```

## Admin new chapter release step
```bash
curl -d '{"username": "Admin", "password": "Admin"}' http://127.0.0.1:8080/api/auth/login
curl --request POST -H 'Authorization: Bearer <token from last output>' http://127.0.0.1:8080/api/admin/manga/1/release
```

## Demo accounts
| User    | Password |
|---------|----------|
| Alice   | Alice    |
| Bob     | Bob      |
| Charles | Charles  |
| Admin   | Admin    |

## Known limitations
- **UDP Best-Effort Delivery Limitations**: UDP notifications lack packet retransmission, acknowledgment signals, or congestion control. If a client experiences network packet drops or sits behind an aggressive enterprise symmetric NAT router, chapter release alerts will be dropped silently without automatic retry.
- **Single-Node SQLite Write Serializability**: While SQLite provides reliable ACID transactions via Write-Ahead Logging (WAL mode), database-level table locks constrain high-frequency write operations to a single sequential queue, capping horizontal scalability.
- **Primitive Version Tracking**: Concurrency control on reading progress relies on a basic monotonically increasing integer version field. While sufficient to reject out-of-order writes, it does not support multi-leader branching, conflict resolution, or true eventual consistency mechanisms like Conflict-Free Replicated Data Types (CRDTs) or vector clocks.
- **Cross-Environment UDP Testing Constraints**: Due to WSL2 virtual switch and loopback interface isolation for connectionless UDP transport, localhost testing requires co-locating the TUI and backend processes within the same WSL network namespace rather than communicating across separate Windows and WSL loopback boundaries.