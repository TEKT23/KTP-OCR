# Biodata OCR — Monorepo

Sistem pemindaian KTP dan manajemen biodata menggunakan OCR (Optical Character Recognition).

## Architecture

```
biodata-ocr/
├── backend/          # Go REST API (Gin + GORM + MySQL)
├── ocr-service/      # Python OCR Microservice (FastAPI + PaddleOCR)
├── frontend/         # React Web App (Vite + TailwindCSS)
├── docker-compose.yml
└── .env.example
```

| Service      | Port   | Stack                         |
|-------------|--------|-------------------------------|
| MySQL       | `3306` | MySQL 8                       |
| OCR Service | `5000` | Python 3.10, FastAPI, PaddleOCR |
| Backend     | `8080` | Go 1.21, Gin, GORM            |
| Frontend    | `3000` | React 18, Vite, TailwindCSS   |

---

## Prerequisites

- **Docker** & **Docker Compose** (for containerized setup)
- Or for manual development:
  - Go 1.21+
  - Python 3.10+
  - Node.js 18+
  - MySQL 8

---

## Quick Start — Docker

```bash
# 1. Clone the repo
cd biodata-ocr

# 2. Copy environment file
cp .env.example .env

# 3. Build and start all services
docker-compose up --build

# 4. Open the app
# Frontend: http://localhost:3000
# Backend:  http://localhost:8080
# OCR:      http://localhost:5000
```

To stop all services:
```bash
docker-compose down
```

To stop and remove all data (including database):
```bash
docker-compose down -v
```

---

## Manual Development Setup

### 1. MySQL

Start MySQL 8 and create the database:
```sql
CREATE DATABASE biodata_ocr;
```

### 2. OCR Service

```bash
cd ocr-service

# Create virtual environment
python -m venv venv
source venv/bin/activate    # Linux/Mac
venv\Scripts\activate       # Windows

# Install dependencies
pip install -r requirements.txt

# Copy env
cp .env.example .env

# Run
uvicorn main:app --host 0.0.0.0 --port 5000 --reload
```

### 3. Backend

```bash
cd backend

# Copy env
cp .env.example .env
# Edit .env with your MySQL credentials

# Run
go run main.go
```

### 4. Frontend

```bash
cd frontend

# Install dependencies
npm install

# Copy env
cp .env.example .env

# Run
npm run dev
```

Open **http://localhost:3000** in your browser.

---

## API Endpoints

| Method   | Endpoint          | Description                      |
|----------|-------------------|----------------------------------|
| `POST`   | `/api/ocr/scan`   | Upload KTP image, get parsed OCR |
| `GET`    | `/api/biodata`    | List biodata (paginated)         |
| `POST`   | `/api/biodata`    | Create new biodata               |
| `GET`    | `/api/biodata/:id`| Get biodata by ID                |
| `PUT`    | `/api/biodata/:id`| Update biodata                   |
| `DELETE` | `/api/biodata/:id`| Delete biodata                   |

All responses follow the JSON envelope:
```json
{
  "success": true,
  "data": { ... },
  "message": "string"
}
```

---

## Environment Variables

### Root `.env`
| Variable     | Default       | Description          |
|-------------|---------------|----------------------|
| `DB_PASS`   | `secret`      | MySQL root password  |
| `DB_NAME`   | `biodata_ocr` | Database name        |
| `MYSQL_PORT`| `3306`        | MySQL exposed port   |

### Backend `.env`
| Variable          | Default                     |
|------------------|-----------------------------|
| `PORT`           | `8080`                      |
| `DB_HOST`        | `localhost`                 |
| `DB_PORT`        | `3306`                      |
| `DB_USER`        | `root`                      |
| `DB_PASS`        | `secret`                    |
| `DB_NAME`        | `biodata_ocr`               |
| `OCR_SERVICE_URL`| `http://localhost:5000`     |

### Frontend `.env`
| Variable       | Default                  |
|---------------|--------------------------|
| `VITE_API_URL`| `http://localhost:8080`  |

---

## License

MIT
