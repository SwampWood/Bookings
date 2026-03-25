#!/bin/sh
echo "Running migrations..."
migrate -path ./migrations -database "$DATABASE_URL" up

echo "Starting app..."
exec ./booker