use crate::domain::models::{RiskLevel, ValidationResult};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FraudScore {
    pub overall_score: f64, // 0.0 to 1.0
    pub risk_level: RiskLevel,
    pub factor_contributions: HashMap<String, f64>,
    pub indicators: Vec<FraudIndicator>,
    pub recommendation: String,
    pub confidence: f64,
    pub calculated_at: chrono::DateTime<chrono::Utc>,
    pub model_version: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FraudIndicator {
    pub indicator_type: String,
    pub severity: Severity,
    pub description: String,
    pub confidence_score: f64,
    pub metadata: HashMap<String, String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum Severity {
    Low,
    Medium,
    High,
    Critical,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ClaimAnalysis {
    pub claim_id: String,
    pub fraud_probability: f64,
    pub classification: FraudClassification,
    pub anomaly_scores: HashMap<String, f64>,
    pub indicators: Vec<FraudIndicator>,
    pub investigation_recommendation: String,
    pub analysis_details: HashMap<String, String>,
    pub analyzed_at: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum FraudClassification {
    Legitimate,
    Suspicious,
    Fraudulent,
    Undetermined,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FraudAnalytics {
    pub summary: AnalyticsSummary,
    pub trends: Vec<FraudTrend>,
    pub patterns: Vec<FraudPattern>,
    pub risk_distribution: HashMap<String, f64>,
    pub generated_at: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AnalyticsSummary {
    pub total_claims_analyzed: u64,
    pub fraudulent_claims_detected: u64,
    pub average_fraud_score: f64,
    pub prevention_effectiveness: f64,
    pub period_start: chrono::DateTime<chrono::Utc>,
    pub period_end: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FraudTrend {
    pub period: String,
    pub average_score: f64,
    pub high_risk_claims: u64,
    pub trend_direction: String,
    pub change_percentage: f64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FraudPattern {
    pub pattern_type: String,
    pub description: String,
    pub frequency: f64,
    pub severity: Severity,
    pub affected_customers: Vec<String>,
    pub first_detected: chrono::DateTime<chrono::Utc>,
    pub last_detected: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FraudScoringRequest {
    pub device_id: String,
    pub customer_id: String,
    pub policy_id: Option<String>,
    pub claim_amount: Option<f64>,
    pub claim_type: Option<String>,
    pub claim_data: HashMap<String, String>,
    pub customer_history: HashMap<String, String>,
    pub device_history: HashMap<String, String>,
    pub context: String,
}

impl FraudScore {
    pub fn new() -> Self {
        Self {
            overall_score: 0.0,
            risk_level: RiskLevel::Low,
            factor_contributions: HashMap::new(),
            indicators: Vec::new(),
            recommendation: String::new(),
            confidence: 0.0,
            calculated_at: chrono::Utc::now(),
            model_version: "v1.0".to_string(),
        }
    }

    pub fn calculate(&mut self, request: &FraudScoringRequest) -> ValidationResult<()> {
        // Device-related risk factors
        self.assess_device_risk(request)?;

        // Customer-related risk factors
        self.assess_customer_risk(request)?;

        // Claim-related risk factors
        self.assess_claim_risk(request)?;

        // Behavioral risk factors
        self.assess_behavioral_risk(request)?;

        // Calculate overall score
        self.calculate_overall_score();

        // Determine risk level
        self.determine_risk_level();

        // Generate recommendation
        self.generate_recommendation();

        // Set confidence score
        self.calculate_confidence();

        Ok(())
    }

    fn assess_device_risk(&mut self, request: &FraudScoringRequest) -> ValidationResult<()> {
        let mut device_score = 0.0;
        let mut indicators = Vec::new();

        // Check device age
        if let Some(age_str) = request.device_history.get("device_age_days") {
            if let Ok(age) = age_str.parse::<f64>() {
                if age < 30.0 {
                    device_score += 0.2;
                    indicators.push(FraudIndicator {
                        indicator_type: "device_age".to_string(),
                        severity: Severity::Medium,
                        description: "Very new device".to_string(),
                        confidence_score: 0.8,
                        metadata: HashMap::new(),
                    });
                }
            }
        }

        // Check device replacement history
        if let Some(replacements_str) = request.device_history.get("replacement_count") {
            if let Ok(replacements) = replacements_str.parse::<f64>() {
                if replacements > 2.0 {
                    device_score += 0.25;
                    indicators.push(FraudIndicator {
                        indicator_type: "device_replacements".to_string(),
                        severity: Severity::High,
                        description: "Frequent device replacements".to_string(),
                        confidence_score: 0.9,
                        metadata: HashMap::new(),
                    });
                }
            }
        }

        // Check IMEI status
        if let Some(imei_status) = request.device_history.get("imei_status") {
            if imei_status == "blacklisted" || imei_status == "suspect" {
                device_score += 0.4;
                indicators.push(FraudIndicator {
                    indicator_type: "imei_status".to_string(),
                    severity: Severity::Critical,
                    description: format!("IMEI status: {}", imei_status),
                    confidence_score: 0.95,
                    metadata: HashMap::new(),
                });
            }
        }

        self.factor_contributions.insert("device_risk".to_string(), device_score);
        self.indicators.extend(indicators);

        Ok(())
    }

    fn assess_customer_risk(&mut self, request: &FraudScoringRequest) -> ValidationResult<()> {
        let mut customer_score = 0.0;
        let mut indicators = Vec::new();

        // Check claim frequency
        if let Some(claim_count_str) = request.customer_history.get("claim_count_12months") {
            if let Ok(claim_count) = claim_count_str.parse::<f64>() {
                if claim_count > 3.0 {
                    customer_score += 0.3;
                    indicators.push(FraudIndicator {
                        indicator_type: "claim_frequency".to_string(),
                        severity: Severity::High,
                        description: format!("High claim frequency: {} claims in 12 months", claim_count),
                        confidence_score: 0.85,
                        metadata: HashMap::new(),
                    });
                }
            }
        }

        // Check customer age
        if let Some(customer_age_str) = request.customer_history.get("customer_age_days") {
            if let Ok(customer_age) = customer_age_str.parse::<f64>() {
                if customer_age < 90.0 { // Less than 3 months
                    customer_score += 0.15;
                    indicators.push(FraudIndicator {
                        indicator_type: "customer_age".to_string(),
                        severity: Severity::Medium,
                        description: "Very new customer".to_string(),
                        confidence_score: 0.7,
                        metadata: HashMap::new(),
                    });
                }
            }
        }

        // Check payment history
        if let Some(late_payments_str) = request.customer_history.get("late_payment_count") {
            if let Ok(late_payments) = late_payments_str.parse::<f64>() {
                if late_payments > 2.0 {
                    customer_score += 0.2;
                    indicators.push(FraudIndicator {
                        indicator_type: "payment_history".to_string(),
                        severity: Severity::Medium,
                        description: "Poor payment history".to_string(),
                        confidence_score: 0.75,
                        metadata: HashMap::new(),
                    });
                }
            }
        }

        self.factor_contributions.insert("customer_risk".to_string(), customer_score);
        self.indicators.extend(indicators);

        Ok(())
    }

    fn assess_claim_risk(&mut self, request: &FraudScoringRequest) -> ValidationResult<()> {
        let mut claim_score = 0.0;
        let mut indicators = Vec::new();

        // Check claim amount vs policy limit
        if let (Some(claim_amount), Some(policy_limit_str)) = (request.claim_amount, request.claim_data.get("policy_limit")) {
            if let Ok(policy_limit) = policy_limit_str.parse::<f64>() {
                let ratio = claim_amount / policy_limit;
                if ratio > 0.8 {
                    claim_score += 0.25;
                    indicators.push(FraudIndicator {
                        indicator_type: "claim_amount".to_string(),
                        severity: Severity::High,
                        description: format!("High claim amount: {:.1}% of policy limit", ratio * 100.0),
                        confidence_score: 0.9,
                        metadata: HashMap::new(),
                    });
                }
            }
        }

        // Check claim timing
        if let Some(days_since_policy_str) = request.claim_data.get("days_since_policy_start") {
            if let Ok(days_since_policy) = days_since_policy_str.parse::<f64>() {
                if days_since_policy < 30.0 {
                    claim_score += 0.35;
                    indicators.push(FraudIndicator {
                        indicator_type: "claim_timing".to_string(),
                        severity: Severity::Critical,
                        description: "Claim filed very early in policy period".to_string(),
                        confidence_score: 0.95,
                        metadata: HashMap::new(),
                    });
                }
            }
        }

        // Check claim type patterns
        if let Some(claim_type) = &request.claim_type {
            if claim_type == "theft" || claim_type == "loss" {
                claim_score += 0.2;
                indicators.push(FraudIndicator {
                    indicator_type: "claim_type".to_string(),
                    severity: Severity::Medium,
                    description: format!("High-risk claim type: {}", claim_type),
                    confidence_score: 0.8,
                    metadata: HashMap::new(),
                });
            }
        }

        self.factor_contributions.insert("claim_risk".to_string(), claim_score);
        self.indicators.extend(indicators);

        Ok(())
    }

    fn assess_behavioral_risk(&mut self, request: &FraudScoringRequest) -> ValidationResult<()> {
        let mut behavioral_score = 0.0;
        let mut indicators = Vec::new();

        // Check for unusual patterns
        if let (Some(claim_location), Some(customer_location)) = (
            request.claim_data.get("incident_location"),
            request.customer_history.get("primary_location")
        ) {
            if claim_location != customer_location {
                behavioral_score += 0.15;
                indicators.push(FraudIndicator {
                    indicator_type: "location_anomaly".to_string(),
                    severity: Severity::Medium,
                    description: "Claim location differs from customer primary location".to_string(),
                    confidence_score: 0.75,
                    metadata: HashMap::new(),
                });
            }
        }

        // Check claim time patterns
        if let Some(claim_hour_str) = request.claim_data.get("incident_hour") {
            if let Ok(claim_hour) = claim_hour_str.parse::<f64>() {
                if claim_hour < 6.0 || claim_hour > 22.0 {
                    behavioral_score += 0.1;
                    indicators.push(FraudIndicator {
                        indicator_type: "time_anomaly".to_string(),
                        severity: Severity::Low,
                        description: "Claim reported outside normal business hours".to_string(),
                        confidence_score: 0.6,
                        metadata: HashMap::new(),
                    });
                }
            }
        }

        self.factor_contributions.insert("behavioral_risk".to_string(), behavioral_score);
        self.indicators.extend(indicators);

        Ok(())
    }

    fn calculate_overall_score(&mut self) {
        let weights = HashMap::from([
            ("device_risk", 0.4),
            ("customer_risk", 0.3),
            ("claim_risk", 0.2),
            ("behavioral_risk", 0.1),
        ]);

        let mut total_weighted_score = 0.0;
        let mut total_weight = 0.0;

        for (factor, weight) in weights {
            if let Some(score) = self.factor_contributions.get(factor) {
                total_weighted_score += score * weight;
                total_weight += weight;
            }
        }

        self.overall_score = if total_weight > 0.0 {
            (total_weighted_score / total_weight).min(1.0)
        } else {
            0.0
        };
    }

    fn determine_risk_level(&mut self) {
        self.risk_level = match self.overall_score {
            score if score >= 0.8 => RiskLevel::Critical,
            score if score >= 0.6 => RiskLevel::High,
            score if score >= 0.3 => RiskLevel::Medium,
            _ => RiskLevel::Low,
        };
    }

    fn generate_recommendation(&mut self) {
        self.recommendation = match self.risk_level {
            RiskLevel::Critical => "REJECT: Immediate rejection recommended. High-confidence fraud indicators detected.".to_string(),
            RiskLevel::High => "REVIEW: Manual review required. Multiple fraud indicators present.".to_string(),
            RiskLevel::Medium => "MONITOR: Proceed with caution. Additional verification recommended.".to_string(),
            RiskLevel::Low => "APPROVE: Low-risk claim. Standard processing acceptable.".to_string(),
        };
    }

    fn calculate_confidence(&mut self) {
        // Calculate confidence based on indicator strength and consistency
        let indicator_confidence: f64 = self.indicators.iter()
            .map(|indicator| indicator.confidence_score)
            .sum::<f64>() / self.indicators.len().max(1) as f64;

        let factor_consistency = self.calculate_factor_consistency();

        self.confidence = (indicator_confidence + factor_consistency) / 2.0;
    }

    fn calculate_factor_consistency(&self) -> f64 {
        // Calculate how consistent the risk factors are
        let scores: Vec<f64> = self.factor_contributions.values().cloned().collect();
        if scores.is_empty() {
            return 0.5;
        }

        let mean = scores.iter().sum::<f64>() / scores.len() as f64;
        let variance = scores.iter()
            .map(|score| (score - mean).powi(2))
            .sum::<f64>() / scores.len() as f64;

        // Lower variance = higher consistency = higher confidence
        1.0 - (variance.min(1.0)).sqrt()
    }
}

impl Default for FraudScore {
    fn default() -> Self {
        Self::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_fraud_score_calculation() {
        let mut score = FraudScore::new();
        let request = FraudScoringRequest {
            device_id: "device123".to_string(),
            customer_id: "customer456".to_string(),
            policy_id: Some("policy789".to_string()),
            claim_amount: Some(5000.0),
            claim_type: Some("theft".to_string()),
            claim_data: HashMap::from([
                ("policy_limit".to_string(), "6000".to_string()),
                ("days_since_policy_start".to_string(), "15".to_string()),
            ]),
            customer_history: HashMap::from([
                ("claim_count_12months".to_string(), "4".to_string()),
            ]),
            device_history: HashMap::from([
                ("imei_status".to_string(), "suspect".to_string()),
            ]),
            context: "claim_processing".to_string(),
        };

        score.calculate(&request).unwrap();

        assert!(score.overall_score > 0.0);
        assert!(!score.indicators.is_empty());
        assert!(!score.recommendation.is_empty());
        assert!(score.confidence > 0.0);
    }

    #[test]
    fn test_risk_level_determination() {
        let mut score = FraudScore::new();
        score.overall_score = 0.9;
        score.determine_risk_level();
        assert_eq!(score.risk_level, RiskLevel::Critical);

        score.overall_score = 0.1;
        score.determine_risk_level();
        assert_eq!(score.risk_level, RiskLevel::Low);
    }
}
