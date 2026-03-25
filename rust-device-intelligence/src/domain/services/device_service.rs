use crate::domain::models::{device::*, ValidationResult};
use crate::domain::ports::DeviceRepository;
use crate::domain::services::{ImeiServiceTrait, FraudServiceTrait};
use async_trait::async_trait;
use std::sync::Arc;

#[async_trait]
pub trait DeviceServiceTrait: Send + Sync {
    async fn analyze_device(&self, device_data: &serde_json::Value) -> ValidationResult<DeviceAnalysis>;
    async fn get_risk_profile(&self, device_id: &str, imei: &str) -> ValidationResult<DeviceRiskProfile>;
    async fn update_intelligence(&self, update_data: &serde_json::Value) -> ValidationResult<()>;
}

pub struct DeviceService {
    repository: Arc<dyn DeviceRepository>,
    imei_service: Option<Arc<dyn ImeiServiceTrait>>,
    fraud_service: Option<Arc<dyn FraudServiceTrait>>,
    cache: Arc<dyn crate::domain::ports::Cache>,
}

impl DeviceService {
    pub fn new(
        repository: Arc<dyn DeviceRepository>,
        imei_service: Option<Arc<dyn ImeiServiceTrait>>,
        fraud_service: Option<Arc<dyn FraudServiceTrait>>,
        cache: Arc<dyn crate::domain::ports::Cache>,
    ) -> Self {
        Self {
            repository,
            imei_service,
            fraud_service,
            cache,
        }
    }
}

#[async_trait]
impl DeviceServiceTrait for DeviceService {
    async fn analyze_device(&self, device_data: &serde_json::Value) -> ValidationResult<DeviceAnalysis> {
        // Extract device information from JSON
        let device_id = device_data.get("device_id")
            .and_then(|v| v.as_str())
            .unwrap_or("unknown")
            .to_string();

        let imei = device_data.get("imei")
            .and_then(|v| v.as_str())
            .unwrap_or("")
            .to_string();

        // Create device instance
        let mut device = Device::new(device_id, imei);

        // Get device from repository or create new
        if let Ok(Some(existing_device)) = self.repository.get_device(&device.id).await {
            device = existing_device;
        }

        // Perform analysis
        let analysis = device.analyze()?;

        // Save updated device
        let _ = self.repository.save_device(&analysis.device).await?;

        Ok(analysis)
    }

    async fn get_risk_profile(&self, device_id: &str, imei: &str) -> ValidationResult<DeviceRiskProfile> {
        // Try to get device from repository
        if let Ok(Some(device)) = self.repository.get_device(device_id).await {
            return Ok(device.risk_profile);
        }

        // If not found, create default risk profile
        Ok(DeviceRiskProfile::default())
    }

    async fn update_intelligence(&self, update_data: &serde_json::Value) -> ValidationResult<()> {
        let device_id = update_data.get("device_id")
            .and_then(|v| v.as_str())
            .ok_or_else(|| crate::domain::models::ValidationError::new(
                "MISSING_DEVICE_ID",
                "device_id is required for intelligence update"
            ))?;

        // Get existing device
        let mut device = self.repository.get_device(device_id).await?
            .ok_or_else(|| crate::domain::models::ValidationError::new(
                "DEVICE_NOT_FOUND",
                format!("Device {} not found", device_id)
            ))?;

        // Update intelligence data (this would be more sophisticated in production)
        device.last_updated = chrono::Utc::now();

        // Save updated device
        self.repository.save_device(&device).await?;

        Ok(())
    }
}
