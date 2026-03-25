use std::sync::Arc;
use tokio::signal;
use tracing::{info, error, warn};
use tracing_subscriber::{layer::SubscriberExt, util::SubscriberInitExt};

mod infrastructure;
mod domain;

use infrastructure::config::Config;
use infrastructure::grpc::server::DeviceIntelligenceServer;
use infrastructure::metrics::MetricsCollector;
use infrastructure::cache::RedisCache;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    // Initialize tracing
    tracing_subscriber::registry()
        .with(
            tracing_subscriber::EnvFilter::try_from_default_env()
                .unwrap_or_else(|_| "device_intelligence=info".into()),
        )
        .with(tracing_subscriber::fmt::layer())
        .init();

    info!("Starting SmartSure Device Intelligence Engine v{}", env!("CARGO_PKG_VERSION"));

    // Load configuration
    let config = Config::from_env().unwrap_or_else(|e| {
        error!("Failed to load configuration: {}", e);
        std::process::exit(1);
    });

    info!("Configuration loaded successfully");

    // Initialize metrics collector
    let metrics = Arc::new(MetricsCollector::new());

    // Initialize cache
    let cache: Arc<dyn domain::ports::Cache> = if config.external.cache_redis.enabled {
        info!("Initializing Redis cache");
        match RedisCache::new(&config.external.cache_redis.url).await {
            Ok(cache) => Arc::new(cache),
            Err(e) => {
                warn!("Failed to initialize Redis cache, using in-memory cache: {}", e);
                Arc::new(infrastructure::cache::InMemoryCache::new())
            }
        }
    } else {
        info!("Using in-memory cache");
        Arc::new(infrastructure::cache::InMemoryCache::new())
    };

    // Initialize repositories
    let imei_repo: Arc<dyn domain::ports::ImeiRepository> = if config.services.imei_validation.enabled {
        info!("Initializing IMEI repository");
        Arc::new(infrastructure::persistence::postgres::PostgresImeiRepository::new(&config).await?)
    } else {
        warn!("IMEI validation service is disabled");
        Arc::new(infrastructure::persistence::mock::MockImeiRepository::new())
    };

    let fraud_repo: Arc<dyn domain::ports::FraudRepository> = if config.services.fraud_detection.enabled {
        info!("Initializing fraud repository");
        Arc::new(infrastructure::persistence::postgres::PostgresFraudRepository::new(&config).await?)
    } else {
        warn!("Fraud detection service is disabled");
        Arc::new(infrastructure::persistence::mock::MockFraudRepository::new())
    };

    let device_repo: Arc<dyn domain::ports::DeviceRepository> = if config.services.device_intelligence.enabled {
        info!("Initializing device repository");
        Arc::new(infrastructure::persistence::postgres::PostgresDeviceRepository::new(&config).await?)
    } else {
        warn!("Device intelligence service is disabled");
        Arc::new(infrastructure::persistence::mock::MockDeviceRepository::new())
    };

    // Initialize external clients
    let gsma_client: Option<Arc<dyn domain::ports::GsmaApiClient>> = if config.external.gsma_api.enabled {
        info!("Initializing GSMA API client");
        Some(Arc::new(infrastructure::external::gsma::GsmaApiClientImpl::new(&config.external.gsma_api)))
    } else {
        warn!("GSMA API client is disabled");
        None
    };

    let ml_client: Option<Arc<dyn domain::ports::MlServiceClient>> = if config.external.ml_service.enabled {
        info!("Initializing ML service client");
        Some(Arc::new(infrastructure::external::ml::MlServiceClientImpl::new(&config.external.ml_service)))
    } else {
        warn!("ML service client is disabled");
        None
    };

    // Initialize domain services
    let imei_service = if config.services.imei_validation.enabled {
        info!("Initializing IMEI service");
        Some(Arc::new(domain::services::ImeiService::new(
            imei_repo.clone(),
            gsma_client.clone(),
            cache.clone(),
        )))
    } else {
        None
    };

    let fraud_service = if config.services.fraud_detection.enabled {
        info!("Initializing fraud service");
        Some(Arc::new(domain::services::FraudService::new(
            fraud_repo.clone(),
            ml_client.clone(),
            cache.clone(),
        )))
    } else {
        None
    };

    let device_service = if config.services.device_intelligence.enabled {
        info!("Initializing device service");
        Some(Arc::new(domain::services::DeviceService::new(
            device_repo.clone(),
            imei_service.as_ref().map(|s| s.clone() as Arc<dyn domain::services::ImeiServiceTrait>),
            fraud_service.as_ref().map(|s| s.clone() as Arc<dyn domain::services::FraudServiceTrait>),
            cache.clone(),
        )))
    } else {
        None
    };

    // Initialize gRPC server
    let server_addr = format!("{}:{}", config.server.host, config.server.port);
    info!("Starting gRPC server on {}", server_addr);

    let grpc_server = DeviceIntelligenceServer::new(
        config.clone(),
        metrics.clone(),
        imei_service,
        fraud_service,
        device_service,
    );

    // Start metrics server if enabled
    if config.observability.metrics.enabled {
        let metrics_addr = format!("0.0.0.0:{}", config.observability.metrics.prometheus_port);
        info!("Starting metrics server on {}", metrics_addr);

        let metrics_server = infrastructure::metrics::MetricsServer::new(metrics_addr, metrics);
        tokio::spawn(async move {
            if let Err(e) = metrics_server.start().await {
                error!("Metrics server error: {}", e);
            }
        });
    }

    // Start health check if enabled
    if config.observability.health_check.enabled {
        info!("Starting health check service");
        let health_checker = infrastructure::health::HealthChecker::new(config.clone());
        tokio::spawn(async move {
            health_checker.start_checking().await;
        });
    }

    // Start gRPC server
    let server_handle = tokio::spawn(async move {
        if let Err(e) = grpc_server.start(&server_addr).await {
            error!("gRPC server error: {}", e);
            std::process::exit(1);
        }
    });

    info!("Device Intelligence Engine started successfully");
    info!("Services enabled:");
    info!("  - IMEI Validation: {}", config.services.imei_validation.enabled);
    info!("  - Fraud Detection: {}", config.services.fraud_detection.enabled);
    info!("  - Device Intelligence: {}", config.services.device_intelligence.enabled);

    // Wait for shutdown signal
    match signal::ctrl_c().await {
        Ok(()) => {
            info!("Shutdown signal received, stopping server...");
        }
        Err(err) => {
            error!("Unable to listen for shutdown signal: {}", err);
        }
    }

    // Graceful shutdown
    info!("Initiating graceful shutdown...");
    server_handle.abort();

    if let Err(e) = server_handle.await {
        if !e.is_cancelled() {
            error!("Error during server shutdown: {}", e);
        }
    }

    info!("Device Intelligence Engine shut down successfully");
    Ok(())
}
