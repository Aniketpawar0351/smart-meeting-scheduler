# Smart Meeting Scheduler

A backend service that intelligently schedules meetings for multiple participants by finding the best available time slots in their calendars.

---

## 🚀 Features
- RESTful APIs built in Go (stdlib only, no frameworks).
- PostgreSQL as database.
- Transaction-safe queries using `sqlx`.
- APIs:
  - **GET /users/:id/calendar** → Fetch all events of a user in a time range.
  - **POST /schedule** → Find and book the best available meeting slot for multiple participants.

---

## 🛠️ Requirements
- Go 1.21 or later
- PostgreSQL 14+ running locally

---

## ⚙️ Setup Instructions

### 1️⃣ Clone the repo
```bash
git clone https://github.com/Aniketpawar0351/smart-meeting-scheduler.git
cd smart-meeting-scheduler
```

### 2️⃣ Configure environment
Create a `.env` file in the project root:
```env
SECRET_KEY=abc123
APP_ENV=local
APP_DEBUG=true

SERVER_URL=localhost
SERVER_PORT=3000

LOG_NAME=app.log
LOG_LEVEL=debug

DB_HOST=localhost
DB_PORT=5432
DB_SSLMODE=disable

DB_USERNAME=aniket
DB_PASSWORD=pass
DB_NAME=schedulerdb
DB_TEST=schedulertest

```

### 3️⃣ Run migrations
```bash
go run cmd/main.go migrate
```

### 4️⃣ Start the server
```bash
go run cmd/main.go
```

The server will start on:
```
http://localhost:3000/api/v1
```

If you want hot reload during development:
```bash
air
```

---

## 📡 API Endpoints

### 🔹 Get User Calendar
```http
GET /api/v1/users/:id/calendar?start=2025-08-23T00:00:00Z&end=2025-08-29T23:59:59Z
```

Response:
```json
[
  {
    "id": 1,
    "eventName": "Project Kickoff",
    "startTime": "2025-08-23T09:00:00Z",
    "endTime": "2025-08-23T10:00:00Z",
    "meetingId": "M001"
  }
]
```

### 🔹 Schedule Meeting
```http
POST /api/v1/schedule
Content-Type: application/json
```

Request:
```json
{
  "participantIds": [1,2],
  "durationMinutes": 60,
  "timeRange": {
    "start": "2025-08-23T08:00:00Z",
    "end": "2025-08-23T23:00:00Z"
  }
}
```

Response:
```json
{
  "meetingId": "meeting-20250823104500",
  "title": "New Meeting",
  "participantIds": [1,2],
  "startTime": "2025-08-23T08:00:00Z",
  "endTime": "2025-08-23T09:00:00Z"
}
```

---

## 🧪 Testing
- Import the Postman collection: `smart-meeting-scheduler.postman_collection.json`
- Try both APIs:
  - `GET /users/:id/calendar`
  - `POST /schedule`

---

## 👨‍💻 Author
Built by [Aniket Pawar](https://github.com/Aniketpawar0351) 🚀