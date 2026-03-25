# SmartSure Monitoring and Observability Stack

This directory contains the configuration and setup for the SmartSure Insurance Platform monitoring and observability stack.

## Architecture Overview

The monitoring stack consists of:

- **Prometheus**: Metrics collection and alerting
- **Grafana**: Dashboard visualization and analytics
- **ELK Stack** (Elasticsearch, Logstash, Kibana): Centralized logging
- **Jaeger**: Distributed tracing
- **AlertManager**: Alert management and notifications

## Components

### Prometheus
- **Port**: 9090
- **Configuration**: `prometheus/prometheus.yml`
- **Rules**: `prometheus/rules.yml`
- **Metrics endpoints**:
  - SmartSure API: `http://localhost:8082/metrics`
  - Rust Device Intelligence: `http://localhost:8080/metrics`
  - Hyperledger Fabric: `http://localhost:7051/metrics`

### Grafana
- **Port**: 3000
- **Admin credentials**: admin / smartsure2024!
- **Dashboard**: Pre-configured SmartSure overview dashboard
- **Data source**: Prometheus (auto-configured)

### ELK Stack

#### Elasticsearch
- **Port**: 9200
- **Configuration**: `elasticsearch/elasticsearch.yml`
- **Index pattern**: `smartsure-*`

#### Logstash
- **Ports**:
  - 5000: Go application logs
  - 5001: Rust Device Intelligence logs
  - 5002: Hyperledger Fabric logs
- **Configuration**: `logstash/logstash.conf`

#### Kibana
- **Port**: 5601
- **Configuration**: `kibana/kibana.yml`
- **Default dashboard**: SmartSure log overview

### Jaeger
- **UI Port**: 16686
- **OTLP gRPC Port**: 4317
- **OTLP HTTP Port**: 4318
- **Configuration**: `jaeger/jaeger-config.yml`

## Quick Start

### Using Docker Compose

1. **Start the monitoring stack**:
```bash
cd monitoring
docker-compose -f docker-compose.monitoring.yml up -d
```

2. **Access services**:
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/smartsure2024!)
- Kibana: http://localhost:5601
- Jaeger: http://localhost:16686

3. **Configure application logging**:

For Go applications, configure structured logging to send to Logstash:
```go
logger := logrus.New()
logger.SetFormatter(&logrus.JSONFormatter{})

// Send logs to Logstash
// This would typically be done through a log shipper like Filebeat
```

For Rust applications, configure tracing to export to Jaeger:
```rust
use tracing_subscriber::fmt;
use opentelemetry::sdk::trace::Tracer;
use opentelemetry_jaeger::Propagator;

// Configure Jaeger exporter
```

### Manual Setup

1. **Prometheus**:
```bash
# Install Prometheus
wget https://github.com/prometheus/prometheus/releases/download/v2.45.0/prometheus-2.45.0.linux-amd64.tar.gz
tar xvf prometheus-2.45.0.linux-amd64.tar.gz
cd prometheus-2.45.0.linux-amd64/

# Copy configuration
cp /path/to/smartsure/monitoring/prometheus/prometheus.yml ./prometheus.yml

# Start Prometheus
./prometheus --config.file=prometheus.yml
```

2. **Grafana**:
```bash
# Install Grafana
sudo apt-get install grafana

# Copy provisioning configuration
sudo cp -r monitoring/grafana/provisioning/* /etc/grafana/provisioning/

# Restart Grafana
sudo systemctl restart grafana-server
```

3. **ELK Stack**:
```bash
# Install Elasticsearch
wget -qO - https://artifacts.elastic.co/GPG-KEY-elasticsearch | sudo apt-key add -
echo "deb https://artifacts.elastic.co/packages/8.x/apt stable main" | sudo tee /etc/apt/sources.list.d/elastic-8.x.list
sudo apt-get update && sudo apt-get install elasticsearch

# Install Logstash
sudo apt-get install logstash

# Install Kibana
sudo apt-get install kibana

# Copy configurations
sudo cp monitoring/elasticsearch/elasticsearch.yml /etc/elasticsearch/elasticsearch.yml
sudo cp monitoring/logstash/logstash.conf /etc/logstash/conf.d/smartsure.conf
sudo cp monitoring/kibana/kibana.yml /etc/kibana/kibana.yml
```

## Configuration Details

### Application Integration

#### Go Application Metrics
```go
// Add Prometheus metrics middleware
prometheus := prometheus.NewPrometheus("smartsure", nil)
prometheus.Use(echo.WrapMiddleware)

// Expose metrics endpoint
e.Metrics(prometheus)
```

#### Rust Application Metrics
```rust
// Add metrics collection
use prometheus::{register_counter, register_histogram};

// Register metrics
lazy_static! {
    static ref HTTP_REQUESTS_TOTAL: Counter = register_counter!(
        "http_requests_total",
        "Total number of HTTP requests"
    ).unwrap();
}
```

#### Logging Configuration

**Go Structured Logging**:
```go
logger := logrus.New()
logger.SetFormatter(&logrus.JSONFormatter{
    FieldMap: logrus.FieldMap{
        logrus.FieldKeyTime:  "timestamp",
        logrus.FieldKeyLevel: "level",
        logrus.FieldKeyMsg:   "message",
    },
})
```

**Rust Structured Logging**:
```rust
use tracing_subscriber::{fmt, EnvFilter};

// Configure JSON logging
tracing_subscriber::fmt()
    .json()
    .with_env_filter(EnvFilter::from_default_env())
    .init();
```

### Alerting Rules

Prometheus alerting rules are configured in `prometheus/rules.yml`:

- **API Service**: Error rate and latency alerts
- **Device Intelligence**: Service availability alerts
- **Blockchain**: Network availability alerts
- **Database**: Connection and performance alerts
- **Business Metrics**: Claim rate and policy expiry alerts

### Dashboard Configuration

Grafana dashboards are automatically provisioned from `grafana/provisioning/dashboards/`.

Key dashboards:
- **SmartSure Overview**: System-wide metrics and KPIs
- **API Performance**: Request rates, latencies, error rates
- **Blockchain Health**: Network status, transaction rates
- **Business Metrics**: Policy/claim volumes, revenue tracking

## Security Considerations

### Development vs Production

**Development** (current configuration):
- No authentication required
- All services accessible locally
- Default credentials used

**Production** requirements:
- Implement proper authentication
- Use HTTPS/TLS for all services
- Configure network security
- Set up proper access controls
- Implement audit logging

### Monitoring Security

1. **Network Security**:
   - Restrict access to monitoring ports
   - Use internal networks for service communication
   - Implement firewall rules

2. **Authentication**:
   - Configure Grafana authentication
   - Set up Kibana security
   - Implement API keys for metric scraping

3. **Data Protection**:
   - Encrypt sensitive log data
   - Implement log retention policies
   - Configure audit logging for monitoring access

## Troubleshooting

### Common Issues

1. **Prometheus can't scrape targets**:
   - Check if target services are running
   - Verify metrics endpoints are accessible
   - Check network connectivity

2. **Grafana can't connect to Prometheus**:
   - Verify Prometheus is running on port 9090
   - Check Grafana datasource configuration
   - Review network connectivity

3. **ELK stack not receiving logs**:
   - Check Logstash input configuration
   - Verify application logging configuration
   - Review Logstash pipeline for errors

4. **Jaeger not receiving traces**:
   - Check OTLP endpoint configuration
   - Verify application tracing setup
   - Review Jaeger logs for connection issues

### Logs and Debugging

**Check service logs**:
```bash
# Docker containers
docker logs smartsure-prometheus
docker logs smartsure-grafana

# System services
sudo journalctl -u prometheus
sudo journalctl -u grafana-server
```

**Test metric endpoints**:
```bash
curl http://localhost:8082/metrics
curl http://localhost:8080/health
```

## Future Enhancements

- **Service Mesh Integration**: Istio/Linkerd for advanced observability
- **Log Aggregation**: Fluentd/Filebeat for advanced log shipping
- **Metrics Enhancement**: Custom business metrics and KPIs
- **Alert Automation**: Integration with PagerDuty/OpsGenie
- **Anomaly Detection**: ML-based anomaly detection for metrics
- **Cost Optimization**: Metrics-based resource optimization

## Maintenance

### Backup and Recovery

1. **Prometheus data**:
```bash
# Backup metrics data
tar czf prometheus_backup.tar.gz /var/lib/prometheus/
```

2. **Grafana dashboards**:
```bash
# Export dashboards via API
curl http://localhost:3000/api/dashboards/db/smartsure-dashboard > dashboard.json
```

3. **Elasticsearch data**:
```bash
# Create snapshot
curl -X PUT "localhost:9200/_snapshot/my_backup/snapshot_1?wait_for_completion=true"
```

### Updates and Upgrades

1. **Update Docker images**:
```bash
docker-compose -f docker-compose.monitoring.yml pull
docker-compose -f docker-compose.monitoring.yml up -d
```

2. **Update configurations**:
- Backup current configurations
- Apply new configurations
- Restart services
- Verify functionality

3. **Monitor after updates**:
- Check service health
- Verify metrics collection
- Test alerting functionality
- Review dashboard accuracy
