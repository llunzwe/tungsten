use crate::domain::models::*;
use crate::domain::ports::GsmaApiClient;
use crate::infrastructure::config::GsmaApiConfig;
use async_trait::async_trait;

pub struct GsmaApiClientImpl {
    config: GsmaApiConfig,
    client: reqwest::Client,
}

impl GsmaApiClientImpl {
    pub fn new(config: &GsmaApiConfig) -> Self {
        let client = reqwest::Client::builder()
            .timeout(std::time::Duration::from_secs(config.timeout_seconds))
            .build()
            .unwrap_or_default();

        Self {
            config: config.clone(),
            client,
        }
    }
}

#[async_trait]
impl GsmaApiClient for GsmaApiClientImpl {
    async fn get_tac_info(&self, tac: &str) -> ValidationResult<imei::TACInfo> {
        // TODO: Implement actual GSMA API call
        // For now, return mock data
        let tac_info = imei::TACInfo {
            tac: tac.to_string(),
            manufacturer: "Mock Manufacturer".to_string(),
            model: "Mock Model".to_string(),
            brand: "Mock Brand".to_string(),
            device_type: "smartphone".to_string(),
            specifications: std::collections::HashMap::new(),
            manufacturing_date: Some(chrono::Utc::now()),
            allocation_date: chrono::Utc::now(),
            status: imei::TACStatus::Active,
        };
        Ok(tac_info)
    }

    async fn is_imei_blacklisted(&self, imei: &str) -> ValidationResult<bool> {
        // TODO: Implement actual GSMA API call
        // For now, return mock data
        Ok(false)
    }

    async fn get_device_info(&self, imei: &str) -> ValidationResult<Option<imei::DeviceInfo>> {
        // TODO: Implement actual GSMA API call
        // For now, return mock data
        let device_info = imei::DeviceInfo {
            imei: imei.to_string(),
            tac: imei[..8].to_string(),
            manufacturer: "Mock Manufacturer".to_string(),
            model: "Mock Model".to_string(),
            brand: "Mock Brand".to_string(),
            device_type: "smartphone".to_string(),
            manufacturing_date: Some(chrono::Utc::now()),
            specifications: std::collections::HashMap::new(),
        };
        Ok(Some(device_info))
    }

    async fn report_suspect_imei(&self, imei: &str, reason: &str) -> ValidationResult<()> {
        // TODO: Implement actual GSMA API call
        // For now, just succeed
        Ok(())
    }
}
