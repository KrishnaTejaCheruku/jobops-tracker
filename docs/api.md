# API Reference

The Go backend is implemented in `apps/backend/cmd/api/main.go` and uses JSON except for CSV import/export.

## Base URLs

Local:

```text
http://localhost:8000
```

Production through Caddy:

```text
https://jobops.me/api
```

## Public Endpoints

### `GET /`

Returns API metadata.

### `GET /health`

Returns service and database health.

### `GET /metrics`

Returns Prometheus-compatible metrics.

### `POST /auth/request-otp`

Request:

```json
{ "email": "user@example.com" }
```

Response:

```json
{ "message": "OTP generated successfully." }
```

Development responses may include `debug_otp`.

### `POST /auth/verify-otp`

Request:

```json
{ "email": "user@example.com", "otp": "123456" }
```

Response sets an HttpOnly session cookie and returns:

```json
{ "user": { "id": 1, "email": "user@example.com", "display_name": "" } }
```

### `GET /auth/me`

Returns the current user when the session cookie is valid.

Response:

```json
{ "user": { "id": 1, "email": "user@example.com", "display_name": "Teja" } }
```

### `PATCH /auth/profile`

Updates the current user's profile after the session cookie is valid.

Request:

```json
{ "display_name": "Teja" }
```

Response:

```json
{ "user": { "id": 1, "email": "user@example.com", "display_name": "Teja" } }
```

### `POST /auth/logout`

Deletes the server-side session and clears the cookie.


## Authenticated Endpoints

These endpoints require the session cookie.

### Applications

```text
GET    /applications
POST   /applications
GET    /applications/export.csv
POST   /applications/import.csv
GET    /applications/:id
PUT    /applications/:id
DELETE /applications/:id
GET    /applications/:id/status-history
```

`GET /applications` supports:

```text
search
status
priority
source
work_mode
page
page_size
sort_by
sort_order
```

### CV Versions

```text
GET    /cv-versions
POST   /cv-versions
GET    /cv-versions/:id
PUT    /cv-versions/:id
DELETE /cv-versions/:id
```

### Dashboard

```text
GET /dashboard/analytics
```

Returns user-scoped totals and grouped analytics.
