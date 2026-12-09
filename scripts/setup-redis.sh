#!/bin/bash
# Provision the Fly.io Redis the relay uses for cross-instance client routing,
# and put its URL in the app secrets.

echo "Creating Redis instance..."
fly redis create foundry-rest-api-redis \
  --region ord \
  --no-replicas

echo "Setting Redis URL as a secret for your app..."
REDIS_URL=$(fly redis status foundry-rest-api-redis | grep "Connection string" | awk '{print $3}')
if [ -z "$REDIS_URL" ]; then
  echo "ERROR: could not read the connection string. The REDIS_URL secret is not changed." >&2
  exit 1
fi
fly secrets set REDIS_URL="$REDIS_URL"

echo "Redis setup complete. URL set as secret."