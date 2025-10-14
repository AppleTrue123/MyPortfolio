#!/bin/sh

# Start backend in background
./portfolio-backend &
BACKEND_PID=$!

# Start frontend
node server.js &
FRONTEND_PID=$!

# Function to handle shutdown
shutdown() {
    echo "Shutting down..."
    kill $BACKEND_PID $FRONTEND_PID
    wait $BACKEND_PID $FRONTEND_PID
    exit 0
}

# Trap shutdown signals
trap shutdown SIGTERM SIGINT

# Wait for either process to exit
wait $BACKEND_PID $FRONTEND_PID
