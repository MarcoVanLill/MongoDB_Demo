# MongoDB CRUD Demo

This project contains a simple student management demo with:

- a Go backend that uses a `handler -> usecase -> repository` structure
- a React frontend for interacting with the API
- MongoDB as the persistence layer

## Project Structure

```text
MongoDB_Demo/
├── backend/
└── frontend/
```

## Backend

1. Make sure MongoDB is running locally.
2. Copy the example env file if you want to override the defaults.
3. Install dependencies and run the API.

If you do not already have MongoDB running, start it with Docker:

```bash
docker compose up -d mongodb
```

```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/api
```

The backend runs on `http://localhost:8080` by default.

### Backend Endpoints

- `GET /health`
- `POST /api/v1/students`
- `GET /api/v1/students`
- `GET /api/v1/students/:id`
- `PUT /api/v1/students/:id`
- `DELETE /api/v1/students/:id`

## Frontend

1. Install dependencies.
2. Start the Vite dev server.

```bash
cd frontend
cp .env.example .env
npm install
npm run dev
```

The frontend runs on `http://localhost:5173` by default.

## Default MongoDB Settings

- URI: `mongodb://localhost:27017`
- Database: `student_management_demo`
- Collection: `students`


## run from home
cd /../../../MongoDB_Demo/backend && go run ./cmd/api
cd /../../../l/MongoDB_Demo/frontend && npm run dev
