use crate::domain::models::ValidationResult;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Device {
    pub id: String,
    pub imei: String,
    pub manufacturer: String,
    pub model: String,
    pub brand: String,
    pub device_type: String,
    pub specifications: HashMap<String, String>,
    pub manufacturing_date: Option<chrono::DateTime<chrono::Utc>>,
    pub purchase_date: Option<chrono::DateTime<chrono::Utc>>,
    pub warranty_expiry: Option<chrono::DateTime<chrono::Utc>>,
    pub status: DeviceStatus,
    pub risk_profile: DeviceRiskProfile,
    pub health_metrics: DeviceHealthMetrics,
    pub last_updated: chrono::DateTime<chrono::Utc>,
    pub metadata: HashMap<String, String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum DeviceStatus {
    Active,
    Inactive,
    Lost,
    Stolen,
    Blacklisted,
    UnderRepair,
    Retired,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceRiskProfile {
    pub overall_risk_score: f64,
    pub risk_level: RiskLevel,
    pub risk_factors: Vec<RiskFactor>,
    pub last_assessed: chrono::DateTime<chrono::Utc>,
    pub assessment_valid_until: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RiskFactor {
    pub factor_type: String,
    pub severity: RiskSeverity,
    pub description: String,
    pub score: f64,
    pub detected_at: chrono::DateTime<chrono::Utc>,
    pub metadata: HashMap<String, String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum RiskLevel {
    Low,
    Medium,
    High,
    Critical,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum RiskSeverity {
    Low,
    Medium,
    High,
    Critical,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceHealthMetrics {
    pub overall_health_score: f64,
    pub component_scores: HashMap<String, f64>,
    pub issues_detected: Vec<String>,
    pub last_assessed: chrono::DateTime<chrono::Utc>,
    pub next_recommended_check: chrono::DateTime<chrono::Utc>,
    pub health_status: HealthStatus,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum HealthStatus {
    Excellent,
    Good,
    Fair,
    Poor,
    Critical,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceAnalysis {
    pub device: Device,
    pub recommendations: Vec<Recommendation>,
    pub insights: Vec<String>,
    pub action_items: Vec<ActionItem>,
    pub analyzed_at: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Recommendation {
    pub category: String,
    pub priority: Priority,
    pub title: String,
    pub description: String,
    pub rationale: String,
    pub estimated_cost: Option<f64>,
    pub estimated_benefit: Option<f64>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum Priority {
    Low,
    Medium,
    High,
    Critical,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ActionItem {
    pub action_type: String,
    pub description: String,
    pub deadline: Option<chrono::DateTime<chrono::Utc>>,
    pub assigned_to: Option<String>,
    pub status: ActionStatus,
    pub metadata: HashMap<String, String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum ActionStatus {
    Pending,
    InProgress,
    Completed,
    Cancelled,
}

impl Device {
    pub fn new(id: String, imei: String) -> Self {
        Self {
            id,
            imei,
            manufacturer: String::new(),
            model: String::new(),
            brand: String::new(),
            device_type: "smartphone".to_string(),
            specifications: HashMap::new(),
            manufacturing_date: None,
            purchase_date: None,
            warranty_expiry: None,
            status: DeviceStatus::Active,
            risk_profile: DeviceRiskProfile::default(),
            health_metrics: DeviceHealthMetrics::default(),
            last_updated: chrono::Utc::now(),
            metadata: HashMap::new(),
        }
    }

    pub fn analyze(&self) -> ValidationResult<DeviceAnalysis> {
        let mut recommendations = Vec::new();
        let mut insights = Vec::new();
        let mut action_items = Vec::new();

        // Analyze risk profile
        self.analyze_risk(&mut recommendations, &mut insights, &mut action_items)?;

        // Analyze health metrics
        self.analyze_health(&mut recommendations, &mut insights, &mut action_items)?;

        // Analyze warranty and age
        self.analyze_warranty(&mut recommendations, &mut insights, &mut action_items)?;

        // Analyze usage patterns (if available)
        self.analyze_usage_patterns(&mut recommendations, &mut insights, &mut action_items)?;

        let analysis = DeviceAnalysis {
            device: self.clone(),
            recommendations,
            insights,
            action_items,
            analyzed_at: chrono::Utc::now(),
        };

        Ok(analysis)
    }

    fn analyze_risk(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        match self.risk_profile.risk_level {
            RiskLevel::Critical => {
                recommendations.push(Recommendation {
                    category: "security".to_string(),
                    priority: Priority::Critical,
                    title: "Immediate Security Review Required".to_string(),
                    description: "Device exhibits critical risk indicators requiring immediate attention".to_string(),
                    rationale: format!("Risk score: {:.2}", self.risk_profile.overall_risk_score),
                    estimated_cost: Some(500.0),
                    estimated_benefit: Some(10000.0),
                });

                action_items.push(ActionItem {
                    action_type: "security_review".to_string(),
                    description: "Conduct comprehensive security assessment".to_string(),
                    deadline: Some(chrono::Utc::now() + chrono::Duration::hours(24)),
                    assigned_to: Some("security_team".to_string()),
                    status: ActionStatus::Pending,
                    metadata: HashMap::new(),
                });

                insights.push("Critical risk factors detected - immediate action required".to_string());
            }
            RiskLevel::High => {
                recommendations.push(Recommendation {
                    category: "monitoring".to_string(),
                    priority: Priority::High,
                    title: "Enhanced Monitoring Recommended".to_string(),
                    description: "Implement additional monitoring due to elevated risk factors".to_string(),
                    rationale: format!("Risk score: {:.2}", self.risk_profile.overall_risk_score),
                    estimated_cost: Some(100.0),
                    estimated_benefit: Some(2000.0),
                });

                insights.push("High-risk indicators present - monitoring recommended".to_string());
            }
            RiskLevel::Medium => {
                insights.push("Moderate risk factors identified".to_string());
            }
            RiskLevel::Low => {
                insights.push("Low-risk device - standard monitoring sufficient".to_string());
            }
        }

        Ok(())
    }

    fn analyze_health(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        match self.health_metrics.health_status {
            HealthStatus::Critical | HealthStatus::Poor => {
                recommendations.push(Recommendation {
                    category: "maintenance".to_string(),
                    priority: Priority::High,
                    title: "Device Maintenance Required".to_string(),
                    description: "Device health issues detected requiring professional attention".to_string(),
                    rationale: format!("Health score: {:.2}", self.health_metrics.overall_health_score),
                    estimated_cost: Some(200.0),
                    estimated_benefit: Some(1500.0),
                });

                action_items.push(ActionItem {
                    action_type: "maintenance".to_string(),
                    description: "Schedule professional device maintenance".to_string(),
                    deadline: self.health_metrics.next_recommended_check,
                    assigned_to: Some("maintenance_team".to_string()),
                    status: ActionStatus::Pending,
                    metadata: HashMap::new(),
                });

                insights.push(format!("Device health issues: {}", self.health_metrics.issues_detected.join(", ")));
            }
            HealthStatus::Fair => {
                recommendations.push(Recommendation {
                    category: "maintenance".to_string(),
                    priority: Priority::Medium,
                    title: "Preventive Maintenance Suggested".to_string(),
                    description: "Schedule preventive maintenance to maintain device health".to_string(),
                    rationale: "Fair health status indicates potential future issues".to_string(),
                    estimated_cost: Some(50.0),
                    estimated_benefit: Some(500.0),
                });
            }
            HealthStatus::Good | HealthStatus::Excellent => {
                insights.push("Device health is good - continue regular monitoring".to_string());
            }
        }

        Ok(())
    }

    fn analyze_warranty(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        _action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        if let Some(warranty_expiry) = self.warranty_expiry {
            let days_until_expiry = (warranty_expiry - chrono::Utc::now()).num_days();

            if days_until_expiry < 0 {
                insights.push("Device warranty has expired".to_string());

                recommendations.push(Recommendation {
                    category: "insurance".to_string(),
                    priority: Priority::Medium,
                    title: "Extended Warranty Consideration".to_string(),
                    description: "Consider purchasing extended warranty coverage".to_string(),
                    rationale: "Device warranty has expired, increasing repair costs".to_string(),
                    estimated_cost: None,
                    estimated_benefit: None,
                });
            } else if days_until_expiry < 30 {
                insights.push(format!("Device warranty expires in {} days", days_until_expiry));

                recommendations.push(Recommendation {
                    category: "insurance".to_string(),
                    priority: Priority::Low,
                    title: "Warranty Expiration Approaching".to_string(),
                    description: "Device warranty will expire soon".to_string(),
                    rationale: format!("Warranty expires in {} days", days_until_expiry),
                    estimated_cost: None,
                    estimated_benefit: None,
                });
            }
        }

        Ok(())
    }

    fn analyze_usage_patterns(
        &self,
        _recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        _action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // This would analyze usage patterns from metadata
        // For now, just check if we have usage data
        if let Some(usage_score) = self.metadata.get("usage_intensity") {
            insights.push(format!("Device usage intensity: {}", usage_score));
        }

        if let Some(last_sync) = self.metadata.get("last_sync_days") {
            if let Ok(days) = last_sync.parse::<i64>() {
                if days > 30 {
                    insights.push("Device has not synced recently - may indicate inactive status".to_string());
                }
            }
        }

        Ok(())
    }

    pub fn update_risk_profile(&mut self, new_profile: DeviceRiskProfile) {
        self.risk_profile = new_profile;
        self.last_updated = chrono::Utc::now();
    }

    pub fn update_health_metrics(&mut self, new_metrics: DeviceHealthMetrics) {
        self.health_metrics = new_metrics;
        self.last_updated = chrono::Utc::now();
    }

    pub fn update_status(&mut self, new_status: DeviceStatus) {
        self.status = new_status;
        self.last_updated = chrono::Utc::now();
    }
}

impl Default for DeviceRiskProfile {
    fn default() -> Self {
        let now = chrono::Utc::now();
        Self {
            overall_risk_score: 0.0,
            risk_level: RiskLevel::Low,
            risk_factors: Vec::new(),
            last_assessed: now,
            assessment_valid_until: now + chrono::Duration::days(30),
        }
    }
}

impl Default for DeviceHealthMetrics {
    fn default() -> Self {
        let now = chrono::Utc::now();
        Self {
            overall_health_score: 1.0,
            component_scores: HashMap::new(),
            issues_detected: Vec::new(),
            last_assessed: now,
            next_recommended_check: now + chrono::Duration::days(90),
            health_status: HealthStatus::Excellent,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_device_creation() {
        let device = Device::new("device123".to_string(), "123456789012345".to_string());
        assert_eq!(device.id, "device123");
        assert_eq!(device.imei, "123456789012345");
        assert_eq!(device.status, DeviceStatus::Active);
    }

    #[test]
    fn test_device_analysis() {
        let device = Device::new("device123".to_string(), "123456789012345".to_string());
        let analysis = device.analyze().unwrap();

        assert_eq!(analysis.device.id, "device123");
        assert!(!analysis.insights.is_empty());
    }

    #[test]
    fn test_risk_profile_update() {
        let mut device = Device::new("device123".to_string(), "123456789012345".to_string());

        let new_profile = DeviceRiskProfile {
            overall_risk_score: 0.8,
            risk_level: RiskLevel::High,
            risk_factors: vec![RiskFactor {
                factor_type: "test".to_string(),
                severity: RiskSeverity::High,
                description: "Test risk factor".to_string(),
                score: 0.8,
                detected_at: chrono::Utc::now(),
                metadata: HashMap::new(),
            }],
            last_assessed: chrono::Utc::now(),
            assessment_valid_until: chrono::Utc::now() + chrono::Duration::days(30),
        };

        device.update_risk_profile(new_profile);
        assert_eq!(device.risk_profile.risk_level, RiskLevel::High);
    }
}
