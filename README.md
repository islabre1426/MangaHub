# MangaHub
MangaHub is a TUI (Text-based User Interface) application that helps users discover manga, keep a personal reading list, track chapters, receive new-chapter notifications, and discuss manga.

This is a project submission for Net-centric Programming course at International University, VNU-HCMC, in fall 2026 semester.

This README provides instruction on how to run this project.

## Prerequisites
- Go 1.25 or later
- protoc
- protoc-gen-go
- protoc-gen-go-grpc

Recommended environment: MacOS, Linux, or WSL.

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
go run ./cmd/catalog
go run ./cmd/backend
go run ./cmd/tui
```

## Demo accounts

## Known limitations