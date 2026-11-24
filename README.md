# MangaHub
MangaHub is a TUI (Text-based User Interface) application that helps users discover manga, keep a personal reading list, track chapters, receive new-chapter notifications, and discuss manga.

This is a project submission for Net-centric Programming course at International University, VNU-HCMC, in fall 2026 semester.

This file provides instruction on how to run this project.

## Prerequisites
- Go 1.25 or later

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

## How to run each process
Ensure the project is [properly set up](#project-setup)

```bash
go run ./cmd/catalog
go run ./cmd/backend
go run ./cmd/tui
```

## Demo accounts

## Known limitations