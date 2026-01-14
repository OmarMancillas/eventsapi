# Events API

### 1. Install Dependencies

```bash
go mod download
go mod tidy
```

### 2. Run the Server

```bash
go run main.go
```

Server runs on `http://localhost:8080`

### 3. Test the API from Postman

## API Endpoints

### POST /events

Create a new event.

1. **Create a new request**
2. **Set method to POST**
3. **URL:** `http://localhost:8080/events`
4. **Headers:** `Content-Type: application/json`
5. **Body:** Raw JSON with event data
6. **Send request**

**Request Body:**

```json
{
  "title": "Event Title (max 100 chars)",
  "description": "Optional description",
  "start_time": "2026-01-15T10:00:00Z",
  "end_time": "2026-01-15T11:00:00Z"
}
```

**Response (201 Created):**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Event Title",
  "description": "Optional description",
  "start_time": "2026-01-15T10:00:00Z",
  "end_time": "2026-01-15T11:00:00Z",
  "created_at": "2026-01-14T12:00:00Z"
}
```

### GET /events

List all events ordered by start_time.

1. **Create a new request**
2. **Set method to GET**
3. **URL:** `http://localhost:8080/events`
4. **Send request**

**Response (200 OK):**

```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Team Meeting",
    "description": "Quarterly planning",
    "start_time": "2026-01-15T10:00:00Z",
    "end_time": "2026-01-15T11:00:00Z",
    "created_at": "2026-01-14T12:00:00Z"
  }
]
```

### GET /events/{id}

Get a specific event by UUID.

1. **Create a new request**
2. **Set method to GET**
3. **URL:** `http://localhost:8080/events/{id}`
4. **Send request**

**Response (200 OK):**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Team Meeting",
  "description": "Quarterly planning",
  "start_time": "2026-01-15T10:00:00Z",
  "end_time": "2026-01-15T11:00:00Z",
  "created_at": "2026-01-14T12:00:00Z"
}
```

## Error Responses

### 400 Bad Request

```json
{
  "error": "title cannot be empty"
}
```

```json
{
  "error": "title cannot exceed 100 characters"
}
```

```json
{
  "error": "start time must be before end time"
}
```

```json
{
  "error": "invalid request payload"
}
```

```json
{
  "error": "invalid event ID format"
}
```

### 404 Not Found

```json
{
  "error": "event not found"
}
```

### 405 Method Not Allowed

```json
{
  "error": "meethod not allowed"
}
```

### 500 Internal Server Error

```json
{
  "error": "failed to create event"
}
```

```json
{
  "error": "failed to retrieve events"
}
```

```json
{
  "error": "failed to pasre events"
}
```

```json
{
  "error": "failed to retrieve event"
}
```

## NOTE

There is a Postman collection already in the project `postman/EventsAPI.postman_collection.json`, you can just import it to your Postman, go to the Collection's variables and set baseURL to "localhost:8080". Or just replace {{baseURL}} for localhost:8080 in all requests.
