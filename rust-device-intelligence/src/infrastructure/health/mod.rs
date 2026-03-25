use crate::infrastructure::config::Config;
use std::sync::Arc;
use tokio::time::{self, Duration};
use tracing::{info, warn, error};

pub struct HealthChecker {
    config: Config,
    services: Vec<Box<dyn HealthCheck + Send + Sync>>,
}

impl HealthChecker {
    pub fn new(config: Config) -> Self {
        let mut services = Vec::new();

        // Add database health check if configured
        if config.external.cache_redis.enabled {
            services.push(Box::new(DatabaseHealthCheck::new()) as Box<dyn HealthCheck + Send + Sync>);
        }

        // Add external API health checks if configured
        if config.external.gsma_api.enabled {
            services.push(Box::new(ExternalApiHealthCheck::new("GSMA API", &config.external.gsma_api.base_url)));
        }

        if config.external.ml_service.enabled {
            services.push(Box::new(ExternalApiHealthCheck::new("ML Service", &config.external.ml_service.endpoint)));
        }

        Self { config, services }
    }

    pub async fn start_checking(self) {
        let interval = Duration::from_secs(self.config.observability.health_check.interval_seconds);

        info!("Starting health checks with interval: {:?}", interval);

        let mut interval_timer = time::interval(interval);

        loop {
            interval_timer.tick().await;

            for service in &self.services {
                let service_name = service.name();
                match service.check().await {
                    Ok(status) => {
                        if !status {
                            warn!("Health check failed for service: {}", service_name);
                        } else {
                            info!("Health check passed for service: {}", service_name);
                        }
                    }
                    Err(e) => {
                        error!("Health check error for service {}: {:?}", service_name, e);
                    }
                }
            }
        }
    }
}

#[async_trait::async_trait]
pub trait HealthCheck {
    fn name(&self) -> &str;
    async fn check(&self) -> Result<bool, Box<dyn std::error::Error + Send + Sync>>;
}

struct DatabaseHealthCheck;

impl DatabaseHealthCheck {
    fn new() -> Self {
        Self
    }
}

#[async_trait::async_trait]
impl HealthCheck for DatabaseHealthCheck {
    fn name(&self) -> &str {
        "Database"
    }

    async fn check(&self) -> Result<bool, Box<dyn std::error::Error + Send + Sync>> {
        // Implement actual database health check
        // For now, just return true
        Ok(true)
    }
}

struct ExternalApiHealthCheck {
    name: String,
    url: String,
}

impl ExternalApiHealthCheck {
    fn new(name: impl Into<String>, url: impl Into<String>) -> Self {
        Self {
            name: name.into(),
            url: url.into(),
        }
    }
}

#[async_trait::async_trait]
impl HealthCheck for ExternalApiHealthCheck {
    fn name(&self) -> &str {
        &self.name
    }

    async fn check(&self) -> Result<bool, Box<dyn std::error::Error + Send + Sync>> {
        match reqwest::get(&self.url).await {
            Ok(response) => Ok(response.status().is_success()),
            Err(_) => Ok(false),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_health_checker_creation() {
        let config = Config::default();
        let checker = HealthChecker::new(config);
        assert!(!checker.services.is_empty());
    }
}
