// Simplified metrics stub - monitoring features removed as per requirements
use std::collections::HashMap;
use std::sync::Arc;
use tokio::sync::RwLock;

#[derive(Debug, Clone)]
pub struct Metrics {
    requests_total: Arc<RwLock<u64>>,
    requests_success: Arc<RwLock<u64>>,
    requests_error: Arc<RwLock<u64>>,
    active_connections: Arc<RwLock<u64>>,
}

impl Default for Metrics {
    fn default() -> Self {
        Self {
            requests_total: Arc::new(RwLock::new(0)),
            requests_success: Arc::new(RwLock::new(0)),
            requests_error: Arc::new(RwLock::new(0)),
            active_connections: Arc::new(RwLock::new(0)),
        }
    }
}

impl Metrics {
    pub fn new() -> Self {
        Self::default()
    }

    pub async fn increment_requests_total(&self) {
        let mut counter = self.requests_total.write().await;
        *counter += 1;
    }

    pub async fn increment_requests_success(&self) {
        let mut counter = self.requests_success.write().await;
        *counter += 1;
    }

    pub async fn increment_requests_error(&self) {
        let mut counter = self.requests_error.write().await;
        *counter += 1;
    }

    pub async fn get_metrics(&self) -> HashMap<String, u64> {
        let mut metrics = HashMap::new();
        metrics.insert("requests_total".to_string(), *self.requests_total.read().await);
        metrics.insert("requests_success".to_string(), *self.requests_success.read().await);
        metrics.insert("requests_error".to_string(), *self.requests_error.read().await);
        metrics.insert("active_connections".to_string(), *self.active_connections.read().await);
        metrics
    }
}

pub struct MetricsCollector {
    metrics: Metrics,
}

impl Default for MetricsCollector {
    fn default() -> Self {
        Self {
            metrics: Metrics::new(),
        }
    }
}

impl MetricsCollector {
    pub fn new() -> Self {
        Self::default()
    }

    pub async fn increment_counter(&self, name: &str) {
        match name {
            "requests_total" => self.metrics.increment_requests_total().await,
            "requests_success" => self.metrics.increment_requests_success().await,
            "requests_error" => self.metrics.increment_requests_error().await,
            _ => {} // Ignore unknown counters
        }
    }

    pub fn record_histogram(&self, _name: &str, _value: f64) {
        // Simplified - no histogram recording
    }

    pub fn set_gauge(&self, _name: &str, _value: f64) {
        // Simplified - no gauge setting
    }

    pub async fn gather_metrics(&self) -> HashMap<String, u64> {
        self.metrics.get_metrics().await
    }
}
