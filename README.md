# Choice Task

Upload an Excel file of contacts via REST API. Contacts are stored in Postgres and cached in Redis.

## Setup

1. Start Postgres and Redis:
   ```
   docker compose up -d
   ```
2. Copy `.env` and adjust if needed (DB/Redis host, port, credentials match `docker-compose.yml`).
3. Run the server:
   ```
   go run .
   ```
   Server starts on `:8080` (or `PORT` from `.env`).

## API

| Method | Endpoint            | Description                          |
|--------|---------------------|---------------------------------------|
| POST   | `/upload`            | Upload an Excel file (field: `file`) |
| GET    | `/status/:job_id`    | Check upload processing status        |
| GET    | `/contacts`          | List all contacts                     |
| PUT    | `/contacts/:id`      | Update a contact                      |
| DELETE | `/contacts/:id`      | Delete a contact                      |

### Excel format

First row must be headers (in order): `first_name, last_name, company_name, address, city, county, postal, phone, email, web`
