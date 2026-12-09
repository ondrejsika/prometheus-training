[Ondrej Sika (sika.io)](https://which.sika.io) | <ondrej@sika.io> | [course ->](#course) | [install ->](#install-prometheus-locally) | [**Skoleni Prometheus**](https://ondrej-sika.cz/skoleni/prometheus/) 🚀💻

![](images/prometheus_github.svg)

# Prometheus Training

Source of my Prometheus Training

## About Course

- [Prometheus Training in Czech Republic](https://ondrej-sika.cz/skoleni/prometheus?_s=gh-prometheus-training)
- [Prometheus Training in Europe & Middle East](https://ondrej-sika.com/training/prometheus?_s=gh-prometheus-training)

### Any Questions?

Write me mail to <ondrej@sika.io>

### Related Courses

- [Kubernetes Training in Czech Republic](https://ondrej-sika.cz/skoleni/kubernetes?x_source=github-ondrejsika-prometheus-training&_s=gh-prometheus-training)
- [Kubernetes Training in Europe & Middle East](https://ondrej-sika.com/training/kubernetes?x_source=github-ondrejsika-prometheus-training&_s=gh-prometheus-training)

## About Me - Ondrej Sika

**DevOps Engineer, Consultant & Lecturer**

Git, Gitlab, Gitlab CI, Docker, Kubernetes, Terraform, Prometheus, ELK / EFK

## DevOps Live

<https://devopslive.cz>

<!--

## DevOps Kniha (kniha.sika.io)

<https://kniha.sika.io>

-->

## Star, Create Issues, Fork, and Contribute

Feel free to star this repository or fork it.

If you found bug, create issue or pull request.

Also feel free to propose improvements by creating issues.

## Chat

For sharing links & "secrets".

- Campfire - https://sika.link/join-campfire
- Slack - https://sikapublic.slack.com/
- Microsoft Teams
- https://sika.link/chat (tlk.io)

<!-- BEGIN Install -->

## Install Prometheus Locally

<!-- BEGIN Install Mac -->

### Mac

```
brew install sikalabs/tap/slu
brew install prometheus
brew install thanos
sudo slu install-bin alertmanager
```

<!-- END Install Mac -->

<!-- BEGIN Install Linux -->

### Linux

Install [slu](https://github.com/sikalabs/slu)

```
curl -fsSL https://raw.githubusercontent.com/sikalabs/slu/master/install.sh | sudo sh
```

Install tools

```
sudo slu install-bin prometheus
sudo slu install-bin alertmanager
sudo slu install-bin thanos
```

<!-- END Install Linux -->

<!-- END Install -->

## Course

## Agenda

- Prometheus
  - Intro
  - Install Prometheus
  - Basic configuration
  - Scraping & Exporters
  - Push Gateway
  - PromQL
  - Alerting
- Alert Manager
  - Install Alert Manager
  - Routes
  - Receivers
- Grafana
  - Instal Grafana
  - Working with dashboards
  - Prometheus integration

## What is Prometheus?

Prometheus is an open-source systems monitoring and alerting toolkit originally built at SoundCloud. Since its inception in 2012, many companies and organizations have adopted Prometheus, and the project has a very active developer and user community. It is now a standalone open source project and maintained independently of any company. To emphasize this, and to clarify the project's governance structure, Prometheus joined the Cloud Native Computing Foundation in 2016 as the second hosted project, after Kubernetes. -- [Prometheus website](https://prometheus.io/docs/introduction/overview/#what-is-prometheus)

### Prometheus Features

- time series DB
- PromQL - a flexible query language
- metrics scraping
- support for push metrics (Push Gateway)
- service discovery & static config
- many exporters
- alert manager

### Prometheus Architecture

![Prometheus Architecture](images/prometheus-architecture.png)

### Metric Types

- Counter
- Gauge
- Histogram
- Summary

Docs: <https://prometheus.io/docs/concepts/metric_types/>

All examples below use metrics of Prometheus itself, you can try them after [Test Prometheus with Simple Config](#test-prometheus-with-simple-config).

#### Counter

A counter is a cumulative metric whose value can only go up, or reset to zero when the process restarts. Use it for things you count: requests served, tasks completed, errors, bytes sent.

Counter names should end with `_total` (e.g. `prometheus_http_requests_total`).

```
# TYPE prometheus_http_requests_total counter
prometheus_http_requests_total{code="200",handler="/metrics"} 1234
```

The raw value of a counter is rarely useful (it depends on when the process started). Always use `rate()` or `increase()`, which also handle the counter resets:

```
rate(prometheus_http_requests_total[5m])
```

Don't use a counter for values that can go down (e.g. number of running jobs), use a gauge.

#### Gauge

A gauge is a single numerical value that can go up and down.

Use it for measured values like temperature or current memory usage, and for "counts" that can go up and down, like the number of concurrent requests or items in a queue.

```
# TYPE process_resident_memory_bytes gauge
process_resident_memory_bytes 1.2345678e+08
```

Use the value directly, or with `*_over_time` functions. Never use `rate()` on a gauge.

```
process_resident_memory_bytes
```

```
max_over_time(process_resident_memory_bytes[1h])
```

#### Histogram

A histogram samples observations (usually request durations or response sizes) and counts them in configurable buckets. It also provides a sum and a count of all observations.

A histogram with a base metric name `<basename>` exposes multiple time series:

- cumulative counters for the observation buckets, exposed as `<basename>_bucket{le="<upper inclusive bound>"}`
- the total sum of all observed values, exposed as `<basename>_sum`
- the count of observations, exposed as `<basename>_count` (identical to `<basename>_bucket{le="+Inf"}`)

Buckets are cumulative, each bucket counts all the observations less or equal (`le`) to its bound:

```
# TYPE prometheus_http_request_duration_seconds histogram
prometheus_http_request_duration_seconds_bucket{handler="/metrics",le="0.1"} 980
prometheus_http_request_duration_seconds_bucket{handler="/metrics",le="0.2"} 995
prometheus_http_request_duration_seconds_bucket{handler="/metrics",le="0.4"} 1000
prometheus_http_request_duration_seconds_bucket{handler="/metrics",le="+Inf"} 1000
prometheus_http_request_duration_seconds_sum{handler="/metrics"} 12.5
prometheus_http_request_duration_seconds_count{handler="/metrics"} 1000
```

The quantile is calculated on the server (in PromQL) using `histogram_quantile`. Apply `rate` on buckets first, then aggregate (`sum by (le)`), then calculate the quantile:

```
histogram_quantile(0.95, sum by (le) (rate(prometheus_http_request_duration_seconds_bucket[5m])))
```

Average from `_sum` and `_count`:

```
rate(prometheus_http_request_duration_seconds_sum[5m])
  / rate(prometheus_http_request_duration_seconds_count[5m])
```

The result is only as precise as the buckets are. Choose buckets around the values you care about (e.g. your SLO latency).

#### Summary

Similar to a histogram, a summary samples observations and provides a sum and a count of all observations. But it calculates configurable quantiles on the client (in the application) over a sliding time window.

A summary with a base metric name `<basename>` exposes multiple time series:

- streaming φ-quantiles (0 ≤ φ ≤ 1) of observations, exposed as `<basename>{quantile="<φ>"}`
- the total sum of all observed values, exposed as `<basename>_sum`
- the count of observations, exposed as `<basename>_count`

```
# TYPE go_gc_duration_seconds summary
go_gc_duration_seconds{quantile="0"} 4.5e-05
go_gc_duration_seconds{quantile="0.5"} 0.000123
go_gc_duration_seconds{quantile="1"} 0.0012
go_gc_duration_seconds_sum 0.25
go_gc_duration_seconds_count 1500
```

#### Histogram vs Summary

|                         | Histogram                              | Summary                                   |
| ----------------------- | -------------------------------------- | ----------------------------------------- |
| Quantile calculated     | on the server (`histogram_quantile`)   | on the client (in the application)        |
| Aggregation (instances) | yes, `sum by (le)` across instances    | no, quantiles can't be averaged or summed |
| Quantiles               | any, chosen in the query               | fixed, chosen in the code                 |
| Precision               | depends on the buckets                 | precise (configurable error)              |
| Cost                    | one series per bucket, cheap to update | cheap series, more expensive to update    |

Prefer a histogram. You usually run more instances of an application and need a quantile across all of them, which works only with a histogram. Use a summary only if you need a precise quantile of a single instance.

Newer Prometheus versions also support **native histograms**, which have dynamic buckets stored in a single series (no need to choose buckets upfront). See <https://prometheus.io/docs/specs/native_histograms/>

## Run Prometheus

### Test Prometheus with Simple Config

Run

```
prometheus --config.file=examples/prom-self-monitor.yml
```

or

```
./run-prometheus.sh examples/prom-self-monitor.yml
```

See <http://127.0.0.1:9090>

![](images/prometheus-default-view.png)

Examples:

- http://127.0.0.1:9090/graph?g0.expr=rate(prometheus_http_requests_total%7Bhandler%3D%22%2Fmetrics%22%7D%5B1m%5D)&g0.tab=0&g0.stacked=0&g0.range_input=1h&g1.expr=prometheus_http_requests_total%7Bhandler%3D%22%2Fmetrics%22%7D&g1.tab=0&g1.stacked=0&g1.range_input=1h

### Run Example Metrics Generator (using slu)

```
slu metrics-generator server
slu metrics-generator server -p 8001
slu metrics-generator server -p 8002
```

or in Docker

```
docker run --name metgen0 -d -p 8000:8000 sikalabs/slu:v0.87.0 slu metrics-generator server
docker run --name metgen1 -d -p 8001:8000 sikalabs/slu:v0.87.0 slu metrics-generator server
docker run --name metgen2 -d -p 8002:8000 sikalabs/slu:v0.87.0 slu metrics-generator server
```

Run Prometheus with those sample targets

```
prometheus --config.file=examples/prom-basic.yml
```

or

```
./run-prometheus.sh examples/prom-basic.yml
```

See:

- <http://127.0.0.1:9090>
- http://127.0.0.1:9090/graph?g0.expr=sum(rate(example_request_duration_seconds_count%5B1m%5D))%20by%20(instance)&g0.tab=1&g0.stacked=0&g0.show_exemplars=0&g0.range_input=1h

### Prometheus Targets

In Prometheus, targets are endpoints that expose metrics that Prometheus can scrape. Targets are typically applications or services that provide these metrics so that Prometheus can collect and store them for monitoring and alerting purposes.

See: http://localhost:9090/targets

## Prometeheus Exporters

### What are Prometeheus Exporters?

There are a number of libraries and servers which help in exporting existing metrics from third-party systems as Prometheus metrics. This is useful for cases where it is not feasible to instrument a given system with Prometheus metrics directly (for example, HAProxy or Linux system stats).

#### Popular exporters:

- Node Exporter (official) - <https://github.com/prometheus/node_exporter>
- Blackbox Exporter (official) - <https://github.com/prometheus/blackbox_exporter>
- cAdvisor (Docker) - <https://github.com/google/cadvisor>
- Kube State Metrics - <https://github.com/kubernetes/kube-state-metrics>
- MySQL Exporter (official) - <https://github.com/prometheus/mysqld_exporter>
- Postgres Exporter - <https://github.com/prometheus-community/postgres_exporter>

All exporters are on Prometheus website: <https://prometheus.io/docs/instrumenting/exporters/>
Defult ports of exporters: <https://github.com/prometheus/prometheus/wiki/Default-port-allocations>

### Node Exporter

[source](https://github.com/prometheus/node_exporter)

Install on host using Docker:

```
docker run --name node-exporter -d --net=host --pid=host -v /:/host:ro,rslave quay.io/prometheus/node-exporter --path.rootfs=/host
```

See: <http://prom.sikademo.com:9100/metrics>

Example for Mac (without rootfs and host network)

```
docker run --name node-exporter -d -p 9100:9100 --pid=host quay.io/prometheus/node-exporter
```

On Mac, Docker Desktop runs containers in a Linux VM, so `--pid=host` (and all the metrics) shows the **Linux VM**, not macOS. It's fine for learning, but for real macOS metrics install node_exporter natively (`brew install node_exporter`).

Run Prometheus with node_exporter scrape config:

```
prometheus --config.file=examples/prom-node-exporter.yml
```

or

```
./run-prometheus.sh examples/prom-node-exporter.yml
```

### Blackbox Exporter

[source](https://github.com/prometheus/blackbox_exporter)

Install on host using Docker:

```
docker run --rm -d -p 9115:9115 --name blackbox_exporter -v $(pwd)/examples/blackbox_exporter:/etc/blackbox_exporter prom/blackbox-exporter:master
```

See: <http://localhost:9115/metrics>

Check status code 200 on website:

- sika.io: <http://localhost:9115/probe?module=http_2xx&target=https://sika.io>
- foo.int (not working): <http://localhost:9115/probe?module=http_2xx&target=https://foo.int>

Run Prometheus with balackbox_exporter config:

```
prometheus --config.file=examples/prom-blackbox.yml
```

or

```
./run-prometheus.sh examples/prom-blackbox.yml
```

### cAdvisor

[source](https://github.com/google/cadvisor)

Install on host using Docker:

```
docker run --volume=/:/rootfs:ro --volume=/var/run:/var/run:ro --volume=/sys:/sys:ro --volume=/var/lib/docker/:/var/lib/docker:ro --volume=/dev/disk/:/dev/disk:ro --publish=9338:9338 --detach=true --name=cadvisor gcr.io/cadvisor/cadvisor --port=9338
```

See:

- Metrics: <http://prom.sikademo.com:9338/metrics>
- Dashboard: <http://prom.sikademo.com:9338/>

## PromQL

- http://prom.sikademo.com:9090/
- http://prom.sikademo.com:9090/targets
- http://prom.sikademo.com:9090/graph?g0.expr=node_load1&g0.tab=0&g0.stacked=0&g0.range_input=1h

Select time series

```
up
```

```
node_network_receive_bytes_total
```

```
{__name__="node_network_receive_bytes_total"}
```

```
node_network_receive_bytes_total / {__name__="node_network_receive_bytes_total"}
```

See: http://prom.sikademo.com:9090/graph?g0.expr=node_network_receive_bytes_total%20%2F%20%7B__name__%3D%22node_network_receive_bytes_total%22%7D&g0.tab=1&g0.stacked=0&g0.show_exemplars=0&g0.range_input=1h&g1.expr=node_network_receive_bytes_total&g1.tab=1&g1.stacked=0&g1.show_exemplars=0&g1.range_input=1h

Select time series by label

```
up{job="prometheus"}
```

```
node_network_receive_bytes_total{device="eth0"}
```

```
node_network_receive_bytes_total{device!="lo"}
```

Regular Expressions

```
node_network_receive_bytes_total{device=~"eth.+"}
```

```
node_network_receive_bytes_total{device!~"eth.+"}
```

```
node_network_receive_bytes_total{device=~"eth0|lo"}
```

```
{__name__=~"node_network_(receive|transmit)_bytes_total"}
```

Count

```
count(up == 1)
```

Comparison operators (`==`, `!=`, `>`, `<`, `>=`, `<=`) filter by default. `up == 1` returns only the series whose value is `1` (with their original value), the rest is dropped. `count()` then counts the remaining series, so `count(up == 1)` is the number of targets that are up.

With the `bool` modifier, the comparison doesn't filter, it returns `1` (true) or `0` (false) for every series:

```
up == bool 1
```

```
sum(up == bool 1)
```

Use filtering for alerts and selecting series, use `bool` when you need a 0/1 value for every series (e.g. to graph it or sum it).

Offset

```
node_network_receive_bytes_total offset 1h
```

Rates

```
rate(node_network_receive_bytes_total[5m])
```

`rate` vs `irate`

- `rate()` returns the per-second average increase over the whole range (e.g. `[5m]`). It handles counter resets (e.g. after a restart) and extrapolates to the range boundaries.
- `irate()` uses only the last two samples in the range. It reacts fast, but it is noisy and skips everything between those two samples.
- Use `rate()` for alerts and recording rules. Use `irate()` only for zoomed-in graphs of fast-moving counters.
- The range should be at least 4× the scrape interval (e.g. `[1m]` for a 15s scrape interval), so there are always enough samples even if a scrape fails.

Always apply `rate` before `sum` (never `rate(sum(...))`). `rate` needs the raw counters to detect counter resets, a sum of counters from multiple targets hides the resets and returns wrong results.

```
sum by (instance) (rate(node_network_receive_bytes_total[5m]))
```

`increase()` returns the total increase over the range (it is `rate()` multiplied by the range in seconds), useful for "how many in the last hour":

```
increase(node_network_receive_bytes_total[1h])
```

### Examples

CPU usage in percent

```
100 * sum(rate(node_cpu_seconds_total{mode!="idle"}[5m]))
  / sum(rate(node_cpu_seconds_total[5m]))
```

CPU usage in percent by instance

```
100 * sum by(instance) (rate(node_cpu_seconds_total{mode!="idle"}[5m]))
  / sum by(instance) (rate(node_cpu_seconds_total[5m]))
```

Memory usage in percent

```
100 * ((node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes)
  / node_memory_MemTotal_bytes)
```

Use `MemAvailable`, not `MemFree` or `Active`. `MemAvailable` is the kernel's estimate of memory available for new applications without swapping, it counts reclaimable page cache as available. `MemFree` ignores the cache (usage looks too high), `Active` is just recently used memory (not what applications actually need).

Disk Usage in Percent

```
100 * (1 - (node_filesystem_avail_bytes{fstype!~"tmpfs|fuse.lxcfs|squashfs|vfat"} / node_filesystem_size_bytes{fstype!~"tmpfs|fuse.lxcfs|squashfs|vfat"}))
```

Network transmit in kbps (`rate` returns bytes per second, `* 8 / 1000` converts it to kilobits per second)

```
sum(rate(node_network_transmit_bytes_total{device=~"eth.*|enp.*"}[10m])) by (instance) * 8 / 1000
```

CPU Count

```
count without(cpu, mode) (node_cpu_seconds_total{mode="idle"})
```

See: http://prom.sikademo.com:9090/graph?g0.expr=count%20without(cpu%2C%20mode)%20(node_cpu_seconds_total%7Bmode%3D%22idle%22%7D)%20&g0.tab=1&g0.stacked=0&g0.show_exemplars=0&g0.range_input=1h

### predict_linear

`predict_linear` is a function to forecast future values of a time series based on its existing data points. It helps in estimating what the value of a given metric might be at a future time based on its trend over a specified period.

Start filling the disk

```
slu w -s 1000 -- slu generate-files tree -c 10 -p .
```

and see the prediction

```
100 * (1 - (predict_linear(node_filesystem_avail_bytes{mountpoint="/"}[1m], 3600) / node_filesystem_size_bytes{mountpoint="/"}))
```

```
predict_linear(node_filesystem_avail_bytes{mountpoint="/"}[1m], 60*60)
```

http://prom2.sikademo.com:9090/graph?g0.expr=100%20*%20(1%20-%20(predict_linear(node_filesystem_avail_bytes%7Bmountpoint%3D%22%2F%22%7D%5B1m%5D%2C%203600)%20%2F%20node_filesystem_size_bytes%7Bmountpoint%3D%22%2F%22%7D))&g0.tab=0&g0.stacked=0&g0.show_exemplars=0&g0.range_input=5m&g1.expr=predict_linear(node_filesystem_avail_bytes%7Bmountpoint%3D%22%2F%22%7D%5B1m%5D%2C%2060*60)&g1.tab=0&g1.stacked=0&g1.show_exemplars=0&g1.range_input=1h

### Saved Queries

```
prometheus --config.file=examples/prom-queries.yml
```

or

```
./run-prometheus.sh examples/prom-queries.yml
```

## Service Discovery

### Service Discovery using DNS

```
prometheus --config.file=examples/prom-sd-dns.yml
```

or

```
./run-prometheus.sh examples/prom-sd-dns.yml
```

### Service Discovery using file

Copy `examples/service-discovery-file.example.yml` to `examples/service-discovery-file.yml`

```
cp examples/service-discovery-file.example.yml examples/service-discovery-file.yml
```

```
prometheus --config.file=examples/prom-sd-file.yml
```

or

```
./run-prometheus.sh examples/prom-sd-file.yml
```

### Service Discovery using Consul

```
prometheus --config.file=examples/prom-sd-consul.yml
```

or

```
./run-prometheus.sh examples/prom-sd-consul.yml
```

## Push Gateway

### When (not) to use Push Gateway

Use Push Gateway only for **service-level batch jobs**: short-lived jobs (cron jobs, backups, CI jobs) which don't run long enough to be scraped, and whose result is not tied to a specific machine or instance (e.g. "last successful backup of the database").

Don't use it as a general way to push metrics instead of scraping:

- Push Gateway never forgets pushed metrics. There is no automatic staleness: if a job stops pushing, its last values stay in Push Gateway (and in Prometheus) until you delete them via the API.
- The `up` metric only tells if Push Gateway is up, not if the jobs behind it are healthy. Alert on a timestamp metric (e.g. `push_time_seconds`) instead.
- Push Gateway is a single point of failure and a bottleneck for all the jobs which push to it.

For long-running services, expose `/metrics` and let Prometheus scrape them.

Docs: <https://prometheus.io/docs/practices/pushing/>

### Run Push Gateway

Install Push Gateway using Docker:

```
docker run --name push-gateway -d -p 9091:9091 prom/pushgateway
```

See:

- Web UI: <http://prom.sikademo.com:9091/>
- Metrics: <http://prom.sikademo.com:9091/metrics>

### Examples

Push with label `{job="some_job"}`

```
echo "demo 3.14" | curl --data-binary @- http://prom.sikademo.com:9091/metrics/job/some_job
```

Push with label `{job="some_job",instance="some_instance"}`

```
cat <<EOF | curl --data-binary @- http://prom.sikademo.com:9091/metrics/job/some_job/instance/some_instance
# TYPE some_metric counter
some_metric{label="val1"} 42
# TYPE another_metric gauge
# HELP another_metric Just an example.
another_metric 2398.283
EOF
```

Delete metrics from Push Gateway:

```
curl -X DELETE http://prom.sikademo.com:9091/metrics/job/some_job
```

```
curl -X DELETE http://prom.sikademo.com:9091/metrics/job/some_job/instance/some_instance
```

### Scrape Push Gateway

Push Gateway is scraped like any other target. Set `honor_labels: true` in the scrape config, otherwise Prometheus overwrites the pushed `job` and `instance` labels with the labels of Push Gateway itself (the pushed ones are renamed to `exported_job` and `exported_instance`).

See [examples/prom-push-gw.yml](examples/prom-push-gw.yml)

```yaml
scrape_configs:
  - job_name: push-gw
    honor_labels: true
    static_configs:
      - targets:
          - prom.sikademo.com:9091
          - 127.0.0.1:9091
```

Run Prometheus with Push Gateway scrape config:

```
prometheus --config.file=examples/prom-push-gw.yml
```

or

```
./run-prometheus.sh examples/prom-push-gw.yml
```

## Alertmanager

### Maildev

We'll use [maildev](https://github.com/maildev/maildev) on [maildev.sikademo.com](https://maildev.sikademo.com)

### Run Alertmanager Example

Run Example Metrics Generators (skip if they are already running from [Run Example Metrics Generator](#run-example-metrics-generator-using-slu)):

```
docker run --name metgen0 -d -p 8000:8000 sikalabs/slu:v0.105.0 slu metrics-generator server
docker run --name metgen1 -d -p 8001:8000 sikalabs/slu:v0.105.0 slu metrics-generator server
docker run --name metgen2 -d -p 8002:8000 sikalabs/slu:v0.105.0 slu metrics-generator server
```

Run Prometheus with rules configuration

```
prometheus --config.file=examples/prom-alert.yml
```

See: <http://localhost:9090/alerts>

and in other tab run Alertmanager

```
alertmanager --config.file examples/am-basic.yml
```

See: <http://localhost:9093>

Stop metrics generators:

```
docker stop metgen0 metgen1 metgen2
```

See Alerts, Alertmanager and Emaildev. Start them and check again:

```
docker start metgen0 metgen1 metgen2
```

### Multiple Receivers Example

Use `./set-probe_success.sh` script to set everything up

```
./set-probe_success.sh frontend 1
./set-probe_success.sh backend 1
./set-probe_success.sh db 1
./set-probe_success.sh lb 1
```

Run Prometheus & Alertmanager:

```
prometheus --config.file=examples/prometheus.yml
```

```
alertmanager --config.file examples/alertmanager.yml
```

You can debug routes here: <https://prometheus.io/webtools/alerting/routing-tree-editor/>

Check Alerts & Alert Manager.

Fire some errors:

```
./set-probe_success.sh db 0
./set-probe_success.sh lb 0
```

Check Alerts, Alert Manager & MailDev.

Fix DB & LB and see Alerts, Alert Manager & MailDev again.

```
./set-probe_success.sh db 1
./set-probe_success.sh lb 1
```

### Jiralert

Send alert to Jira

https://github.com/prometheus-community/jiralert

## Grafana

### Grafana Screenshots

![](images/screenshots/01_01_dashboard.png)

![](images/screenshots/01_02_all_variables.png)

![](images/screenshots/01_03_variable_settings.png)

![](images/screenshots/01_04_histogram.png)

![](images/screenshots/01_05_rate_timeseries.png)

![](images/screenshots/01_06_rate_stat.png)

### Dashboards on Grafana.com

All dashboards are on: <https://grafana.com/grafana/dashboards>

My favourite dashboards:

- Node Exporter - `405` - https://grafana.com/grafana/dashboards/405
- Node Exporter - `11074` - https://grafana.com/grafana/dashboards/11074
- Postgres - `455` - https://grafana.com/grafana/dashboards/455
- Mysql - `6239` - https://grafana.com/grafana/dashboards/6239
- Traefik - `5851` - https://grafana.com/grafana/dashboards/5851
- Proxmox - `10347` - https://grafana.com/grafana/dashboards/10347
- Consul - `10642` - https://grafana.com/grafana/dashboards/10642
- Blackbox Exporter - `13659` - https://grafana.com/grafana/dashboards/13659-blackbox-exporter-http-prober/

Kubernetes

- K8 Cluster Detail Dashboard - `10856` - https://grafana.com/grafana/dashboards/10856
- 10 Project/NameSpace Based on Memory - `10551` - https://grafana.com/grafana/dashboards/10551
- Cluster Monitoring for Kubernetes - `10000` - https://grafana.com/grafana/dashboards/10000

### Declarative Grafana Alerting

Grafana alerting (alert rules, contact points and notification policies) can be provisioned from files, same as datasources and dashboards.

See: [examples/docker/grafana_alerting](examples/docker/grafana_alerting)

- [provisioning/alerting/rules.yml](examples/docker/grafana_alerting/provisioning/alerting/rules.yml) - alert rules
- [provisioning/alerting/contact-points.yml](examples/docker/grafana_alerting/provisioning/alerting/contact-points.yml) - contact points (email to MailDev)
- [provisioning/alerting/policies.yml](examples/docker/grafana_alerting/provisioning/alerting/policies.yml) - notification policies (routing)

Run it:

```
cd examples/docker/grafana_alerting
make up
```

See: <http://localhost:3000/alerting/list> and MailDev.

Provisioned resources are read-only in the UI. You can export any alert rule from the UI (_More_ -> _Export_) to get its provisioning YAML.

## Loki

![loki](./images/loki-doggos/loki1.jpg)
![loki](./images/loki-doggos/loki2.jpg)

[@wild.loki.appears](https://www.instagram.com/wild.loki.appears/)

[@loki](https://www.instagram.com/loki/)

```
helm upgrade --install loki loki \
  --repo https://grafana.github.io/helm-charts \
  --namespace loki \
  --create-namespace \
  --values examples/loki/loki.values.yml
```

If you don't have Grafana, you can install it.

```
helm upgrade --install grafana grafana \
  --repo https://grafana.github.io/helm-charts \
  --namespace grafana \
  --create-namespace \
  --values examples/loki/grafana.values.yml
```

```
helm upgrade --install promtail promtail \
  --repo https://grafana.github.io/helm-charts \
  --namespace promtail \
  --create-namespace \
  --values examples/loki/promtail.values.yml
```

Run some demo logging

```
kubectl apply -f examples/loki/loggen.yml -f examples/loki/loggen-fast.yml -f examples/loki/loggen-slow.yml -f examples/loki/loggen-json.yml
```

Add Loki data source `http://loki-read.loki:3100`

Queries

```
{app="loggen"}
```

```
{app=~"loggen.*"} | line_format "{{ .node_name }} {{ .app }}"
```

```
{app=~"loggen.*"} |= "ERROR"
```

```
{app=~"loggen.*"} != "DEBUG"
```

```
{app=~"loggen.*"} != "DEBUG" != "INFO"
```

```
{app=~"loggen.*"} !~ "DEBUG|INFO"
```

```
{app=~"loggen.*"} | pattern `<_> <_> <_> <level> <message>` | line_format "{{ .app }} -- {{ .level }} -- {{ .message }}"
```

```
{app="json-loggen"}
```

```
{app="json-loggen"} | json
```

```
{app="json-loggen"} | json | line_format "{{ .app }} -- {{ .level }} -- {{ .message }}"
```

logctl

```
kubectl port-forward -n loki svc/loki-read 3100:3100
```

```
export LOKI_ADDR=http://127.0.0.1:3100
```

```
logcli query '{app="loggen-slow"} | pattern `<_> <_> <_> <level> <msg>` | line_format "{{ .app }} -- {{.level}} -- {{.msg}}"'
```

## Thanos

- https://thanos.io/
- https://thanos.io/tip/thanos/quick-tutorial.md/

## Thanos Architecture

![Thanos Architecture](images/thanos_architecture.png)

### Thanos Example

```
cd examples/thanos
```

Run multiple Prometheuses (in US & EU zone)

```
./01_run-prom-us.sh
```

```
./02_run-prom-eu.sh
```

Run sidecars for those Prometheuses

```
./03_run-thanos-sidecar-us.sh
```

```
./04_run-thanos-sidecar-eu.sh
```

Run Thanos Store for each sidecar data

```
./05_run-thanos-store-us.sh
```

```
./06_run-thanos-store-eu.sh
```

Run Thanos Query connected to both sidecars and stores (stop any local Prometheus first, Thanos Query uses port 9090)

```
./07_run-thanos-query.sh
```

See Thanos Query UI on <http://127.0.0.1:9090>

## Prometheus API

Docs: <https://prometheus.io/docs/prometheus/latest/querying/api/>

### List All Metrics

in browser

<http://localhost:9090/api/v1/label/__name__/values>

using `curl`

```sh
curl -G http://localhost:9090/api/v1/label/__name__/values | jq
```

### List All Labels

in browser

<http://localhost:9090/api/v1/labels>

using `curl`

```sh
curl -G http://localhost:9090/api/v1/labels | jq
```

### Get Label Values

```
http://localhost:9090/api/v1/label/<label_name>/values
```

Example in browser

- <http://localhost:9090/api/v1/label/instance/values>
- <http://localhost:9090/api/v1/label/code/values>

using `curl`

```sh
curl -sG http://localhost:9090/api/v1/label/instance/values | jq
curl -sG http://localhost:9090/api/v1/label/code/values | jq
```

### List Targets

in browser

<http://localhost:9090/api/v1/targets>

using `curl`

```sh
curl -G http://localhost:9090/api/v1/targets | jq
```

### Instant Query

The following endpoint evaluates an instant query at a single point in time

Docs: <https://prometheus.io/docs/prometheus/latest/querying/api/#instant-queries>

Query

```
up
```

In browser

<http://localhost:9090/api/v1/query?query=up>

using `curl`

```sh
curl -s 'http://localhost:9090/api/v1/query?query=up'
```

or

```sh
curl -sG http://localhost:9090/api/v1/query -d 'query=up'
```

Output

```json
{
  "status": "success",
  "data": {
    "resultType": "vector",
    "result": [
      {
        "metric": {
          "__name__": "up", // Metric name
          "instance": "metrics-generator:8000",
          "job": "example"
        },
        "value": [
          1749011629.642, // Current timestamp in seconds
          "1" // Value of the metric (1 means up)
        ]
      }
    ]
  }
}
```

with specific time

```sh
curl -sG http://localhost:9090/api/v1/query -d 'query=up' -d 'time=2025-06-04T05:00:00Z'
```

Query

```
rate(example_request_duration_seconds_count[5m])
```

In browser

<http://localhost:9090/api/v1/query?query=rate(example_request_duration_seconds_count%5B5m%5D)>

using `curl`

```sh
curl -sG http://localhost:9090/api/v1/query -d 'query=rate(example_request_duration_seconds_count[5m])'
```

Output

```json
{
  "status": "success",
  "data": {
    "resultType": "vector",
    "result": [
      {
        "metric": {
          "instance": "metrics-generator:8000",
          "job": "example",
          "method": "GET",
          "path": "/bar",
          "status_code": "200"
        },
        "value": [1749012411.637, "20.34736842105263"]
      },
      {
        "metric": {
          "instance": "metrics-generator:8000",
          "job": "example",
          "method": "GET",
          "path": "/baz",
          "status_code": "200"
        },
        "value": [1749012411.637, "11.133333333333333"]
      },
      {
        "metric": {
          "instance": "metrics-generator:8000",
          "job": "example",
          "method": "GET",
          "path": "/baz",
          "status_code": "502"
        },
        "value": [1749012411.637, "1.0035087719298244"]
      },
      {
        "metric": {
          "instance": "metrics-generator:8000",
          "job": "example",
          "method": "GET",
          "path": "/foo",
          "status_code": "200"
        },
        "value": [1749012411.637, "9.898245614035087"]
      }
    ]
  }
}
```

### Range Query

The following endpoint evaluates a range query over a time range.

Docs: <https://prometheus.io/docs/prometheus/latest/querying/api/#range-queries>

Query

```
up
```

In browser

<http://localhost:9090/api/v1/query_range?query=up&start=2025-06-04T04:00:00Z&end=2025-06-04T05:00:00Z&step=600>

Using `curl`

```sh
curl -sG http://localhost:9090/api/v1/query_range \
  -d 'query=up' \
  -d 'start=2025-06-04T05:00:00Z' \
  -d 'end=2025-06-04T05:05:00Z' \
  -d 'step=60' | jq
```

Query

```
rate(example_request_duration_seconds_count[5m])
```

In browser

<http://localhost:9090/api/v1/query_range?query=rate(example_request_duration_seconds_count%5B5m%5D)&start=2025-06-04T05:00:00Z&end=2025-06-04T05:05:00Z&step=60>

Using `curl`

```sh
curl -sG http://localhost:9090/api/v1/query_range \
  -d 'query=rate(example_request_duration_seconds_count[5m])' \
  -d 'start=2025-06-04T05:00:00Z' \
  -d 'end=2025-06-04T05:05:00Z' \
  -d 'step=60' | jq
```

## Uptime Monitoring and Status Pages

### uptime-doggo

**uptime-doggo** is SikaLabs alternative to uptime-kuma with extended features like:

- declarative configuration for monitoring checks in YAML
- single go binary for easy deployment
- OIDC SSO support
- Stateless or Postgres (no SQLite or MySQL)

Check out

- https://github.com/sikalabs/uptime-doggo (GitHub repository)
- https://github.com/sikalabs/uptime-doggo/tree/master/example (Example configuration)
- https://status-v2.sikalabs.io/status/sikalabs (live status page)

### uptime-kuma

**uptime-kuma** is a popular self-hosted uptime monitoring tool that provides a web interface to monitor the status of your services and send notifications when they go down.

- https://uptime.kuma.pet (home page)
- https://uptime.kuma.pet/docs/ (documentation)
- https://github.com/louislam/uptime-kuma (GitHub repository)

## Thank you! & Questions?

That's it. Do you have any questions? **Let's go for a beer!**

### Ondrej Sika

- email: <ondrej@sika.io>
- web: <https://sika.io>
- twitter: [@ondrejsika](https://twitter.com/ondrejsika)
- linkedin: [/in/ondrejsika/](https://linkedin.com/in/ondrejsika/)
- Newsletter, Slack, Facebook & Linkedin Groups: <https://join.sika.io>

_Do you like the course? Write me recommendation on Twitter (with handle `@ondrejsika`) and LinkedIn (add me [/in/ondrejsika](https://www.linkedin.com/in/ondrejsika/) and I'll send you request for recommendation). **Thanks**._

Wanna to go for a beer or do some work together? Just [book me](https://book-me.sika.io) :)

## Resources

- Prometheus vs Others - https://prometheus.io/docs/introduction/comparison/

## Examples from Training

### 2026-12-08

- Full example (Prometheus, Grafana, Thanos) - https://github.com/sika-training-examples/2026-12-09_prometheus_full_example
- Local development of dashboards (with Claude) - https://github.com/sika-training-examples/2026-12-09_grafana_dashboards

### 2025-03-07

- https://github.com/sika-training-examples/2025-03-08_example-server-with-metrics

### 2022-10-24 Solargis

- https://github.com/sika-training-examples/2022-10-25-solargis-go-server-with-metrics

## Sources

- https://valyala.medium.com/promql-tutorial-for-beginners-9ab455142085
- https://medium.com/@kavyaprathyusha/rate-vs-irate-in-promql-a172e3d9c38f
