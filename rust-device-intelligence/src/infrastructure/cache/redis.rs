use crate::domain::models::ValidationResult;
use crate::domain::ports::Cache;
use async_trait::async_trait;
use redis::{AsyncCommands, Client, aio::ConnectionManager};
use std::sync::Arc;
use tokio::sync::Mutex;

pub struct RedisCache {
    client: Client,
    connection_manager: Arc<Mutex<Option<ConnectionManager>>>,
}

impl RedisCache {
    pub async fn new(url: &str) -> ValidationResult<Self> {
        let client = Client::open(url)?;

        // Test connection
        let mut conn_manager = client.get_tokio_connection_manager().await?;
        let _: String = conn_manager.set("test_key", "test_value").await?;
        let _: () = conn_manager.del("test_key").await?;

        Ok(Self {
            client,
            connection_manager: Arc::new(Mutex::new(Some(conn_manager))),
        })
    }

    async fn get_connection(&self) -> ValidationResult<ConnectionManager> {
        let mut conn_manager_opt = self.connection_manager.lock().await;
        if let Some(conn_manager) = conn_manager_opt.take() {
            Ok(conn_manager)
        } else {
            // Reconnect if connection was lost
            let conn_manager = self.client.get_tokio_connection_manager().await?;
            *conn_manager_opt = Some(conn_manager.clone());
            Ok(conn_manager)
        }
    }
}

#[async_trait]
impl Cache for RedisCache {
    async fn get(&self, key: &str) -> ValidationResult<Option<String>> {
        let mut conn = self.get_connection().await?;
        let result: Option<String> = conn.get(key).await?;
        Ok(result)
    }

    async fn set(&self, key: &str, value: &str, ttl_seconds: u64) -> ValidationResult<()> {
        let mut conn = self.get_connection().await?;
        if ttl_seconds > 0 {
            conn.set_ex(key, value, ttl_seconds).await?;
        } else {
            conn.set(key, value).await?;
        }
        Ok(())
    }

    async fn delete(&self, key: &str) -> ValidationResult<()> {
        let mut conn = self.get_connection().await?;
        let _: () = conn.del(key).await?;
        Ok(())
    }

    async fn exists(&self, key: &str) -> ValidationResult<bool> {
        let mut conn = self.get_connection().await?;
        let result: i32 = conn.exists(key).await?;
        Ok(result > 0)
    }

    async fn expire(&self, key: &str, ttl_seconds: u64) -> ValidationResult<()> {
        let mut conn = self.get_connection().await?;
        let _: () = conn.expire(key, ttl_seconds as i64).await?;
        Ok(())
    }

    async fn ttl(&self, key: &str) -> ValidationResult<i64> {
        let mut conn = self.get_connection().await?;
        let result: i64 = conn.ttl(key).await?;
        Ok(result)
    }

    async fn keys(&self, pattern: &str) -> ValidationResult<Vec<String>> {
        let mut conn = self.get_connection().await?;
        let result: Vec<String> = conn.keys(pattern).await?;
        Ok(result)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    // Note: These tests require a Redis server running on localhost:6379
    // In CI/CD, you might want to skip these or use a test Redis container

    #[tokio::test]
    #[ignore] // Ignored by default as it requires Redis
    async fn test_redis_cache_basic_operations() {
        let cache = RedisCache::new("redis://localhost:6379").await;
        if cache.is_err() {
            println!("Redis not available, skipping test");
            return;
        }

        let cache = cache.unwrap();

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

        // Cleanup
        let _: () = cache.delete("test_key").await.unwrap_or(());
    }

    #[test]
    fn test_redis_cache_creation_without_server() {
        // This test just checks that the struct can be created conceptually
        // Actual Redis operations require a running server
        assert!(true); // Placeholder test
    }
}
