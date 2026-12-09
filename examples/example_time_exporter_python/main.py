import os
import time
import random
from datetime import datetime, timezone
from prometheus_client import Gauge, Info, Counter, Histogram, start_http_server

VERSION = 'dev'

# Info adds the _info suffix, the metric is exposed as example_info
info = Info('example', 'Information about the time exporter')
unix_timestamp = Gauge('example_unix_time', 'Current Unix timestamp')
hour = Gauge('example_hour', 'Current hour in UTC')
minute = Gauge('example_minute', 'Current minute in UTC')
second = Gauge('example_second', 'Current second in UTC')
counter = Counter("example_counter", "Increase every second")
# Histogram adds _bucket, _sum and _count series
duration = Histogram(
    'example_random_duration_seconds',
    'Random duration in seconds',
    buckets=(0.05, 0.1, 0.25, 0.5, 1, 2.5, 5),
)

info.info({
    'version': VERSION,
    'start_time': datetime.fromtimestamp(time.time(), tz=timezone.utc).isoformat(),
    'implementation': 'python',
})
start_http_server(int(os.getenv('PORT', 8000)))
print(f"See http://127.0.0.1:{os.getenv('PORT', 8000)}/metrics for metrics")

while True:
    current_time = time.gmtime()
    unix_timestamp.set(int(time.time()))
    hour.set(current_time.tm_hour)
    minute.set(current_time.tm_min)
    second.set(current_time.tm_sec)
    counter.inc()
    duration.observe(random.expovariate(1 / 0.5))

    time.sleep(1)
