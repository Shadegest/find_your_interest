[![Typing SVG](https://readme-typing-svg.demolab.com?size=24&width=600&lines=Match-me;Full-Stack+Recommendation+Application)](https://git.io/typing-svg)

[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/) 
[![React](https://img.shields.io/badge/React-20232A?style=for-the-badge&logo=react&logoColor=61DAFB)](https://react.dev/) 
[![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?style=for-the-badge&logo=typescript&logoColor=white)](https://www.typescriptlang.org/) 
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-336791?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org/) 
[![JWT](https://img.shields.io/badge/JWT-000000?style=for-the-badge&logo=jsonwebtokens&logoColor=white)](https://jwt.io/) 
[![WebSocket](https://img.shields.io/badge/WebSocket-010101?style=for-the-badge&logo=socket.io&logoColor=white)]() 
[![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://www.docker.com/) 
[![REST API](https://img.shields.io/badge/API-RESTful-blue?style=for-the-badge)]()

A full-stack web application that connects users based on their profile information, interests, and preferences. Users can register, view personalized match recommendations, connect with other users, and chat in real-time.

## Project Overview

match-me is a recommendation platform designed to help users find meaningful connections—whether for romantic relationships, professional networking, hobby-based friendships, or casual companionship. The application uses an intelligent recommendation algorithm that matches users based on their biographical information, interests, and location compatibility.

### Key Features

- **User Authentication**: Secure registration and login with bcrypt password hashing and JWT session management
- **User Profiles**: Complete profile management with biographical data, interests, and preferences
- **Smart Recommendations**: Algorithm-powered matching based on 5+ biographical data points
- **Connection Management**: Request and manage connections with other users
- **Real-Time Chat**: Instant messaging with WebSocket support, typing indicators, and message notifications
- **Profile Pictures**: Upload profile images with placeholder support
- **Location-Based Filtering**: Distance-aware recommendations within geographic boundaries
- **Online Status**: See who's currently active in the system
- **Responsive Design**: Works seamlessly on mobile and desktop devices

## Tech Stack

### Backend
- **Language**: Go
- **Database**: PostgreSQL
- **Authentication**: JWT + bcrypt
- **Real-Time Communication**: WebSockets
- **API**: RESTful architecture

### Frontend
- **Framework**: React with TypeScript
- **Styling**: CSS
- **HTTP Client**: Fetch API
- **Real-Time**: WebSocket integration
- **Testing**: React Testing Library

### Infrastructure
- **Containerization**: Docker & Docker Compose
- **Database**: PostgreSQL

## Setup and Installation

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local backend development)
- Node.js 18+ and npm (for local frontend development)
- Git

### Quick Start with Docker Compose

1. Clone the repository and navigate to the project root:
```bash
git clone https://gitea.kood.tech/vanthanhle/web.git

cd  web
```

2. Start all services (backend, frontend, database):
```bash
docker-compose up --build
```

3. Wait for all containers to be ready (approximately 30 seconds)

4. Access the application:
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080

### Local Development Setup

#### Database Setup

1. Start PostgreSQL (or use Docker):
```bash
docker-compose up -d postgres
```

2. Initialize the database:
```bash
psql -h localhost -U postgres -d matchme -f init.sql
```

3. Seed the database with sample users:
```bash
cd backend
go run main.go -seed
```

#### Backend Setup

1. Navigate to backend directory:
```bash
cd backend
```

2. Install dependencies:
```bash
go mod download
```

3. Run the backend server:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

#### Frontend Setup

1. Navigate to frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Start the development server:
```bash
npm start
```

The application will open at `http://localhost:3000`

## Usage Guide

### Registration and Login

1. **Create an Account**: Click "Register" and enter your email and password
   - Password must be at least 8 characters
   - Password is securely hashed with bcrypt
   
2. **Log In**: Enter your email and password to access your account

3. **Log Out**: Click the logout button in the navigation bar to end your session

### Completing Your Profile

Before viewing recommendations, complete your profile:

1. Navigate to **Profile**
2. Fill out your biographical information:
   - Username or display name
   - Bio/About Me section
   - Interests and hobbies
   - Music and food preferences
   - Location (city)
   - Preferences for what you're looking for
3. Upload a profile picture (or use the default placeholder 👤)
4. Save your profile

### Viewing Recommendations

1. Go to the **Recommendations** page
2. You'll see up to 10 recommended users, ranked by match compatibility
3. For each recommendation, you can:
   - **View Full Profile**: See more details about the user
   - **Connect**: Send a connection request
   - **Dismiss**: Skip this recommendation (won't be shown again)

### Managing Connections

**Outgoing Requests**:
- Go to **Connections**
- View users you've requested to connect with
- Pending requests show their status

**Incoming Requests**:
- Requests from other users appear with an accept/dismiss option
- Accept to become connected
- Dismiss to reject the request

**Disconnecting**:
- From a connected user's profile, click "Disconnect"
- This will remove the connection for both users

### Chatting with Connections

1. Go to **Chats** to see all active conversations
2. Click a chat to open the message history
3. Type your message and press Send
4. Features:
   - See typing indicators when the other person is composing
   - View timestamps for each message
   - Scroll through paginated chat history
   - See unread message notifications

## API Endpoints

### User Information
- `GET /users/{id}` - Get user name and profile picture
- `GET /users/{id}/profile` - Get user's "about me" information
- `GET /users/{id}/bio` - Get user's biographical data
- `GET /me` - Shortcut to current user's information
- `GET /me/profile` - Current user's profile information
- `GET /me/bio` - Current user's biographical data

### Recommendations
- `GET /recommendations` - Get up to 10 recommended user IDs
- `POST /recommendations/{id}/dismiss` - Dismiss a recommendation

### Connections
- `GET /connections` - Get list of connected user IDs
- `GET /connections/requests` - Get pending connection requests
- `POST /connections/request` - Send a connection request
- `POST /connections/{id}/accept` - Accept a connection request
- `POST /connections/{id}/reject` - Reject a connection request
- `DELETE /connections/{id}` - Disconnect from a user

### Chat
- `GET /chat` - Get list of recent chats
- `GET /chat/{userId}` - Get chat history with a user
- `POST /chat/{userId}/message` - Send a message
- `WebSocket /ws` - Real-time chat connection

### Authentication
- `POST /register` - Register a new account
- `POST /login` - Log in to account
- `POST /logout` - End session

## Database Schema

The application uses PostgreSQL with the following main tables:
- `users` - User accounts and basic info
- `profiles` - User profile information
- `connections` - Connection relationships between users
- `connection_requests` - Pending connection requests
- `messages` - Chat messages
- `dismissals` - Dismissed recommendations

## Exceptional Recommendation Algorithm, how does it work?

The matching algorithm calculates a compatibility score between two users 
based on several criteria. Each criterion contributes a certain number of 
points depending on its importance.

The higher the score, the more compatible the users are.

### Matching Criteria

1. Location
2. Sports
3. Age
4. Looking For
5. Interests
6. Music Preferences
7. Food Preferences
8. Gender

### Scoring System

Location is considered one of the most critical factors. If two users are located 
in the same city, the candidate receives **40 points**. If the user explicitly 
searches by location, an additional **15 points** are granted.

Shared sports indicate strong compatibility in lifestyle. Each shared sport 
adds **12 points**.

Music and food preferences represent personal taste. Each shared music genre 
or food preference adds **6 points**.

General interests also contribute **6 points per shared interest**.

Age compatibility is evaluated based on the age difference:
- 0 years difference → 15 points
- up to 2 years → 10 points
- up to 5 years → 6 points
- up to 10 years → 3 points
- more than 15 years → penalty of -10 points

If both users are looking for the same type of relationship, **30 points** are added.

Gender matching provides a small **10 point bonus**.

### Synergy Bonus

If **three or more criteria match**, the algorithm adds a synergy bonus.

The bonus is calculated as:
5 × number_of_matched_criteria

Example:
If location, music, and food match:
3 × 5 = 15 bonus points.

### Minimum Score Threshold

Candidates with a score lower than **15 points** are discarded 
and not included in the recommendation results.

## Database Seeding

To load sample data with 100+ fictional users:

```bash
# Using Docker:
docker exec web-backend-1 ./main -seed

# Or locally:
cd backend
go run main.go -seed
```

To reset and reseed:
```bash
docker-compose down -v
docker-compose up --build
```

## Features Implemented

### Core Requirements
✅ User registration and secure login (bcrypt + JWT)
✅ Complete user profiles with 5+ biographical data points
✅ Smart recommendation algorithm with scoring
✅ Connection request system
✅ Real-time chat with WebSocket
✅ Profile picture upload with placeholder support
✅ Location-based recommendation filtering
✅ RESTful API endpoints as specified
✅ Responsive design for mobile and desktop
✅ Database seeding with 100+ sample users

### Bonus Features
- **Online/Offline Status**: See which users are currently active
- **Typing Indicators**: Real-time "typing in progress" notifications during chat
- **Proximity-Based Location**: GPS coordinate-based distance filtering with user-defined radius
- **Chat Pagination**: Efficient loading of message history
- **Last Seen**: Track user activity timestamps

## Security Features

- **Password Protection**: bcrypt hashing with salt
- **Session Management**: JWT tokens with expiration
- **Private Data Protection**: Email addresses only visible to authenticated users
- **Profile Privacy**: Profiles only accessible to connected users or those with pending requests
- **Input Validation**: Server-side validation of all inputs
- **CORS Protection**: Configured for secure cross-origin requests

## Responsive Design

The application is fully responsive and includes:
- Mobile-first design approach
- Touch-friendly interface for recommendations
- Optimized chat interface for small screens
- Flexible navigation for all screen sizes
- Media queries for desktop enhancements

## Testing

### Frontend Tests
```bash
cd frontend
npm test
```

### Manual Testing Checklist
- [ ] Create new account and complete profile
- [ ] View recommendations and connect
- [ ] Accept/reject connection requests
- [ ] Send and receive messages in real-time
- [ ] Upload and change profile picture
- [ ] Test on mobile device
- [ ] Verify logout functionality

## Development Notes

### Project Structure
```
/backend
  ├── main.go              # Application entry point
  ├── go.mod               # Go dependencies
  ├── controllers/         # API route handlers
  ├── models/              # Data structures
  ├── db/                  # Database access
  └── websocket/           # WebSocket hub

/frontend
  ├── src/
  │   ├── App.tsx          # Main component
  │   ├── api.ts           # API client
  │   ├── components/      # Reusable components
  │   ├── pages/           # Page components
  │   └── index.tsx        # React root
  └── package.json
```

### Common Commands
```bash
# Start all services
docker-compose up --build

# Stop all services
docker-compose down

# View logs
docker-compose logs -f backend
docker-compose logs -f frontend

# Access backend shell
docker exec -it web-backend-1 /bin/sh

# Access database
docker exec -it web-postgres-1 psql -U postgres -d matchme
```

### Docker Utilities
```bash
# Stop all containers
docker stop $(docker ps -aq)

# Remove all containers
docker rm $(docker ps -aq)
```

## Troubleshooting

### "Connection refused" on localhost
- Ensure Docker containers are running: `docker-compose ps`
- Wait 30 seconds for services to fully start
- Check logs: `docker-compose logs`

### Database connection errors
- Verify PostgreSQL is ready: `docker-compose logs postgres`
- Restart database: `docker-compose restart postgres`
- Reseed database: `docker exec web-backend-1 ./main -seed`

### Frontend not connecting to backend
- Check backend is running: `curl http://localhost:8080/health`
- Verify CORS configuration in backend
- Check browser console for errors

### WebSocket connection issues
- Ensure backend is running on port 8080
- Check firewall/proxy settings
- Try browser's developer tools Network tab

## Performance Considerations

- **Chat Pagination**: Messages loaded in batches to optimize performance
- **Recommendation Caching**: Recommendations are cached and refreshed periodically
- **Image Optimization**: Profile pictures should be compressed before upload
- **Database Indexing**: Indices on frequently queried columns

## Future Enhancements

- Advanced geospatial queries with specialized database
- Machine learning-based recommendation improvements
- Video chat capability
- Mobile native applications
- User reporting and moderation system
- Analytics dashboard

## Installation Requirements Summary

1. **Docker & Docker Compose** - Required for containerized setup
2. **Go 1.21+** - For backend development
3. **Node.js 18+** - For frontend development
4. **PostgreSQL client** - For database management (optional)
5. **Git** - For version control

## License

This project is provided for educational purposes.

