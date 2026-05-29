#!/bin/bash
set -e

echo "Starting Polyforge Local Environment..."

# Function to kill all background processes on exit
cleanup() {
    echo "Shutting down all services..."
    kill $(jobs -p) 2>/dev/null || true
    echo "Cleanup complete."
}
trap cleanup EXIT

# 1. Start Firebase Emulator
echo "Starting Firebase Emulator (Firestore)..."
firebase emulators:start --only firestore &
sleep 5 # wait for emulator to start

export FIRESTORE_EMULATOR_HOST="localhost:8082"
export GCP_PROJECT_ID="polyforge-dev"
export LOG_LEVEL="debug"

# 2. Start ML Models
echo "Starting ML Models server..."
cd services/ml-models
python -m flask --app server run --port 5000 &
cd ../..

# 3. Start Control Plane
echo "Starting Control Plane..."
export PORT="8080"
npx nx run control-plane:serve &

# 4. Start Scheduler
echo "Starting Scheduler..."
npx nx run scheduler:serve &

# 5. Start Web App
echo "Starting Web App..."
npx nx run web-app:serve &

echo "==========================================================="
echo "All services started locally!"
echo "Web App: http://localhost:3000"
echo "Control Plane API: http://localhost:8080"
echo "Firebase Emulator UI: http://localhost:4000"
echo "ML Models API: http://localhost:5000"
echo "Press Ctrl+C to stop all services."
echo "==========================================================="

wait
