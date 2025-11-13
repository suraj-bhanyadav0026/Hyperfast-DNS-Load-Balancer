#!/bin/bash

# Simple load generator for DNS queries
# Usage: ./make_load.sh <target_ip> <qps> <duration_seconds>

TARGET_IP=${1:-127.0.0.1}
QPS=${2:-1000}
DURATION=${3:-60}

echo "Starting load test: $QPS QPS for $DURATION seconds against $TARGET_IP"

END_TIME=$(( $(date +%s) + DURATION ))

while [ $(date +%s) -lt $END_TIME ]; do
    for i in $(seq 1 $QPS); do
        # Send DNS query using dig
        dig @${TARGET_IP} www.example.com A +short > /dev/null 2>&1 &
    done
    sleep 1
done

echo "Load test completed"
