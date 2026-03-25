use crate::domain::models::{imei::*, ValidationResult};
use crate::domain::ports::{ImeiRepository, GsmaApiClient};
use async_trait::async_trait;
use std::sync::Arc;

#[async_trait]
pub trait ImeiServiceTrait: Send + Sync {
    async fn validate_imei(&self, imei: &str, context: &str) -> ValidationResult<ImeiValidationResult>;
    async fn batch_validate_imeis(&self, imeis: Vec<String>, context: &str) -> ValidationResult<Vec<ImeiValidationResult>>;
    async fn get_imei_history(&self, imei: &str, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<Vec<ImeiHistoryEntry>>;
    async fn is_imei_blacklisted(&self, imei: &str) -> ValidationResult<bool>;
    async fn get_device_info(&self, imei: &str) -> ValidationResult<Option<DeviceInfo>>;
}

pub struct ImeiService {
    repository: Arc<crate::domain::ports::RepositoryImpl>,
    gsma_client: Option<Arc<dyn GsmaApiClient>>,
    cache: Arc<crate::domain::ports::CacheImpl>,
}

impl ImeiService {
    pub fn new(
        repository: Arc<crate::domain::ports::RepositoryImpl>,
        gsma_client: Option<Arc<dyn GsmaApiClient>>,
        cache: Arc<crate::domain::ports::CacheImpl>,
    ) -> Self {
        Self {
            repository,
            gsma_client,
            cache,
        }
    }

    async fn get_cached_result(&self, cache_key: &str) -> Option<ImeiValidationResult> {
        if let Ok(Some(cached)) = self.cache.get(cache_key).await {
            if let Ok(result) = serde_json::from_str(&cached) {
                return Some(result);
            }
        }
        None
    }

    async fn cache_result(&self, cache_key: &str, result: &ImeiValidationResult, ttl_seconds: u64) {
        if let Ok(json) = serde_json::to_string(result) {
            let _ = self.cache.set(cache_key, &json, ttl_seconds).await;
        }
    }

    async fn enrich_with_gsma_data(&self, imei: &mut IMEI) -> ValidationResult<()> {
        if let Some(client) = &self.gsma_client {
            if let Some(tac) = imei.tac.clone() {
                if let Ok(gsma_info) = client.get_tac_info(&tac).await {
                    imei.manufacturer = Some(gsma_info.manufacturer);
                    imei.model = Some(gsma_info.model);
                    imei.brand = Some(gsma_info.brand);
                    imei.device_type = gsma_info.device_type;
                    imei.specifications.extend(gsma_info.specifications);
                    imei.manufacturing_date = gsma_info.manufacturing_date;
                }
            }
        }
        Ok(())
    }

    async fn check_blacklist(&self, imei: &str) -> ValidationResult<bool> {
        // Check local repository first
        if let Ok(is_blacklisted) = self.repository.is_blacklisted(imei).await {
            if is_blacklisted {
                return Ok(true);
            }
        }

        // Check external sources if available
        if let Some(client) = &self.gsma_client {
            if let Ok(is_blacklisted) = client.is_imei_blacklisted(imei).await {
                return Ok(is_blacklisted);
            }
        }

        Ok(false)
    }

    async fn create_history_entry(&self, imei: &str, event_type: &str, description: &str, metadata: std::collections::HashMap<String, String>) -> ValidationResult<()> {
        let entry = ImeiHistoryEntry {
            event_type: event_type.to_string(),
            timestamp: chrono::Utc::now(),
            description: description.to_string(),
            metadata,
        };

        self.repository.save_history_entry(imei, &entry).await
    }
}

#[async_trait]
impl ImeiServiceTrait for ImeiService {
    async fn validate_imei(&self, imei_value: &str, context: &str) -> ValidationResult<ImeiValidationResult> {
        let cache_key = format!("imei_validation:{}", imei_value);

        // Check cache first
        if let Some(cached_result) = self.get_cached_result(&cache_key).await {
            return Ok(cached_result);
        }

        // Create IMEI instance
        let mut imei = IMEI::new(imei_value.to_string());

        // Extract TAC
        if imei_value.len() >= 8 {
            imei.tac = Some(imei_value[..8].to_string());
        }

        // Basic validation
        let validation_result = imei.validate()?;

        // Enrich with GSMA data if available
        self.enrich_with_gsma_data(&mut imei).await?;

        // Check blacklist status
        let is_blacklisted = self.check_blacklist(imei_value).await?;
        if is_blacklisted {
            imei.update_validation_status(ValidationStatus::Blacklisted);
        }

        // Create final result
        let mut final_result = validation_result;
        final_result.imei = imei;

        // Add blacklist warning if applicable
        if is_blacklisted {
            final_result.warnings.push("IMEI is blacklisted".to_string());
            final_result.risk_factors.push("IMEI blacklisted".to_string());
            final_result.risk_score = (final_result.risk_score + 1.0).min(1.0);
        }

        // Create history entry
        let metadata = std::collections::HashMap::from([
            ("context".to_string(), context.to_string()),
            ("is_valid".to_string(), final_result.is_valid.to_string()),
            ("risk_score".to_string(), final_result.risk_score.to_string()),
        ]);

        let _ = self.create_history_entry(imei_value, "VALIDATION", &format!("IMEI validation in context: {}", context), metadata).await;

        // Cache result
        self.cache_result(&cache_key, &final_result, 3600).await; // Cache for 1 hour

        Ok(final_result)
    }

    async fn batch_validate_imeis(&self, imeis: Vec<String>, context: &str) -> ValidationResult<Vec<ImeiValidationResult>> {
        let mut results = Vec::new();

        // Process in parallel with concurrency limit
        use futures::stream::{self, StreamExt};

        let stream = stream::iter(imeis)
            .map(|imei| async move {
                self.validate_imei(&imei, context).await
            })
            .buffer_unordered(10); // Limit concurrency to 10

        let results_futures: Vec<_> = stream.collect().await;

        for result in results_futures {
            results.push(result?);
        }

        Ok(results)
    }

    async fn get_imei_history(&self, imei: &str, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<Vec<ImeiHistoryEntry>> {
        self.repository.get_history(imei, start_date, end_date).await
    }

    async fn is_imei_blacklisted(&self, imei: &str) -> ValidationResult<bool> {
        self.check_blacklist(imei).await
    }

    async fn get_device_info(&self, imei: &str) -> ValidationResult<Option<DeviceInfo>> {
        let cache_key = format!("device_info:{}", imei);

        // Check cache first
        if let Some(cached) = self.cache.get(&cache_key).await? {
            if let Ok(device_info) = serde_json::from_str(&cached) {
                return Ok(Some(device_info));
            }
        }

        // Try GSMA API first
        if let Some(client) = &self.gsma_client {
            if let Ok(Some(info)) = client.get_device_info(imei).await {
                // Cache result
                if let Ok(json) = serde_json::to_string(&info) {
                    let _ = self.cache.set(&cache_key, &json, 86400).await; // Cache for 24 hours
                }
                return Ok(Some(info));
            }
        }

        // Fallback to repository
        if let Ok(Some(info)) = self.repository.get_device_info(imei).await {
            // Cache result
            if let Ok(json) = serde_json::to_string(&info) {
                let _ = self.cache.set(&cache_key, &json, 3600).await; // Cache for 1 hour
            }
            Ok(Some(info))
        } else {
            Ok(None)
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::domain::ports::{MockImeiRepository, MockCache};
    use mockall::predicate::*;

    #[tokio::test]
    async fn test_imei_validation() {
        let mut mock_repo = MockImeiRepository::new();
        let mut mock_cache = MockCache::new();

        // Setup mocks
        mock_repo.expect_is_blacklisted()
            .returning(|_| Ok(false));
        mock_cache.expect_get()
            .returning(|_| Ok(None));
        mock_cache.expect_set()
            .returning(|_, _, _| Ok(()));

        let service = ImeiService::new(
            Arc::new(mock_repo),
            None, // No GSMA client
            Arc::new(mock_cache),
        );

        let result = service.validate_imei("490154203237518", "test").await.unwrap();
        assert!(result.is_valid);
        assert!(result.validation_errors.is_empty());
    }

    #[tokio::test]
    async fn test_blacklisted_imei() {
        let mut mock_repo = MockImeiRepository::new();
        let mut mock_cache = MockCache::new();

        // Setup mocks
        mock_repo.expect_is_blacklisted()
            .returning(|_| Ok(true));
        mock_cache.expect_get()
            .returning(|_| Ok(None));
        mock_cache.expect_set()
            .returning(|_, _, _| Ok(()));

        let service = ImeiService::new(
            Arc::new(mock_repo),
            None,
            Arc::new(mock_cache),
        );

        let result = service.validate_imei("123456789012345", "test").await.unwrap();
        assert!(!result.warnings.is_empty());
    }
}
