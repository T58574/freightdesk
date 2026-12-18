# FreightDesk

Full-stack freight dispatch and logistics CRM built with a Go (`chi` + `modernc.org/sqlite`) backend, a React 19 + TypeScript + Tailwind CSS frontend, and a Python PDF/DOCX contract generation worker.

## Architecture

```text
backend/                # Go HTTP API, JWT auth, AES-256-GCM settings encryption, SQLite storage, ATI.SU integration
web/                    # React 19 + TypeScript + Vite SPA (orders, drivers, cargo owners, documents, settings)
backend/workers/        # Python FastAPI/worker service for PDF & DOCX contract generation
assets/                 # City dictionary cache (cities_cache.json)
scripts/                # Build helper scripts
```

## Features

- **Order & Dispatch Management**: Cargo owners, driver & vehicle directories, order lifecycle feed, quick notes, and carrier response logs.
- **ATI.SU Integration**: Load monitoring, city lookup cache, firm radar, and automated note sanitization.
- **Document Generation**: Automated PDF and DOCX freight contract generation via Python worker (`backend/workers/doc_generator.py`).
- **Security**: Bcrypt user authentication, JWT sessions, single-active-session enforcement, and AES-256-GCM encryption for stored API tokens.
- **Single-Binary Deployment**: Go `embed.FS` serves the compiled Vite frontend directly from the backend binary.

## Requirements

- Go `1.24+`
- Node.js `>= 20` and npm
- Python `3.10+` (for PDF/DOCX document generation worker)

## Quick Start

```bash
git clone https://github.com/T58574/freightdesk.git
cd freightdesk

cp .env.example .env
# Edit .env with your own JWT_SECRET and AES_KEY

# 1. Build frontend into backend/internal/static/dist
cd web && npm install && npm run build && cd ..

# 2. Run Go backend tests and server
cd backend
go test ./...
go run ./cmd/server
```

## License

MIT. See [LICENSE](LICENSE).
