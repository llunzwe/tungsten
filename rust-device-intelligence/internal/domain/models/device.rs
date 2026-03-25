use crate::domain::models::ValidationResult;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;

// Enums matching Go definitions
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum DeviceCategory {
    Smartphone,
    Tablet,
    Laptop,
    Wearable,
    Accessory,
    Other,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum DeviceCondition {
    Excellent,
    Good,
    Fair,
    Poor,
    Damaged,
    NonFunctional,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum DeviceGrade {
    A,
    B,
    C,
    D,
    F,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum ScreenCondition {
    Perfect,
    MinorScratches,
    MajorScratches,
    Cracked,
    Shattered,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum BodyCondition {
    Perfect,
    MinorScratches,
    MajorScratches,
    Dented,
    Broken,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum WaterResistance {
    None,
    IP67,
    IP68,
    IPX7,
    IPX8,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum BiometricType {
    None,
    Fingerprint,
    FaceID,
    Iris,
    Voice,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum BlacklistStatus {
    Clean,
    Suspect,
    Blacklisted,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum OwnershipType {
    Personal,
    Corporate,
    Employee,
    Family,
}

// Embedded structs matching Go definitions
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceIdentification {
    pub imei: String,
    pub imei2: Option<String>,
    pub serial_number: Option<String>,
    pub model_number: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceClassification {
    pub brand: String,
    pub model: String,
    pub manufacturer: String,
    pub category: DeviceCategory,
    pub segment: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceSpecifications {
    pub brand: String,
    pub model: String,
    pub manufacturer: String,
    pub category: DeviceCategory,
    pub operating_system: Option<String>,
    pub os_version: Option<String>,
    pub storage_capacity: Option<i32>,
    pub ram: Option<i32>,
    pub color: Option<String>,
    pub screen_size: Option<f64>,
    pub screen_type: Option<String>,
    pub water_resistance: Option<WaterResistance>,
    pub biometric_type: Option<BiometricType>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DevicePhysicalCondition {
    pub condition: DeviceCondition,
    pub grade: Option<DeviceGrade>,
    pub screen_condition: Option<ScreenCondition>,
    pub body_condition: Option<BodyCondition>,
    pub battery_health: Option<i32>,
    pub battery_cycles: Option<i32>,
    pub functional_issues: Vec<String>,
    pub last_inspection: Option<chrono::DateTime<chrono::Utc>>,
    pub inspection_notes: Option<String>,
    pub original_box: bool,
    pub original_receipt: bool,
    pub accessories: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Money {
    pub amount: f64,
    pub currency: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceFinancial {
    pub purchase_date: Option<chrono::DateTime<chrono::Utc>>,
    pub purchase_price: Money,
    pub current_value: Money,
    pub market_value: Money,
    pub depreciated_value: Money,
    pub trade_in_value: Money,
    pub salvage_value: Money,
    pub last_valuation: Option<chrono::DateTime<chrono::Utc>>,
    pub valuation_method: Option<String>,

    // Settlement References
    pub settlement_reference: Option<String>,
    pub payment_reference: Option<String>,
    pub check_number: Option<String>,
    pub wire_transfer_reference: Option<String>,
    pub escrow_account_number: Option<String>,
    pub trust_account_number: Option<String>,
    pub bank_reference_number: Option<String>,
    pub ach_reference: Option<String>,
    pub credit_card_auth_code: Option<String>,
    pub digital_wallet_reference: Option<String>,
    pub bank_routing_number: Option<String>,
    pub swift_code: Option<String>,
    pub iban: Option<String>,
    pub bsb_code: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceSecurity {
    pub encryption_enabled: bool,
    pub biometric_enabled: bool,
    pub remote_wipe_capable: bool,
    pub find_my_device_enabled: bool,
    pub security_patches_current: bool,
    pub last_security_scan: Option<chrono::DateTime<chrono::Utc>>,
    pub security_score: Option<f64>,
    pub security_issues: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceNetwork {
    pub cellular_supported: bool,
    pub wifi_supported: bool,
    pub bluetooth_supported: bool,
    pub nfc_supported: bool,
    pub esim_supported: bool,
    pub carrier_lock_status: Option<String>,
    pub network_compatibility: Vec<String>,
    pub last_network_check: Option<chrono::DateTime<chrono::Utc>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceStatusInfo {
    pub court_case_number: Option<String>,
    pub legal_hold_reference: Option<String>,
    pub subpoena_reference: Option<String>,
    pub discovery_reference: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceVerification {
    pub insurance_verification_code: Option<String>,
    pub policy_verification_token: Option<String>,
    pub claim_verification_code: Option<String>,
    pub blockchain_certificate_id: Option<String>,
    pub digital_signature_id: Option<String>,
    pub timestamp_authority_id: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceCompliance {
    pub compliance_reference: Option<String>,
    pub audit_reference: Option<String>,
    pub regulatory_case_number: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceDocumentation {
    pub affidavit_reference: Option<String>,
    pub deposition_reference: Option<String>,
    pub expert_report_reference: Option<String>,
    pub sec_reference: Option<String>,
    pub finra_reference: Option<String>,
    pub state_insurance_dept_ref: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceOwnership {
    pub owner_id: String,
    pub ownership_type: OwnershipType,
    pub corporate_account_id: Option<String>,
    pub department_id: Option<String>,
    pub employee_id: Option<String>,
    pub registration_date: chrono::DateTime<chrono::Utc>,
    pub transfer_history: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeviceWarranty {
    pub warranty_status: Option<String>,
    pub warranty_start_date: Option<chrono::DateTime<chrono::Utc>>,
    pub warranty_expiry: Option<chrono::DateTime<chrono::Utc>>,
    pub warranty_provider: Option<String>,
    pub warranty_type: Option<String>,
    pub extended_warranty_id: Option<String>,
    pub warranty_claims: i32,
    pub last_warranty_claim: Option<chrono::DateTime<chrono::Utc>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Device {
    pub id: String,

    // Embedded structs matching Go definitions
    pub identification: DeviceIdentification,
    pub classification: DeviceClassification,
    pub specifications: DeviceSpecifications,
    pub physical_condition: DevicePhysicalCondition,
    pub financial: DeviceFinancial,
    pub risk_assessment: DeviceRiskAssessment,
    pub security: DeviceSecurity,
    pub network: DeviceNetwork,
    pub status_info: DeviceStatusInfo,
    pub lifecycle: DeviceLifecycle,
    pub verification: DeviceVerification,
    pub compliance: DeviceCompliance,
    pub documentation: DeviceDocumentation,
    pub ownership: DeviceOwnership,
    pub warranty: DeviceWarranty,

    // Core status and metadata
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
pub struct DeviceLifecycle {
    pub registration_date: chrono::DateTime<chrono::Utc>,
    pub activation_date: Option<chrono::DateTime<chrono::Utc>>,
    pub last_activity_date: Option<chrono::DateTime<chrono::Utc>>,
    pub deactivation_date: Option<chrono::DateTime<chrono::Utc>>,
    pub retirement_date: Option<chrono::DateTime<chrono::Utc>>,
    pub lifecycle_stage: DeviceLifecycleStage,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum DeviceLifecycleStage {
    Registered,
    Activated,
    Active,
    Inactive,
    Suspended,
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
        let now = chrono::Utc::now();
        Self {
            id,
            identification: DeviceIdentification {
                imei,
                imei2: None,
                serial_number: None,
                model_number: None,
            },
            classification: DeviceClassification {
                brand: String::new(),
                model: String::new(),
                manufacturer: String::new(),
                category: DeviceCategory::Smartphone,
                segment: None,
            },
            specifications: DeviceSpecifications {
                brand: String::new(),
                model: String::new(),
                manufacturer: String::new(),
                category: DeviceCategory::Smartphone,
                operating_system: None,
                os_version: None,
                storage_capacity: None,
                ram: None,
                color: None,
                screen_size: None,
                screen_type: None,
                water_resistance: None,
                biometric_type: None,
            },
            physical_condition: DevicePhysicalCondition {
                condition: DeviceCondition::Good,
                grade: Some(DeviceGrade::B),
                screen_condition: Some(ScreenCondition::Perfect),
                body_condition: Some(BodyCondition::Perfect),
                battery_health: Some(100),
                battery_cycles: Some(0),
                functional_issues: Vec::new(),
                last_inspection: None,
                inspection_notes: None,
                original_box: false,
                original_receipt: false,
                accessories: Vec::new(),
            },
            financial: DeviceFinancial {
                purchase_date: None,
                purchase_price: Money { amount: 0.0, currency: "USD".to_string() },
                current_value: Money { amount: 0.0, currency: "USD".to_string() },
                market_value: Money { amount: 0.0, currency: "USD".to_string() },
                depreciated_value: Money { amount: 0.0, currency: "USD".to_string() },
                trade_in_value: Money { amount: 0.0, currency: "USD".to_string() },
                salvage_value: Money { amount: 0.0, currency: "USD".to_string() },
                last_valuation: None,
                valuation_method: None,
                settlement_reference: None,
                payment_reference: None,
                check_number: None,
                wire_transfer_reference: None,
                escrow_account_number: None,
                trust_account_number: None,
                bank_reference_number: None,
                ach_reference: None,
                credit_card_auth_code: None,
                digital_wallet_reference: None,
                bank_routing_number: None,
                swift_code: None,
                iban: None,
                bsb_code: None,
            },
            risk_assessment: DeviceRiskAssessment {
                risk_score: 0.0,
                risk_level: RiskLevel::Low,
                theft_risk_level: RiskLevel::Low,
                damage_risk_level: RiskLevel::Low,
                fraud_risk_score: 0.0,
                blacklist_status: BlacklistStatus::Clean,
                blacklist_date: None,
                blacklist_reason: String::new(),
                risk_factors: Vec::new(),
                last_risk_update: None,
            },
            security: DeviceSecurity {
                encryption_enabled: false,
                biometric_enabled: false,
                remote_wipe_capable: false,
                find_my_device_enabled: false,
                security_patches_current: false,
                last_security_scan: None,
                security_score: None,
                security_issues: Vec::new(),
            },
            network: DeviceNetwork {
                cellular_supported: true,
                wifi_supported: true,
                bluetooth_supported: true,
                nfc_supported: false,
                esim_supported: false,
                carrier_lock_status: None,
                network_compatibility: Vec::new(),
                last_network_check: None,
            },
            status_info: DeviceStatusInfo {
                court_case_number: None,
                legal_hold_reference: None,
                subpoena_reference: None,
                discovery_reference: None,
            },
            lifecycle: DeviceLifecycle {
                registration_date: now,
                activation_date: None,
                last_activity_date: Some(now),
                deactivation_date: None,
                retirement_date: None,
                lifecycle_stage: DeviceLifecycleStage::Registered,
            },
            verification: DeviceVerification {
                insurance_verification_code: None,
                policy_verification_token: None,
                claim_verification_code: None,
                blockchain_certificate_id: None,
                digital_signature_id: None,
                timestamp_authority_id: None,
            },
            compliance: DeviceCompliance {
                compliance_reference: None,
                audit_reference: None,
                regulatory_case_number: None,
            },
            documentation: DeviceDocumentation {
                affidavit_reference: None,
                deposition_reference: None,
                expert_report_reference: None,
                sec_reference: None,
                finra_reference: None,
                state_insurance_dept_ref: None,
            },
            ownership: DeviceOwnership {
                owner_id: String::new(),
                ownership_type: OwnershipType::Personal,
                corporate_account_id: None,
                department_id: None,
                employee_id: None,
                registration_date: now,
                transfer_history: Vec::new(),
            },
            warranty: DeviceWarranty {
                warranty_status: None,
                warranty_start_date: None,
                warranty_expiry: None,
                warranty_provider: None,
                warranty_type: None,
                extended_warranty_id: None,
                warranty_claims: 0,
                last_warranty_claim: None,
            },
            status: DeviceStatus::Active,
            risk_profile: DeviceRiskProfile::default(),
            health_metrics: DeviceHealthMetrics::default(),
            last_updated: now,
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
        // Analyze based on comprehensive device data from Go model

        // Risk from physical condition
        self.analyze_physical_condition_risk(recommendations, insights, action_items)?;

        // Risk from financial data
        self.analyze_financial_risk(recommendations, insights, action_items)?;

        // Risk from security status
        self.analyze_security_risk(recommendations, insights, action_items)?;

        // Risk from network and connectivity
        self.analyze_network_risk(recommendations, insights, action_items)?;

        // Risk from ownership and lifecycle
        self.analyze_ownership_risk(recommendations, insights, action_items)?;

        // Risk from compliance and legal status
        self.analyze_compliance_risk(recommendations, insights, action_items)?;

        // Overall risk level assessment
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
                insights.push("Moderate risk factors identified - additional verification recommended".to_string());
            }
            RiskLevel::Low => {
                insights.push("Low-risk device - standard monitoring sufficient".to_string());
            }
        }

        Ok(())
    }

    fn analyze_physical_condition_risk(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        _action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // Analyze physical condition risks
        match self.physical_condition.condition {
            DeviceCondition::Poor | DeviceCondition::Damaged | DeviceCondition::NonFunctional => {
                insights.push(format!("Device in {} condition - increased repair/replacement risk",
                    format!("{:?}", self.physical_condition.condition).to_lowercase()));

                recommendations.push(Recommendation {
                    category: "maintenance".to_string(),
                    priority: Priority::High,
                    title: "Device Condition Assessment Required".to_string(),
                    description: "Device physical condition indicates potential reliability issues".to_string(),
                    rationale: "Poor physical condition increases claim likelihood".to_string(),
                    estimated_cost: Some(150.0),
                    estimated_benefit: Some(800.0),
                });
            }
            _ => {}
        }

        // Battery health analysis
        if let Some(battery_health) = self.physical_condition.battery_health {
            if battery_health < 70 {
                insights.push(format!("Battery health at {}% - consider replacement", battery_health));

                recommendations.push(Recommendation {
                    category: "maintenance".to_string(),
                    priority: Priority::Medium,
                    title: "Battery Replacement Recommended".to_string(),
                    description: "Device battery health indicates replacement may be needed".to_string(),
                    rationale: format!("Battery health: {}%", battery_health),
                    estimated_cost: Some(80.0),
                    estimated_benefit: Some(150.0),
                });
            }
        }

        Ok(())
    }

    fn analyze_financial_risk(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        _action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // Analyze financial data for risk indicators
        let purchase_price = self.financial.purchase_price.amount;
        let current_value = self.financial.current_value.amount;

        if purchase_price > 0.0 && current_value > 0.0 {
            let depreciation_rate = (purchase_price - current_value) / purchase_price;
            if depreciation_rate > 0.5 {
                insights.push(format!("High depreciation: {:.1}% - potential insurance risk", depreciation_rate * 100.0));
            }
        }

        // Check for unusual financial patterns
        if self.financial.purchase_price.amount > 5000.0 {
            insights.push("High-value device - premium insurance recommended".to_string());

            recommendations.push(Recommendation {
                category: "insurance".to_string(),
                priority: Priority::Medium,
                title: "Premium Insurance Coverage Recommended".to_string(),
                description: "High-value device warrants enhanced insurance coverage".to_string(),
                rationale: format!("Purchase price: ${:.2}", self.financial.purchase_price.amount),
                estimated_cost: None,
                estimated_benefit: Some(self.financial.purchase_price.amount * 0.8),
            });
        }

        Ok(())
    }

    fn analyze_security_risk(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // Analyze security-related risks
        let mut security_concerns = Vec::new();

        if !self.security.encryption_enabled {
            security_concerns.push("No device encryption enabled".to_string());
        }

        if !self.security.find_my_device_enabled {
            security_concerns.push("Find My Device not enabled".to_string());
        }

        if !self.security.remote_wipe_capable {
            security_concerns.push("Remote wipe not available".to_string());
        }

        if let Some(security_score) = self.security.security_score {
            if security_score < 60.0 {
                insights.push(format!("Low security score: {:.1} - increased theft/loss risk", security_score));

                recommendations.push(Recommendation {
                    category: "security".to_string(),
                    priority: Priority::High,
                    title: "Security Enhancement Required".to_string(),
                    description: "Device security posture needs improvement".to_string(),
                    rationale: format!("Security score: {:.1}", security_score),
                    estimated_cost: Some(50.0),
                    estimated_benefit: Some(1000.0),
                });

                action_items.push(ActionItem {
                    action_type: "security_audit".to_string(),
                    description: "Perform security assessment and implement improvements".to_string(),
                    deadline: Some(chrono::Utc::now() + chrono::Duration::days(7)),
                    assigned_to: Some("security_team".to_string()),
                    status: ActionStatus::Pending,
                    metadata: HashMap::new(),
                });
            }
        }

        if !security_concerns.is_empty() {
            insights.push(format!("Security concerns: {}", security_concerns.join(", ")));
        }

        Ok(())
    }

    fn analyze_network_risk(
        &self,
        _recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        _action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // Analyze network-related risks
        if let Some(carrier_lock) = &self.network.carrier_lock_status {
            if carrier_lock != "unlocked" {
                insights.push(format!("Device carrier locked: {} - portability limitations", carrier_lock));
            }
        }

        // Check for network compatibility
        if self.network.network_compatibility.is_empty() {
            insights.push("Network compatibility data unavailable - potential connectivity issues".to_string());
        }

        Ok(())
    }

    fn analyze_ownership_risk(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        _action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // Analyze ownership-related risks
        if self.ownership.transfer_history.len() > 3 {
            insights.push(format!("Multiple ownership transfers: {} - potential fraud indicator",
                self.ownership.transfer_history.len()));

            recommendations.push(Recommendation {
                category: "verification".to_string(),
                priority: Priority::High,
                title: "Ownership Chain Verification Required".to_string(),
                description: "Device has multiple owners - verify ownership chain".to_string(),
                rationale: format!("{} ownership transfers detected", self.ownership.transfer_history.len()),
                estimated_cost: Some(100.0),
                estimated_benefit: Some(2000.0),
            });
        }

        // Check ownership type
        match self.ownership.ownership_type {
            OwnershipType::Corporate => {
                insights.push("Corporate-owned device - may have different insurance requirements".to_string());
            }
            OwnershipType::Employee => {
                insights.push("Employee-owned device - verify corporate policy coverage".to_string());
            }
            _ => {}
        }

        Ok(())
    }

    fn analyze_compliance_risk(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // Analyze compliance and legal risks
        if self.status_info.court_case_number.is_some() ||
           self.status_info.legal_hold_reference.is_some() {
            insights.push("Device involved in legal proceedings - compliance review required".to_string());

            recommendations.push(Recommendation {
                category: "legal".to_string(),
                priority: Priority::Critical,
                title: "Legal Compliance Review Required".to_string(),
                description: "Device is subject to legal hold or court proceedings".to_string(),
                rationale: "Legal proceedings detected".to_string(),
                estimated_cost: Some(500.0),
                estimated_benefit: Some(10000.0),
            });

            action_items.push(ActionItem {
                action_type: "legal_review".to_string(),
                description: "Consult legal team regarding device status".to_string(),
                deadline: Some(chrono::Utc::now() + chrono::Duration::hours(48)),
                assigned_to: Some("legal_team".to_string()),
                status: ActionStatus::Pending,
                metadata: HashMap::new(),
            });
        }

        Ok(())
    }

    fn analyze_health(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // Comprehensive health analysis based on Go model data

        // Analyze based on physical condition data
        self.analyze_physical_health(recommendations, insights, action_items)?;

        // Analyze based on lifecycle data
        self.analyze_lifecycle_health(recommendations, insights, action_items)?;

        // Analyze based on usage and specifications
        self.analyze_usage_health(recommendations, insights, action_items)?;

        // Analyze based on warranty status
        self.analyze_warranty_health(recommendations, insights, action_items)?;

        // Overall health assessment
        match self.health_metrics.health_status {
            HealthStatus::Critical => {
                recommendations.push(Recommendation {
                    category: "maintenance".to_string(),
                    priority: Priority::Critical,
                    title: "Emergency Device Maintenance Required".to_string(),
                    description: "Device health is critical - immediate professional attention needed".to_string(),
                    rationale: format!("Critical health score: {:.2}", self.health_metrics.overall_health_score),
                    estimated_cost: Some(300.0),
                    estimated_benefit: Some(2000.0),
                });

                action_items.push(ActionItem {
                    action_type: "emergency_maintenance".to_string(),
                    description: "Schedule emergency device repair/service".to_string(),
                    deadline: Some(chrono::Utc::now() + chrono::Duration::hours(24)),
                    assigned_to: Some("service_team".to_string()),
                    status: ActionStatus::Pending,
                    metadata: HashMap::from([
                        ("urgency".to_string(), "critical".to_string()),
                        ("health_score".to_string(), self.health_metrics.overall_health_score.to_string()),
                    ]),
                });

                insights.push(format!("CRITICAL: Device health issues detected: {}", self.health_metrics.issues_detected.join(", ")));
            }
            HealthStatus::Poor => {
                recommendations.push(Recommendation {
                    category: "maintenance".to_string(),
                    priority: Priority::High,
                    title: "Device Maintenance Required".to_string(),
                    description: "Device health issues detected requiring professional attention".to_string(),
                    rationale: format!("Poor health score: {:.2}", self.health_metrics.overall_health_score),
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

                insights.push("Device health is fair - preventive maintenance recommended".to_string());
            }
            HealthStatus::Good | HealthStatus::Excellent => {
                insights.push("Device health is good - continue regular monitoring".to_string());
            }
        }

        Ok(())
    }

    fn analyze_physical_health(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        _action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // Screen condition analysis
        if let Some(screen_condition) = &self.physical_condition.screen_condition {
            match screen_condition {
                ScreenCondition::Cracked | ScreenCondition::Shattered => {
                    insights.push("Screen damage detected - repair or replacement recommended".to_string());

                    recommendations.push(Recommendation {
                        category: "repair".to_string(),
                        priority: Priority::High,
                        title: "Screen Repair Required".to_string(),
                        description: "Device screen is damaged and requires professional repair".to_string(),
                        rationale: format!("Screen condition: {:?}", screen_condition),
                        estimated_cost: Some(150.0),
                        estimated_benefit: Some(600.0),
                    });
                }
                ScreenCondition::MajorScratches => {
                    insights.push("Major screen scratches detected".to_string());
                }
                _ => {}
            }
        }

        // Battery analysis
        if let Some(battery_cycles) = self.physical_condition.battery_cycles {
            if battery_cycles > 1000 {
                insights.push(format!("High battery cycle count: {} - replacement recommended", battery_cycles));

                recommendations.push(Recommendation {
                    category: "maintenance".to_string(),
                    priority: Priority::Medium,
                    title: "Battery Replacement Recommended".to_string(),
                    description: "Battery has high cycle count indicating replacement needed".to_string(),
                    rationale: format!("Battery cycles: {}", battery_cycles),
                    estimated_cost: Some(80.0),
                    estimated_benefit: Some(120.0),
                });
            }
        }

        Ok(())
    }

    fn analyze_lifecycle_health(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        _action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // Analyze device age and lifecycle
        let device_age_days = (chrono::Utc::now() - self.lifecycle.registration_date).num_days();

        if device_age_days > 1095 { // 3 years
            insights.push(format!("Device is {} days old - consider upgrade planning", device_age_days));

            recommendations.push(Recommendation {
                category: "lifecycle".to_string(),
                priority: Priority::Low,
                title: "Device Age Review".to_string(),
                description: "Device is approaching end of typical lifespan".to_string(),
                rationale: format!("Device age: {} days (~{:.1} years)", device_age_days, device_age_days as f64 / 365.0),
                estimated_cost: None,
                estimated_benefit: None,
            });
        }

        // Check lifecycle stage
        match self.lifecycle.lifecycle_stage {
            DeviceLifecycleStage::Retired => {
                insights.push("Device is in retired status - limited functionality expected".to_string());

                recommendations.push(Recommendation {
                    category: "lifecycle".to_string(),
                    priority: Priority::Medium,
                    title: "Retired Device Assessment".to_string(),
                    description: "Device is retired - evaluate if still suitable for use".to_string(),
                    rationale: "Device in retired lifecycle stage".to_string(),
                    estimated_cost: None,
                    estimated_benefit: None,
                });
            }
            DeviceLifecycleStage::Suspended => {
                insights.push("Device is suspended - functionality may be limited".to_string());
            }
            _ => {}
        }

        Ok(())
    }

    fn analyze_usage_health(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        _action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        // Analyze based on specifications and typical usage patterns

        // Storage capacity analysis
        if let Some(storage) = self.specifications.storage_capacity {
            if storage < 64 { // Less than 64GB
                insights.push(format!("Limited storage capacity: {}GB - may impact performance", storage));
            }
        }

        // RAM analysis
        if let Some(ram) = self.specifications.ram {
            if ram < 4 { // Less than 4GB
                insights.push(format!("Limited RAM: {}GB - may experience performance issues", ram));
            }
        }

        // Operating system analysis
        if let Some(os_version) = &self.specifications.os_version {
            // This would compare against latest versions - simplified for demo
            insights.push(format!("OS Version: {} - verify if up to date", os_version));
        }

        Ok(())
    }

    fn analyze_warranty_health(
        &self,
        recommendations: &mut Vec<Recommendation>,
        insights: &mut Vec<String>,
        _action_items: &mut Vec<ActionItem>,
    ) -> ValidationResult<()> {
        if let Some(warranty_expiry) = self.warranty.warranty_expiry {
            let days_until_expiry = (warranty_expiry - chrono::Utc::now()).num_days();

            if days_until_expiry < 0 {
                insights.push("Device warranty has expired".to_string());

                recommendations.push(Recommendation {
                    category: "insurance".to_string(),
                    priority: Priority::Medium,
                    title: "Extended Warranty Consideration".to_string(),
                    description: "Device warranty has expired - consider extended coverage".to_string(),
                    rationale: "Warranty expired - increased repair costs".to_string(),
                    estimated_cost: None,
                    estimated_benefit: None,
                });
            } else if days_until_expiry < 30 {
                insights.push(format!("Warranty expires in {} days", days_until_expiry));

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
