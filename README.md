# Voyager 1.0 🌍

**Voyager** is a full-stack travel social network where users share trips and experiences, explore places on an interactive world map, and interact with the community through comments and favorites.

Built individually as the final project for the Web Application Development course at Universidad Panamericana (2025).

## Features

- **Accounts and authentication:** user registration and login with JWT-protected routes
- **Interactive map:** explore places worldwide on a Leaflet map with custom markers
- **Trips:** create, edit and delete trips, with image uploads
- **Experiences:** share experiences tied to specific places, with images
- **Community:** comment on other users' experiences and save favorites (places, trips and experiences)
- **Contact form:** messages stored in the database

## Tech stack

| Layer | Technologies |
|---|---|
| Frontend | Next.js 16, React 19, TypeScript, Sass, Leaflet / React-Leaflet |
| Backend | Go, chi router, GORM, JWT, bcrypt |
| Database | PostgreSQL 16 |
| Infrastructure | Docker, Docker Compose |

## Architecture

```
voyager-frontend (Next.js :3000)  →  backend (Go REST API :8080)  →  PostgreSQL (:5432)
```

The backend follows a layered structure:

```
backend/
├── cmd/server/          # Entry point
└── internal/
    ├── http/            # Router, auth middleware and handlers
    ├── service/         # Business logic
    ├── repository/      # Data access (GORM)
    ├── models/          # Domain models
    ├── auth/            # JWT generation and validation
    └── db/              # Database connection
```

## Running locally

Requirements: [Docker](https://www.docker.com/) and Docker Compose.

```bash
git clone https://github.com/Rickyzdv/Voyager-1.0.git
cd Voyager-1.0
docker compose up --build
```

- Frontend: http://localhost:3000
- API: http://localhost:8080 (health check at `/health`)

The database is initialized automatically with the scripts in `db/` (roles, schema and seed data).

> The credentials in `docker-compose.yml` are for local development only.

To run the backend outside Docker, copy `backend/.env.example` to `backend/.env` and fill in your values.

## Repository layout

```
├── backend/            # Go REST API
├── voyager-frontend/   # Next.js app
├── db/                 # Init scripts loaded by Postgres on first start
├── dev/
│   ├── sql/            # Extra seeds and database backups used during development
│   └── requests/       # Sample JSON request bodies for testing the API
└── docker-compose.yml
```

## Main API endpoints

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/users` | Register a user |
| POST | `/api/auth/login` | Log in (returns a JWT) |
| GET | `/api/places` | List places |
| GET / POST | `/api/trips` | List / create trips 🔒 |
| GET / POST | `/api/experiences` | List / create experiences 🔒 |
| POST | `/api/experiences/{id}/comments` | Comment on an experience 🔒 |
| GET | `/api/users/{id}/favorites` | A user's favorites |

🔒 = creating requires authentication

## Author

**Ricardo Zerón Del Valle** · [LinkedIn](https://www.linkedin.com/in/ricardo-zer%C3%B3n-del-valle-546065255)

*An earlier frontend-only prototype lives in [Voyager-Proyecto-Desarrollo-Web-](https://github.com/Rickyzdv/Voyager-Proyecto-Desarrollo-Web-).*
