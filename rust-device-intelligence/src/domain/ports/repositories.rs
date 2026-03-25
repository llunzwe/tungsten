use crate::domain::models::*;
use async_trait::async_trait;

#[async_trait]
pub trait ImeiRepository: Send + Sync {
    async fn is_blacklisted(&self, imei: &str) -> ValidationResult<bool>;
    async fn save_history_entry(&self, imei: &str, entry: &imei::ImeiHistoryEntry) -> ValidationResult<()>;
    async fn get_history(&self, imei: &str, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<Vec<imei::ImeiHistoryEntry>>;
    async fn get_device_info(&self, imei: &str) -> ValidationResult<Option<imei::DeviceInfo>>;
    async fn save_device_info(&self, imei: &str, info: &imei::DeviceInfo) -> ValidationResult<()>;
}

#[async_trait]
pub trait FraudRepository: Send + Sync {
    async fn save_fraud_score(&self, score: &fraud::FraudScore) -> ValidationResult<String>;
    async fn get_fraud_history(&self, entity_id: &str, entity_type: &str, limit: usize) -> ValidationResult<Vec<fraud::FraudScore>>;
    async fn get_fraud_analytics(&self, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<fraud::FraudAnalytics>;
    async fn update_fraud_pattern(&self, pattern: &fraud::FraudPattern) -> ValidationResult<()>;
    async fn get_active_fraud_patterns(&self) -> ValidationResult<Vec<fraud::FraudPattern>>;
}

#[async_trait]
pub trait DeviceRepository: Send + Sync {
    async fn save_device(&self, device: &device::Device) -> ValidationResult<String>;
    async fn get_device(&self, device_id: &str) -> ValidationResult<Option<device::Device>>;
    async fn get_device_by_imei(&self, imei: &str) -> ValidationResult<Option<device::Device>>;
    async fn update_device_risk_profile(&self, device_id: &str, profile: &device::DeviceRiskProfile) -> ValidationResult<()>;
    async fn update_device_health(&self, device_id: &str, health: &device::DeviceHealthMetrics) -> ValidationResult<()>;
    async fn get_devices_by_risk_level(&self, risk_level: &str, limit: usize) -> ValidationResult<Vec<device::Device>>;
    async fn search_devices(&self, query: &str, limit: usize) -> ValidationResult<Vec<device::Device>>;
}

#[derive(Clone)]
pub enum RepositoryImpl {
    Postgres {
        imei: crate::infrastructure::persistence::postgres::PostgresImeiRepository,
        fraud: crate::infrastructure::persistence::postgres::PostgresFraudRepository,
        device: crate::infrastructure::persistence::postgres::PostgresDeviceRepository,
    },
    Mock {
        imei: crate::infrastructure::persistence::mock::MockImeiRepository,
        fraud: crate::infrastructure::persistence::mock::MockFraudRepository,
        device: crate::infrastructure::persistence::mock::MockDeviceRepository,
    },
}

#[async_trait]
impl ImeiRepository for RepositoryImpl {
    async fn is_blacklisted(&self, imei: &str) -> ValidationResult<bool> {
        match self {
            RepositoryImpl::Postgres { imei: repo, .. } => repo.is_blacklisted(imei).await,
            RepositoryImpl::Mock { imei: repo, .. } => repo.is_blacklisted(imei).await,
        }
    }

    async fn save_history_entry(&self, imei: &str, entry: &imei::ImeiHistoryEntry) -> ValidationResult<()> {
        match self {
            RepositoryImpl::Postgres { imei: repo, .. } => repo.save_history_entry(imei, entry).await,
            RepositoryImpl::Mock { imei: repo, .. } => repo.save_history_entry(imei, entry).await,
        }
    }

    async fn get_history(&self, imei: &str, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<Vec<imei::ImeiHistoryEntry>> {
        match self {
            RepositoryImpl::Postgres { imei: repo, .. } => repo.get_history(imei, start_date, end_date).await,
            RepositoryImpl::Mock { imei: repo, .. } => repo.get_history(imei, start_date, end_date).await,
        }
    }

    async fn get_device_info(&self, imei: &str) -> ValidationResult<Option<imei::DeviceInfo>> {
        match self {
            RepositoryImpl::Postgres { imei: repo, .. } => repo.get_device_info(imei).await,
            RepositoryImpl::Mock { imei: repo, .. } => repo.get_device_info(imei).await,
        }
    }

    async fn save_device_info(&self, imei: &str, info: &imei::DeviceInfo) -> ValidationResult<()> {
        match self {
            RepositoryImpl::Postgres { imei: repo, .. } => repo.save_device_info(imei, info).await,
            RepositoryImpl::Mock { imei: repo, .. } => repo.save_device_info(imei, info).await,
        }
    }
}

#[async_trait]
impl FraudRepository for RepositoryImpl {
    async fn save_fraud_score(&self, score: &fraud::FraudScore) -> ValidationResult<String> {
        match self {
            RepositoryImpl::Postgres { fraud: repo, .. } => repo.save_fraud_score(score).await,
            RepositoryImpl::Mock { fraud: repo, .. } => repo.save_fraud_score(score).await,
        }
    }

    async fn get_fraud_history(&self, entity_id: &str, entity_type: &str, limit: usize) -> ValidationResult<Vec<fraud::FraudScore>> {
        match self {
            RepositoryImpl::Postgres { fraud: repo, .. } => repo.get_fraud_history(entity_id, entity_type, limit).await,
            RepositoryImpl::Mock { fraud: repo, .. } => repo.get_fraud_history(entity_id, entity_type, limit).await,
        }
    }

    async fn get_fraud_analytics(&self, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<fraud::FraudAnalytics> {
        match self {
            RepositoryImpl::Postgres { fraud: repo, .. } => repo.get_fraud_analytics(start_date, end_date).await,
            RepositoryImpl::Mock { fraud: repo, .. } => repo.get_fraud_analytics(start_date, end_date).await,
        }
    }

    async fn update_fraud_pattern(&self, pattern: &fraud::FraudPattern) -> ValidationResult<()> {
        match self {
            RepositoryImpl::Postgres { fraud: repo, .. } => repo.update_fraud_pattern(pattern).await,
            RepositoryImpl::Mock { fraud: repo, .. } => repo.update_fraud_pattern(pattern).await,
        }
    }

    async fn get_active_fraud_patterns(&self) -> ValidationResult<Vec<fraud::FraudPattern>> {
        match self {
            RepositoryImpl::Postgres { fraud: repo, .. } => repo.get_active_fraud_patterns().await,
            RepositoryImpl::Mock { fraud: repo, .. } => repo.get_active_fraud_patterns().await,
        }
    }
}

#[async_trait]
impl DeviceRepository for RepositoryImpl {
    async fn save_device(&self, device: &device::Device) -> ValidationResult<String> {
        match self {
            RepositoryImpl::Postgres { device: repo, .. } => repo.save_device(device).await,
            RepositoryImpl::Mock { device: repo, .. } => repo.save_device(device).await,
        }
    }

    async fn get_device(&self, device_id: &str) -> ValidationResult<Option<device::Device>> {
        match self {
            RepositoryImpl::Postgres { device: repo, .. } => repo.get_device(device_id).await,
            RepositoryImpl::Mock { device: repo, .. } => repo.get_device(device_id).await,
        }
    }

    async fn get_device_by_imei(&self, imei: &str) -> ValidationResult<Option<device::Device>> {
        match self {
            RepositoryImpl::Postgres { device: repo, .. } => repo.get_device_by_imei(imei).await,
            RepositoryImpl::Mock { device: repo, .. } => repo.get_device_by_imei(imei).await,
        }
    }

    async fn update_device_risk_profile(&self, device_id: &str, profile: &device::DeviceRiskProfile) -> ValidationResult<()> {
        match self {
            RepositoryImpl::Postgres { device: repo, .. } => repo.update_device_risk_profile(device_id, profile).await,
            RepositoryImpl::Mock { device: repo, .. } => repo.update_device_risk_profile(device_id, profile).await,
        }
    }

    async fn update_device_health(&self, device_id: &str, health: &device::DeviceHealthMetrics) -> ValidationResult<()> {
        match self {
            RepositoryImpl::Postgres { device: repo, .. } => repo.update_device_health(device_id, health).await,
            RepositoryImpl::Mock { device: repo, .. } => repo.update_device_health(device_id, health).await,
        }
    }

    async fn get_devices_by_risk_level(&self, risk_level: &str, limit: usize) -> ValidationResult<Vec<device::Device>> {
        match self {
            RepositoryImpl::Postgres { device: repo, .. } => repo.get_devices_by_risk_level(risk_level, limit).await,
            RepositoryImpl::Mock { device: repo, .. } => repo.get_devices_by_risk_level(risk_level, limit).await,
        }
    }

    async fn search_devices(&self, query: &str, limit: usize) -> ValidationResult<Vec<device::Device>> {
        match self {
            RepositoryImpl::Postgres { device: repo, .. } => repo.search_devices(query, limit).await,
            RepositoryImpl::Mock { device: repo, .. } => repo.search_devices(query, limit).await,
        }
    }
}

#[async_trait]
pub trait RiskRepository: Send + Sync {
    async fn save_risk_assessment(&self, assessment: &risk::RiskAssessment) -> ValidationResult<String>;
    async fn get_risk_assessment(&self, entity_id: &str, entity_type: &str) -> ValidationResult<Option<risk::RiskAssessment>>;
    async fn get_risk_trends(&self, entity_id: &str, days: i64) -> ValidationResult<Vec<risk::RiskTrend>>;
    async fn get_high_risk_entities(&self, threshold: f64, limit: usize) -> ValidationResult<Vec<risk::RiskAssessment>>;
    async fn update_risk_thresholds(&self, thresholds: &[risk::RiskThreshold]) -> ValidationResult<()>;
}

#[cfg(test)]
pub mod tests {
    use super::*;
    use mockall::mock;

    mock! {
        pub ImeiRepositoryImpl {}
        #[async_trait]
        impl ImeiRepository for ImeiRepositoryImpl {
            async fn is_blacklisted(&self, imei: &str) -> ValidationResult<bool>;
            async fn save_history_entry(&self, imei: &str, entry: &crate::domain::models::imei::ImeiHistoryEntry) -> ValidationResult<()>;
            async fn get_history(&self, imei: &str, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<Vec<crate::domain::models::imei::ImeiHistoryEntry>>;
            async fn get_device_info(&self, imei: &str) -> ValidationResult<Option<crate::domain::models::imei::DeviceInfo>>;
            async fn save_device_info(&self, imei: &str, info: &crate::domain::models::imei::DeviceInfo) -> ValidationResult<()>;
        }
    }

    mock! {
        pub FraudRepositoryImpl {}
        #[async_trait]
        impl FraudRepository for FraudRepositoryImpl {
            async fn save_fraud_score(&self, score: &crate::domain::models::fraud::FraudScore) -> ValidationResult<String>;
            async fn get_fraud_history(&self, entity_id: &str, entity_type: &str, limit: usize) -> ValidationResult<Vec<crate::domain::models::fraud::FraudScore>>;
            async fn get_fraud_analytics(&self, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<crate::domain::models::fraud::FraudAnalytics>;
            async fn update_fraud_pattern(&self, pattern: &crate::domain::models::fraud::FraudPattern) -> ValidationResult<()>;
            async fn get_active_fraud_patterns(&self) -> ValidationResult<Vec<crate::domain::models::fraud::FraudPattern>>;
        }
    }
}
