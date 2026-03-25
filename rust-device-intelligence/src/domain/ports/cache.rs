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

#[derive(Clone)]
pub enum CacheImpl {
    Memory(crate::infrastructure::cache::memory::InMemoryCache),
    Redis(crate::infrastructure::cache::redis::RedisCache),
}

#[async_trait]
impl Cache for CacheImpl {
    async fn get(&self, key: &str) -> ValidationResult<Option<String>> {
        match self {
            CacheImpl::Memory(cache) => cache.get(key).await,
            CacheImpl::Redis(cache) => cache.get(key).await,
        }
    }

    async fn set(&self, key: &str, value: &str, ttl_seconds: u64) -> ValidationResult<()> {
        match self {
            CacheImpl::Memory(cache) => cache.set(key, value, ttl_seconds).await,
            CacheImpl::Redis(cache) => cache.set(key, value, ttl_seconds).await,
        }
    }

    async fn delete(&self, key: &str) -> ValidationResult<()> {
        match self {
            CacheImpl::Memory(cache) => cache.delete(key).await,
            CacheImpl::Redis(cache) => cache.delete(key).await,
        }
    }

    async fn exists(&self, key: &str) -> ValidationResult<bool> {
        match self {
            CacheImpl::Memory(cache) => cache.exists(key).await,
            CacheImpl::Redis(cache) => cache.exists(key).await,
        }
    }

    async fn expire(&self, key: &str, ttl_seconds: u64) -> ValidationResult<()> {
        match self {
            CacheImpl::Memory(cache) => cache.expire(key, ttl_seconds).await,
            CacheImpl::Redis(cache) => cache.expire(key, ttl_seconds).await,
        }
    }

    async fn ttl(&self, key: &str) -> ValidationResult<i64> {
        match self {
            CacheImpl::Memory(cache) => cache.ttl(key).await,
            CacheImpl::Redis(cache) => cache.ttl(key).await,
        }
    }

    async fn keys(&self, pattern: &str) -> ValidationResult<Vec<String>> {
        match self {
            CacheImpl::Memory(cache) => cache.keys(pattern).await,
            CacheImpl::Redis(cache) => cache.keys(pattern).await,
        }
    }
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
