#!/bin/bash

TARGET="http://localhost:80/health"
CONCURRENCY=20
REQUESTS=1000  

echo "🔥 Launching $CONCURRENCY workers... Total requests: $(($CONCURRENCY * $REQUESTS))"

send_reqs() {
    for i in $(seq 1 $REQUESTS); do
        # -s: silent, -o: discard output, -w: only show status code
        curl -s -o /dev/null -w "%{http_code}\n" "$TARGET" &
    done
}

for j in $(seq 1 $CONCURRENCY); do
    send_reqs &
done

echo "Attack in progress. Check your Manager logs for RPS/ERS!"
wait
echo "Stress test complete."
