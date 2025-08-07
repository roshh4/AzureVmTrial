# vmTry1 - Entry Manager with JSON Storage

A full-stack application with a Next.js frontend and Go backend that stores entries in a JSON file.

## Features

- **Frontend**: Modern React/Next.js UI with TypeScript
- **Backend**: Go API with Gin framework
- **Storage**: JSON file persistence
- **CRUD Operations**: Create, Read, Update, Delete entries
- **Real-time Updates**: Automatic refresh after operations
- **Error Handling**: Comprehensive error handling and user feedback

## Project Structure

```
vmTry1/
├── frontend/          # Next.js frontend
│   ├── app/
│   ├── components/
│   ├── entry-manager.tsx
│   └── package.json
├── backend/           # Go backend
│   ├── main.go
│   ├── handlers/
│   ├── routes/
│   ├── middleware/
│   ├── models/
│   ├── storage/
│   ├── config/
│   └── data.json     # Generated data file
└── README.md
```

## Quick Start

### 1. Start the Backend

```bash
cd backend
go mod tidy
go run main.go
```

The backend will start on `http://localhost:8080`

### 2. Start the Frontend

```bash
cd frontend
npm install
npm run dev
```

The frontend will start on `http://localhost:3000`

### 3. Use the Application

1. Open `http://localhost:3000` in your browser
2. Add entries with title and description
3. Edit or delete existing entries
4. All data is automatically saved to `backend/data.json`

## API Endpoints

- `GET /health` - Server health check
- `GET /api/data` - Get all entries
- `GET /api/data/:id` - Get specific entry
- `POST /api/data` - Create new entry
- `PUT /api/data/:id` - Update entry
- `DELETE /api/data/:id` - Delete entry

## Data Storage

All entries are stored in `backend/data.json` with the following structure:

```json
[
  {
    "id": "new-123456789",
    "title": "Entry Title",
    "body": "Entry description",
    "created_at": "2024-01-01T12:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  }
]
```

## Development

### Backend Development

- Add new handlers in `backend/handlers/`
- Add new routes in `backend/routes/`
- Add new middleware in `backend/middleware/`
- Update models in `backend/models/`

### Frontend Development

- Update the entry manager in `frontend/entry-manager.tsx`
- Add new components in `frontend/components/`
- Update styles in `frontend/app/globals.css`

## Technologies Used

### Backend
- **Go** - Programming language
- **Gin** - Web framework
- **JSON** - Data storage format

### Frontend
- **Next.js** - React framework
- **TypeScript** - Type safety
- **Tailwind CSS** - Styling
- **Shadcn/ui** - UI components
- **Lucide React** - Icons

## Troubleshooting

### Backend Issues
- Make sure Go is installed and in PATH
- Run `go mod tidy` to install dependencies
- Check if port 8080 is available

### Frontend Issues
- Run `npm install` to install dependencies
- Check if port 3000 is available
- Make sure backend is running on port 8080

### Connection Issues
- Ensure both frontend and backend are running
- Check browser console for CORS errors
- Verify API endpoints are accessible

## File Locations

- **Data File**: `backend/data.json` (auto-generated)
- **Backend Logs**: Console output
- **Frontend Logs**: Browser console

## Security Notes

- This is a development setup
- No authentication implemented
- Data is stored locally
- CORS is configured for localhost only 