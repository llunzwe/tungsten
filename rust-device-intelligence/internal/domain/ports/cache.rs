use async_trait::async_trait;
use crate::domain::models::ValidationResult;

#[async_trait]
pub trait Cache: Send + Sync {
    async fn get(&self, key: &str) -> ValidationResult<Option<String>>;
    async fn set(&self, key: &str, value: &str, ttl_seconds: u64) -> ValidationResult<()>;
    async fn delete(&self, key: &str) -> ValidationResult<()>;
    async fn exists(&self, key: &str) -> ValidationResult<bool>;
    async fn expire(&self, key: &str, ttl_seconds: u64) -> ValidationResult<()>;
    async fn ttl(&self, key: &str) -> ValidationResult<i64>;
    async fn keys(&self, pattern: &str) -> ValidationResult<Vec<String>>;
}

#[cfg(test)]
pub mod tests {
    use super::*;
    use mockall::mock;

    mock! {
        pub CacheImpl {}
        #[async_trait]
        impl Cache for CacheImpl {
            async fn get(&self, key: &str) -> ValidationResult<Option<String>>;
            async fn set(&self, key: &str, value: &str, ttl_seconds: u64) -> ValidationResult<()>;
            async fn delete(&self, key: &str) -> ValidationResult<()>;
            async fn exists(&self, key: &str) -> ValidationResult<bool>;
            async fn expire(&self, key: &str, ttl_seconds: u64) -> ValidationResult<()>;
            async fn ttl(&self, key: &str) -> ValidationResult<i64>;
            async fn keys(&self, pattern: &str) -> ValidationResult<Vec<String>>;
        }
    }
}
