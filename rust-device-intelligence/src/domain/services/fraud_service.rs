use crate::domain::models::{fraud::*, ValidationResult};
use crate::domain::ports::{FraudRepository, MlServiceClient};
use async_trait::async_trait;
use std::sync::Arc;

#[async_trait]
pub trait FraudServiceTrait: Send + Sync {
    async fn calculate_fraud_score(&self, request: &FraudScoringRequest) -> ValidationResult<FraudScore>;
    async fn analyze_claim(&self, claim_data: &serde_json::Value) -> ValidationResult<ClaimAnalysis>;
    async fn get_fraud_analytics(&self, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<FraudAnalytics>;
}

pub struct FraudService {
    repository: Arc<crate::domain::ports::RepositoryImpl>,
    ml_client: Option<Arc<dyn MlServiceClient>>,
    cache: Arc<crate::domain::ports::CacheImpl>,
}

impl FraudService {
    pub fn new(
        repository: Arc<dyn FraudRepository>,
        ml_client: Option<Arc<dyn MlServiceClient>>,
        cache: Arc<dyn crate::domain::ports::Cache>,
    ) -> Self {
        Self {
            repository,
            ml_client,
            cache,
        }
    }
}

#[async_trait]
impl FraudServiceTrait for FraudService {
    async fn calculate_fraud_score(&self, request: &FraudScoringRequest) -> ValidationResult<FraudScore> {
        let mut score = FraudScore::new();
        score.calculate(request).await?;
        score.model_version = "v1.0".to_string();

        // Save to repository
        let _ = self.repository.save_fraud_score(&score).await?;

        Ok(score)
    }

    async fn analyze_claim(&self, claim_data: &serde_json::Value) -> ValidationResult<ClaimAnalysis> {
        // TODO: Implement comprehensive claim analysis
        // For now, return basic analysis
        let analysis = ClaimAnalysis {
            claim_id: "mock_claim_id".to_string(),
            fraud_probability: 0.1,
            classification: FraudClassification::Legitimate,
            anomaly_scores: std::collections::HashMap::new(),
            indicators: Vec::new(),
            investigation_recommendation: "Standard processing".to_string(),
            analysis_details: std::collections::HashMap::new(),
            analyzed_at: chrono::Utc::now(),
        };

        Ok(analysis)
    }

    async fn get_fraud_analytics(&self, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<FraudAnalytics> {
        self.repository.get_fraud_analytics(start_date, end_date).await
    }
}
