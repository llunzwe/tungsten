pub mod redis;
pub mod memory;

pub use redis::*;
pub use memory::*;

use crate::domain::models::ValidationResult;
use crate::domain::ports::Cache as CachePort;
use async_trait::async_trait;
use std::sync::Arc;

pub async fn create_cache(config: &crate::infrastructure::config::RedisConfig) -> ValidationResult<Arc<dyn CachePort>> {
    if config.enabled {
        match RedisCache::new(&config.url).await {
            Ok(cache) => Ok(Arc::new(cache)),
            Err(e) => {
                tracing::warn!("Failed to create Redis cache: {}, falling back to in-memory cache", e);
                Ok(Arc::new(InMemoryCache::new()))
            }
        }
    } else {
        Ok(Arc::new(InMemoryCache::new()))
    }
}
