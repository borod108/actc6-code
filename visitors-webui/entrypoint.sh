#!/bin/sh

# Startup delay simulation - creates ready marker after 40 seconds
# This demonstrates the need for startup probes vs liveness probes
STARTUP_DELAY=${STARTUP_DELAY:-50}

echo "Starting with ${STARTUP_DELAY}s startup delay..."
echo "Health endpoints will return 503 until startup completes."

# Background process: wait for delay, then create ready marker
(
  sleep $STARTUP_DELAY
  echo "ready" > /tmp/ready
  echo "Startup complete! Health endpoints now return 200."
) &

# Start nginx in foreground
exec nginx -g "daemon off;"
