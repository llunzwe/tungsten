use prometheus::{Encoder, TextEncoder, register_counter, register_histogram, register_gauge};
use prometheus::{Counter, Histogram, Gauge};
use lazy_static::lazy_static;
use std::collections::HashMap;
use std::sync::Arc;
use tokio::sync::RwLock;

lazy_static! {
    static ref REQUESTS_TOTAL: Counter = register_counter!(
        "device_intelligence_requests_total",
        "Total number of requests processed"
    ).unwrap();

    static ref REQUESTS_SUCCESS: Counter = register_counter!(
        "device_intelligence_requests_success_total",
        "Total number of successful requests"
    ).unwrap();

    static ref REQUESTS_ERROR: Counter = register_counter!(
        "device_intelligence_requests_error_total",
        "Total number of failed requests"
    ).unwrap();

    static ref REQUEST_DURATION: Histogram = register_histogram!(
        "device_intelligence_request_duration_seconds",
        "Request duration in seconds",
        vec![0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1.0, 2.5, 5.0, 10.0]
    ).unwrap();

    static ref ACTIVE_CONNECTIONS: Gauge = register_gauge!(
        "device_intelligence_active_connections",
        "Number of active connections"
    ).unwrap();
}

pub struct MetricsCollector {
    custom_counters: Arc<RwLock<HashMap<String, Counter>>>,
    custom_histograms: Arc<RwLock<HashMap<String, Histogram>>>,
    custom_gauges: Arc<RwLock<HashMap<String, Gauge>>>,
}

impl MetricsCollector {
    pub fn new() -> Self {
        Self {
            custom_counters: Arc::new(RwLock::new(HashMap::new())),
            custom_histograms: Arc::new(RwLock::new(HashMap::new())),
            custom_gauges: Arc::new(RwLock::new(HashMap::new())),
        }
    }

    pub fn increment_counter(&self, name: &str) {
        match name {
            "imei_validation_requests_total" => REQUESTS_TOTAL.inc(),
            "imei_validation_requests_success" => REQUESTS_SUCCESS.inc(),
            "imei_validation_requests_error" => REQUESTS_ERROR.inc(),
            "fraud_detection_requests_total" => REQUESTS_TOTAL.inc(),
            "fraud_detection_requests_success" => REQUESTS_SUCCESS.inc(),
            "fraud_detection_requests_error" => REQUESTS_ERROR.inc(),
            "imei_batch_validation_requests_total" => REQUESTS_TOTAL.inc(),
            "imei_batch_validation_requests_success" => REQUESTS_SUCCESS.inc(),
            "imei_batch_validation_requests_error" => REQUESTS_ERROR.inc(),
            _ => {
                // Handle custom counters
                let counters = self.custom_counters.try_read().unwrap();
                if let Some(counter) = counters.get(name) {
                    counter.inc();
                }
            }
        }
    }

    pub fn record_histogram(&self, name: &str, value: f64) {
        match name {
            "imei_validation_duration" | "fraud_detection_duration" | "imei_batch_validation_duration" => {
                REQUEST_DURATION.observe(value);
            }
            _ => {
                // Handle custom histograms
                let histograms = self.custom_histograms.try_read().unwrap();
                if let Some(histogram) = histograms.get(name) {
                    histogram.observe(value);
                }
            }
        }
    }

    pub fn set_gauge(&self, name: &str, value: f64) {
        match name {
            "active_connections" => ACTIVE_CONNECTIONS.set(value),
            _ => {
                // Handle custom gauges
                let gauges = self.custom_gauges.try_read().unwrap();
                if let Some(gauge) = gauges.get(name) {
                    gauge.set(value);
                }
            }
        }
    }

    pub fn increment_gauge(&self, name: &str) {
        match name {
            "active_connections" => ACTIVE_CONNECTIONS.inc(),
            _ => {
                // Handle custom gauges
                let gauges = self.custom_gauges.try_read().unwrap();
                if let Some(gauge) = gauges.get(name) {
                    gauge.inc();
                }
            }
        }
    }

    pub fn decrement_gauge(&self, name: &str) {
        match name {
            "active_connections" => ACTIVE_CONNECTIONS.dec(),
            _ => {
                // Handle custom gauges
                let gauges = self.custom_gauges.try_read().unwrap();
                if let Some(gauge) = gauges.get(name) {
                    gauge.dec();
                }
            }
        }
    }

    pub async fn register_custom_counter(&self, name: &str, help: &str) -> Result<(), prometheus::Error> {
        let counter = register_counter!(name, help)?;
        let mut counters = self.custom_counters.write().await;
        counters.insert(name.to_string(), counter);
        Ok(())
    }

    pub async fn register_custom_histogram(&self, name: &str, help: &str, buckets: Vec<f64>) -> Result<(), prometheus::Error> {
        let histogram = register_histogram!(name, help, buckets)?;
        let mut histograms = self.custom_histograms.write().await;
        histograms.insert(name.to_string(), histogram);
        Ok(())
    }

    pub async fn register_custom_gauge(&self, name: &str, help: &str) -> Result<(), prometheus::Error> {
        let gauge = register_gauge!(name, help)?;
        let mut gauges = self.custom_gauges.write().await;
        gauges.insert(name.to_string(), gauge);
        Ok(())
    }

    pub fn gather_metrics(&self) -> Result<String, Box<dyn std::error::Error>> {
        let encoder = TextEncoder::new();
        let metric_families = prometheus::gather();
        let mut buffer = Vec::new();
        encoder.encode(&metric_families, &mut buffer)?;
        Ok(String::from_utf8(buffer)?)
    }
}

pub struct MetricsServer {
    addr: String,
    metrics: Arc<MetricsCollector>,
}

impl MetricsServer {
    pub fn new(addr: String, metrics: Arc<MetricsCollector>) -> Self {
        Self { addr, metrics }
    }

    pub async fn start(self) -> Result<(), Box<dyn std::error::Error>> {
        use warp::Filter;

        let metrics = self.metrics;

        let metrics_route = warp::path("metrics")
            .map(move || {
                match metrics.gather_metrics() {
                    Ok(metrics) => warp::reply::with_header(
                        metrics,
                        "content-type",
                        "text/plain; charset=utf-8"
                    ),
                    Err(_) => warp::reply::with_status(
                        "Internal Server Error".to_string(),
                        warp::http::StatusCode::INTERNAL_SERVER_ERROR
                    )
                }
            });

        let health_route = warp::path("health")
            .map(|| {
                warp::reply::with_header(
                    "OK",
                    "content-type",
                    "text/plain; charset=utf-8"
                )
            });

        let routes = metrics_route.or(health_route);

        warp::serve(routes)
            .run(self.addr.parse::<std::net::SocketAddr>()?)
            .await;

        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_metrics_collector_creation() {
        let collector = MetricsCollector::new();
        assert!(collector.custom_counters.try_read().unwrap().is_empty());
    }

    #[test]
    fn test_counter_increment() {
        let collector = MetricsCollector::new();
        collector.increment_counter("imei_validation_requests_total");
        // Prometheus counters don't expose values directly for testing
        // but we can verify the function doesn't panic
    }

    #[tokio::test]
    async fn test_custom_counter_registration() {
        let collector = MetricsCollector::new();
        let result = collector.register_custom_counter("test_counter", "Test counter").await;
        assert!(result.is_ok());
    }
}
