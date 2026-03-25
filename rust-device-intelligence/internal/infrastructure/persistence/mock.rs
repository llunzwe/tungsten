use crate::domain::models::*;
use crate::domain::ports::*;
use async_trait::async_trait;
use std::collections::HashMap;
use std::sync::Arc;
use tokio::sync::RwLock;

pub struct MockImeiRepository {
    data: Arc<RwLock<HashMap<String, imei::ImeiValidationResult>>>,
}

impl MockImeiRepository {
    pub fn new() -> Self {
        Self {
            data: Arc::new(RwLock::new(HashMap::new())),
        }
    }
}

#[async_trait]
impl ImeiRepository for MockImeiRepository {
    async fn is_blacklisted(&self, imei: &str) -> ValidationResult<bool> {
        // Mock implementation - some IMEIs are considered blacklisted
        Ok(imei.ends_with("000"))
    }

    async fn save_history_entry(&self, _imei: &str, _entry: &imei::ImeiHistoryEntry) -> ValidationResult<()> {
        // Mock implementation - just succeed
        Ok(())
    }

    async fn get_history(&self, imei: &str, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<Vec<imei::ImeiHistoryEntry>> {
        // Mock implementation - return empty history
        Ok(Vec::new())
    }

    async fn get_device_info(&self, imei: &str) -> ValidationResult<Option<imei::DeviceInfo>> {
        // Mock implementation - return basic device info
        if imei.len() >= 15 {
            let info = imei::DeviceInfo {
                imei: imei.to_string(),
                tac: imei[..8].to_string(),
                manufacturer: "Mock Manufacturer".to_string(),
                model: "Mock Model".to_string(),
                brand: "Mock Brand".to_string(),
                device_type: "smartphone".to_string(),
                manufacturing_date: Some(chrono::Utc::now() - chrono::Duration::days(365)),
                specifications: HashMap::new(),
            };
            Ok(Some(info))
        } else {
            Ok(None)
        }
    }

    async fn save_device_info(&self, _imei: &str, _info: &imei::DeviceInfo) -> ValidationResult<()> {
        // Mock implementation - just succeed
        Ok(())
    }
}

pub struct MockFraudRepository {
    data: Arc<RwLock<HashMap<String, fraud::FraudScore>>>,
}

impl MockFraudRepository {
    pub fn new() -> Self {
        Self {
            data: Arc::new(RwLock::new(HashMap::new())),
        }
    }
}

#[async_trait]
impl FraudRepository for MockFraudRepository {
    async fn save_fraud_score(&self, score: &fraud::FraudScore) -> ValidationResult<String> {
        let id = uuid::Uuid::new_v4().to_string();
        let mut data = self.data.write().await;
        data.insert(id.clone(), score.clone());
        Ok(id)
    }

    async fn get_fraud_history(&self, entity_id: &str, entity_type: &str, limit: usize) -> ValidationResult<Vec<fraud::FraudScore>> {
        // Mock implementation - return empty history
        Ok(Vec::new())
    }

    async fn get_fraud_analytics(&self, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<fraud::FraudAnalytics> {
        // Mock implementation - return basic analytics
        let analytics = fraud::FraudAnalytics {
            summary: fraud::AnalyticsSummary {
                total_claims_analyzed: 100,
                fraudulent_claims_detected: 5,
                average_fraud_score: 0.15,
                prevention_effectiveness: 0.95,
                period_start: start_date,
                period_end: end_date,
            },
            trends: Vec::new(),
            patterns: Vec::new(),
            risk_distribution: HashMap::from([
                ("low".to_string(), 0.7),
                ("medium".to_string(), 0.2),
                ("high".to_string(), 0.08),
                ("critical".to_string(), 0.02),
            ]),
            generated_at: chrono::Utc::now(),
        };
        Ok(analytics)
    }

    async fn update_fraud_pattern(&self, _pattern: &fraud::FraudPattern) -> ValidationResult<()> {
        // Mock implementation - just succeed
        Ok(())
    }

    async fn get_active_fraud_patterns(&self) -> ValidationResult<Vec<fraud::FraudPattern>> {
        // Mock implementation - return empty patterns
        Ok(Vec::new())
    }
}

pub struct MockDeviceRepository {
    data: Arc<RwLock<HashMap<String, device::Device>>>,
}

impl MockDeviceRepository {
    pub fn new() -> Self {
        Self {
            data: Arc::new(RwLock::new(HashMap::new())),
        }
    }
}

#[async_trait]
impl DeviceRepository for MockDeviceRepository {
    async fn save_device(&self, device: &device::Device) -> ValidationResult<String> {
        let id = device.id.clone();
        let mut data = self.data.write().await;
        data.insert(id.clone(), device.clone());
        Ok(id)
    }

    async fn get_device(&self, device_id: &str) -> ValidationResult<Option<device::Device>> {
        let data = self.data.read().await;
        Ok(data.get(device_id).cloned())
    }

    async fn get_device_by_imei(&self, imei: &str) -> ValidationResult<Option<device::Device>> {
        let data = self.data.read().await;
        for device in data.values() {
            if device.imei == imei {
                return Ok(Some(device.clone()));
            }
        }
        Ok(None)
    }

    async fn update_device_risk_profile(&self, device_id: &str, profile: &device::DeviceRiskProfile) -> ValidationResult<()> {
        let mut data = self.data.write().await;
        if let Some(device) = data.get_mut(device_id) {
            device.risk_profile = profile.clone();
            device.last_updated = chrono::Utc::now();
        }
        Ok(())
    }

    async fn update_device_health(&self, device_id: &str, health: &device::DeviceHealthMetrics) -> ValidationResult<()> {
        let mut data = self.data.write().await;
        if let Some(device) = data.get_mut(device_id) {
            device.health_metrics = health.clone();
            device.last_updated = chrono::Utc::now();
        }
        Ok(())
    }

    async fn get_devices_by_risk_level(&self, risk_level: &str, limit: usize) -> ValidationResult<Vec<device::Device>> {
        let data = self.data.read().await;
        let mut result: Vec<device::Device> = data.values()
            .filter(|device| format!("{:?}", device.risk_profile.risk_level).to_lowercase() == risk_level.to_lowercase())
            .take(limit)
            .cloned()
            .collect();
        Ok(result)
    }

    async fn search_devices(&self, query: &str, limit: usize) -> ValidationResult<Vec<device::Device>> {
        let data = self.data.read().await;
        let mut result: Vec<device::Device> = data.values()
            .filter(|device|
                device.imei.contains(query) ||
                device.manufacturer.to_lowercase().contains(&query.to_lowercase()) ||
                device.model.to_lowercase().contains(&query.to_lowercase())
            )
            .take(limit)
            .cloned()
            .collect();
        Ok(result)
    }
}
