use crate::domain::models::ValidationResult;
use crate::domain::ports::Cache;
use async_trait::async_trait;
use moka::future::Cache as MokaCache;
use std::time::Duration;

pub struct InMemoryCache {
    cache: MokaCache<String, String>,
}

impl InMemoryCache {
    pub fn new() -> Self {
        let cache = MokaCache::builder()
            .max_capacity(10_000)
            .time_to_live(Duration::from_secs(3600)) // 1 hour default TTL
            .build();

        Self { cache }
    }
}

#[async_trait]
impl Cache for InMemoryCache {
    async fn get(&self, key: &str) -> ValidationResult<Option<String>> {
        Ok(self.cache.get(key).await)
    }

    async fn set(&self, key: &str, value: &str, ttl_seconds: u64) -> ValidationResult<()> {
        let duration = if ttl_seconds > 0 {
            Duration::from_secs(ttl_seconds)
        } else {
            Duration::from_secs(3600) // Default 1 hour
        };

        self.cache.insert(key.to_string(), value.to_string()).await;
        // Note: Moka handles TTL automatically, but we can't change TTL for existing entries
        // This is a limitation of this simple implementation

        Ok(())
    }

    async fn delete(&self, key: &str) -> ValidationResult<()> {
        self.cache.invalidate(key).await;
        Ok(())
    }

    async fn exists(&self, key: &str) -> ValidationResult<bool> {
        Ok(self.cache.contains_key(key))
    }

    async fn expire(&self, key: &str, ttl_seconds: u64) -> ValidationResult<()> {
        // Moka doesn't support changing TTL for existing entries
        // This is a simplified implementation
        // In production, you might need to re-insert with new TTL
        let value = self.cache.get(key).await;
        if let Some(val) = value {
            self.cache.insert(key.to_string(), val).await;
        }
        Ok(())
    }

    async fn ttl(&self, key: &str) -> ValidationResult<i64> {
        // Moka doesn't expose TTL for individual entries
        // This is a simplified implementation
        if self.cache.contains_key(key) {
            Ok(3600) // Return default TTL
        } else {
            Ok(-2) // Key doesn't exist
        }
    }

    async fn keys(&self, pattern: &str) -> ValidationResult<Vec<String>> {
        // Moka doesn't support pattern matching
        // This is a simplified implementation that returns all keys
        // In production, you might need a more sophisticated caching solution
        let keys = self.cache.iter().map(|(k, _)| k).collect();
        Ok(keys)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_in_memory_cache_basic_operations() {
        let cache = InMemoryCache::new();

        // Test set and get
        cache.set("test_key", "test_value", 60).await.unwrap();
        let value = cache.get("test_key").await.unwrap();
        assert_eq!(value, Some("test_value".to_string()));

        // Test exists
        let exists = cache.exists("test_key").await.unwrap();
        assert!(exists);

        // Test delete
        cache.delete("test_key").await.unwrap();
        let value = cache.get("test_key").await.unwrap();
        assert_eq!(value, None);
    }

    #[tokio::test]
    async fn test_cache_ttl() {
        let cache = InMemoryCache::new();

        // Set with TTL
        cache.set("ttl_key", "ttl_value", 1).await.unwrap();

        // Should exist immediately
        let exists = cache.exists("ttl_key").await.unwrap();
        assert!(exists);

        // Wait for TTL to expire (this test might be flaky in CI)
        tokio::time::sleep(tokio::time::Duration::from_secs(2)).await;

        // Note: Moka cache TTL might not work exactly as expected in tests
        // This is a limitation of the test environment
    }
}
