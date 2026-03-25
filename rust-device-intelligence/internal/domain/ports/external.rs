use crate::domain::models::*;
use async_trait::async_trait;

#[async_trait]
pub trait GsmaApiClient: Send + Sync {
    async fn get_tac_info(&self, tac: &str) -> ValidationResult<imei::TACInfo>;
    async fn is_imei_blacklisted(&self, imei: &str) -> ValidationResult<bool>;
    async fn get_device_info(&self, imei: &str) -> ValidationResult<Option<imei::DeviceInfo>>;
    async fn report_suspect_imei(&self, imei: &str, reason: &str) -> ValidationResult<()>;
}

#[async_trait]
pub trait MlServiceClient: Send + Sync {
    async fn predict_fraud_score(&self, features: serde_json::Value) -> ValidationResult<f64>;
    async fn classify_risk(&self, data: serde_json::Value) -> ValidationResult<String>;
    async fn get_model_info(&self) -> ValidationResult<serde_json::Value>;
    async fn retrain_model(&self, training_data: serde_json::Value) -> ValidationResult<String>;
}

#[async_trait]
pub trait NotificationClient: Send + Sync {
    async fn send_alert(&self, alert_type: &str, message: &str, metadata: std::collections::HashMap<String, String>) -> ValidationResult<String>;
    async fn send_email(&self, to: &str, subject: &str, body: &str) -> ValidationResult<String>;
    async fn send_sms(&self, to: &str, message: &str) -> ValidationResult<String>;
}

#[async_trait]
pub trait AuditLogger: Send + Sync {
    async fn log_event(&self, event_type: &str, entity_id: &str, entity_type: &str, details: serde_json::Value, user_id: Option<&str>) -> ValidationResult<String>;
    async fn log_security_event(&self, event_type: &str, severity: &str, details: serde_json::Value, source_ip: Option<&str>) -> ValidationResult<String>;
    async fn get_audit_trail(&self, entity_id: &str, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<Vec<serde_json::Value>>;
}

#[cfg(test)]
pub mod tests {
    use super::*;
    use mockall::mock;

    mock! {
        pub GsmaApiClientImpl {}
        #[async_trait]
        impl GsmaApiClient for GsmaApiClientImpl {
            async fn get_tac_info(&self, tac: &str) -> ValidationResult<crate::domain::models::imei::TACInfo>;
            async fn is_imei_blacklisted(&self, imei: &str) -> ValidationResult<bool>;
            async fn get_device_info(&self, imei: &str) -> ValidationResult<Option<crate::domain::models::imei::DeviceInfo>>;
            async fn report_suspect_imei(&self, imei: &str, reason: &str) -> ValidationResult<()>;
        }
    }

    mock! {
        pub MlServiceClientImpl {}
        #[async_trait]
        impl MlServiceClient for MlServiceClientImpl {
            async fn predict_fraud_score(&self, features: serde_json::Value) -> ValidationResult<f64>;
            async fn classify_risk(&self, data: serde_json::Value) -> ValidationResult<String>;
            async fn get_model_info(&self) -> ValidationResult<serde_json::Value>;
            async fn retrain_model(&self, training_data: serde_json::Value) -> ValidationResult<String>;
        }
    }
}
