use serde::{Deserialize, Serialize};
use std::env;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Config {
    pub server: ServerConfig,
    pub services: ServicesConfig,
    pub external: ExternalConfig,
    pub database: DatabaseConfig,
    pub observability: ObservabilityConfig,
    pub security: SecurityConfig,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ServerConfig {
    pub host: String,
    pub port: u16,
    pub workers: usize,
    pub max_connections: usize,
    pub timeout_seconds: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ServicesConfig {
    pub imei_validation: ServiceFeatureConfig,
    pub fraud_detection: ServiceFeatureConfig,
    pub device_intelligence: ServiceFeatureConfig,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ServiceFeatureConfig {
    pub enabled: bool,
    pub cache_ttl_seconds: u64,
    pub max_concurrent_requests: usize,
    pub timeout_seconds: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ExternalConfig {
    pub gsma_api: GsmaApiConfig,
    pub ml_service: MlServiceConfig,
    pub cache_redis: RedisConfig,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DatabaseConfig {
    pub enabled: bool,
    pub host: String,
    pub port: u16,
    pub user: String,
    pub password: String,
    pub name: String,
    pub ssl_mode: String,
    pub max_connections: u32,
    pub connection_timeout_seconds: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GsmaApiConfig {
    pub enabled: bool,
    pub base_url: String,
    pub api_key: String,
    pub timeout_seconds: u64,
    pub cache_ttl_seconds: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct MlServiceConfig {
    pub enabled: bool,
    pub endpoint: String,
    pub api_key: String,
    pub timeout_seconds: u64,
    pub model_version: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RedisConfig {
    pub enabled: bool,
    pub url: String,
    pub pool_size: usize,
    pub connection_timeout_seconds: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ObservabilityConfig {
    pub metrics: MetricsConfig,
    pub tracing: TracingConfig,
    pub health_check: HealthCheckConfig,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct MetricsConfig {
    pub enabled: bool,
    pub prometheus_port: u16,
    pub collect_interval_seconds: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TracingConfig {
    pub enabled: bool,
    pub jaeger_endpoint: String,
    pub service_name: String,
    pub sampling_ratio: f64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct HealthCheckConfig {
    pub enabled: bool,
    pub interval_seconds: u64,
    pub timeout_seconds: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SecurityConfig {
    pub tls: TlsConfig,
    pub rate_limiting: RateLimitingConfig,
    pub authentication: AuthConfig,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TlsConfig {
    pub enabled: bool,
    pub cert_path: String,
    pub key_path: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RateLimitingConfig {
    pub enabled: bool,
    pub requests_per_minute: u64,
    pub burst_limit: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AuthConfig {
    pub enabled: bool,
    pub jwt_secret: String,
    pub token_expiry_hours: u64,
}

impl Default for Config {
    fn default() -> Self {
        Self {
            server: ServerConfig {
                host: "0.0.0.0".to_string(),
                port: 8080,
                workers: num_cpus::get(),
                max_connections: 1000,
                timeout_seconds: 30,
            },
            services: ServicesConfig {
                imei_validation: ServiceFeatureConfig {
                    enabled: true,
                    cache_ttl_seconds: 3600, // 1 hour
                    max_concurrent_requests: 100,
                    timeout_seconds: 10,
                },
                fraud_detection: ServiceFeatureConfig {
                    enabled: true,
                    cache_ttl_seconds: 1800, // 30 minutes
                    max_concurrent_requests: 50,
                    timeout_seconds: 15,
                },
                device_intelligence: ServiceFeatureConfig {
                    enabled: true,
                    cache_ttl_seconds: 7200, // 2 hours
                    max_concurrent_requests: 25,
                    timeout_seconds: 20,
                },
            },
            external: ExternalConfig {
                gsma_api: GsmaApiConfig {
                    enabled: false,
                    base_url: "https://api.gsma.com".to_string(),
                    api_key: "".to_string(),
                    timeout_seconds: 10,
                    cache_ttl_seconds: 86400, // 24 hours
                },
                ml_service: MlServiceConfig {
                    enabled: false,
                    endpoint: "http://localhost:8000".to_string(),
                    api_key: "".to_string(),
                    timeout_seconds: 15,
                    model_version: "v1.0".to_string(),
                },
                cache_redis: RedisConfig {
                    enabled: false,
                    url: "redis://localhost:6379".to_string(),
                    pool_size: 10,
                    connection_timeout_seconds: 5,
                },
            },
            database: DatabaseConfig {
                enabled: false, // Initially disabled for safety
                host: "localhost".to_string(),
                port: 5432,
                user: "root".to_string(),
                password: "password".to_string(),
                name: "smartInsure".to_string(),
                ssl_mode: "disable".to_string(),
                max_connections: 10,
                connection_timeout_seconds: 30,
            },
            observability: ObservabilityConfig {
                metrics: MetricsConfig {
                    enabled: true,
                    prometheus_port: 9090,
                    collect_interval_seconds: 15,
                },
                tracing: TracingConfig {
                    enabled: false,
                    jaeger_endpoint: "http://localhost:14268/api/traces".to_string(),
                    service_name: "device-intelligence".to_string(),
                    sampling_ratio: 0.1,
                },
                health_check: HealthCheckConfig {
                    enabled: true,
                    interval_seconds: 30,
                    timeout_seconds: 5,
                },
            },
            security: SecurityConfig {
                tls: TlsConfig {
                    enabled: false,
                    cert_path: "".to_string(),
                    key_path: "".to_string(),
                },
                rate_limiting: RateLimitingConfig {
                    enabled: true,
                    requests_per_minute: 1000,
                    burst_limit: 100,
                },
                authentication: AuthConfig {
                    enabled: false,
                    jwt_secret: "".to_string(),
                    token_expiry_hours: 24,
                },
            },
        }
    }
}

impl Config {
    pub fn from_env() -> Result<Self, config::ConfigError> {
        let mut builder = config::Config::builder()
            .add_source(config::File::with_name("config/default").required(false))
            .add_source(
                config::Environment::with_prefix("DEVICE_INTELLIGENCE")
                    .separator("_")
                    .try_parsing(true),
            );

        // Load from current directory or parent directory
        if let Ok(config_path) = env::var("CONFIG_PATH") {
            builder = builder.add_source(config::File::with_name(&config_path));
        }

        let config = builder.build()?;
        config.try_deserialize()
    }

    pub fn is_service_enabled(&self, service_name: &str) -> bool {
        match service_name {
            "imei_validation" => self.services.imei_validation.enabled,
            "fraud_detection" => self.services.fraud_detection.enabled,
            "device_intelligence" => self.services.device_intelligence.enabled,
            _ => false,
        }
    }

    pub fn get_service_config(&self, service_name: &str) -> Option<&ServiceFeatureConfig> {
        match service_name {
            "imei_validation" => Some(&self.services.imei_validation),
            "fraud_detection" => Some(&self.services.fraud_detection),
            "device_intelligence" => Some(&self.services.device_intelligence),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_default_config() {
        let config = Config::default();
        assert_eq!(config.server.port, 50051);
        assert!(config.services.imei_validation.enabled);
        assert!(config.observability.metrics.enabled);
    }

    #[test]
    fn test_service_enabled() {
        let config = Config::default();
        assert!(config.is_service_enabled("imei_validation"));
        assert!(!config.is_service_enabled("unknown_service"));
    }
}
