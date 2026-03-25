use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RiskAssessment {
    pub entity_id: String,
    pub entity_type: RiskEntityType,
    pub overall_score: f64,
    pub risk_level: RiskLevel,
    pub risk_factors: Vec<RiskFactor>,
    pub mitigation_actions: Vec<String>,
    pub assessment_date: chrono::DateTime<chrono::Utc>,
    pub valid_until: chrono::DateTime<chrono::Utc>,
    pub assessor: String,
    pub confidence_score: f64,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum RiskEntityType {
    Device,
    Customer,
    Policy,
    Claim,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RiskFactor {
    pub id: String,
    pub category: RiskCategory,
    pub severity: RiskSeverity,
    pub description: String,
    pub score: f64,
    pub evidence: Vec<String>,
    pub detected_at: chrono::DateTime<chrono::Utc>,
    pub expires_at: Option<chrono::DateTime<chrono::Utc>>,
    pub metadata: std::collections::HashMap<String, String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum RiskCategory {
    DeviceIntegrity,
    CustomerBehavior,
    ClaimPatterns,
    TransactionAnomalies,
    GeographicRisk,
    TemporalPatterns,
    NetworkRisk,
    AuthenticationRisk,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum RiskSeverity {
    Low,
    Medium,
    High,
    Critical,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RiskTrend {
    pub entity_id: String,
    pub trend_direction: TrendDirection,
    pub magnitude: f64,
    pub period_days: i64,
    pub confidence: f64,
    pub start_date: chrono::DateTime<chrono::Utc>,
    pub end_date: chrono::DateTime<chrono::Utc>,
    pub factors: Vec<RiskFactor>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum TrendDirection {
    Improving,
    Stable,
    Deteriorating,
    Volatile,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RiskThreshold {
    pub category: RiskCategory,
    pub low_threshold: f64,
    pub medium_threshold: f64,
    pub high_threshold: f64,
    pub critical_threshold: f64,
    pub last_updated: chrono::DateTime<chrono::Utc>,
}

impl RiskAssessment {
    pub fn new(entity_id: String, entity_type: RiskEntityType) -> Self {
        let now = chrono::Utc::now();
        Self {
            entity_id,
            entity_type,
            overall_score: 0.0,
            risk_level: RiskLevel::Low,
            risk_factors: Vec::new(),
            mitigation_actions: Vec::new(),
            assessment_date: now,
            valid_until: now + chrono::Duration::days(30),
            assessor: "device-intelligence-engine".to_string(),
            confidence_score: 0.0,
        }
    }

    pub fn add_factor(&mut self, factor: RiskFactor) {
        self.risk_factors.push(factor);
        self.recalculate_score();
    }

    pub fn remove_expired_factors(&mut self) {
        let now = chrono::Utc::now();
        self.risk_factors.retain(|factor| {
            factor.expires_at.map_or(true, |expires| expires > now)
        });
        self.recalculate_score();
    }

    pub fn recalculate_score(&mut self) {
        if self.risk_factors.is_empty() {
            self.overall_score = 0.0;
            self.risk_level = RiskLevel::Low;
            return;
        }

        // Calculate weighted score based on severity and recency
        let mut total_weighted_score = 0.0;
        let mut total_weight = 0.0;

        for factor in &self.risk_factors {
            let severity_weight = match factor.severity {
                RiskSeverity::Low => 0.25,
                RiskSeverity::Medium => 0.5,
                RiskSeverity::High => 0.75,
                RiskSeverity::Critical => 1.0,
            };

            // Recency weight: newer factors have higher weight
            let age_days = (chrono::Utc::now() - factor.detected_at).num_days() as f64;
            let recency_weight = if age_days <= 7.0 {
                1.0
            } else if age_days <= 30.0 {
                0.8
            } else if age_days <= 90.0 {
                0.6
            } else {
                0.4
            };

            let weight = severity_weight * recency_weight;
            total_weighted_score += factor.score * weight;
            total_weight += weight;
        }

        self.overall_score = if total_weight > 0.0 {
            (total_weighted_score / total_weight).min(1.0)
        } else {
            0.0
        };

        // Determine risk level
        self.risk_level = match self.overall_score {
            score if score >= 0.8 => RiskLevel::Critical,
            score if score >= 0.6 => RiskLevel::High,
            score if score >= 0.4 => RiskLevel::Medium,
            _ => RiskLevel::Low,
        };

        // Calculate confidence based on factor consistency and count
        self.confidence_score = self.calculate_confidence();
    }

    fn calculate_confidence(&self) -> f64 {
        if self.risk_factors.is_empty() {
            return 0.0;
        }

        let factor_count = self.risk_factors.len() as f64;

        // More factors = higher confidence (up to a point)
        let count_confidence = if factor_count >= 5.0 {
            1.0
        } else {
            factor_count / 5.0
        };

        // Check factor score consistency
        let scores: Vec<f64> = self.risk_factors.iter().map(|f| f.score).collect();
        let mean = scores.iter().sum::<f64>() / scores.len() as f64;
        let variance = scores.iter()
            .map(|score| (score - mean).powi(2))
            .sum::<f64>() / scores.len() as f64;

        let consistency_confidence = 1.0 - variance.sqrt().min(1.0);

        (count_confidence + consistency_confidence) / 2.0
    }

    pub fn generate_mitigation_actions(&mut self) {
        self.mitigation_actions.clear();

        match self.risk_level {
            RiskLevel::Critical => {
                self.mitigation_actions.push("IMMEDIATE: Suspend all transactions and claims".to_string());
                self.mitigation_actions.push("URGENT: Conduct forensic investigation".to_string());
                self.mitigation_actions.push("CRITICAL: Notify compliance and legal teams".to_string());
            }
            RiskLevel::High => {
                self.mitigation_actions.push("HIGH: Require additional verification for all transactions".to_string());
                self.mitigation_actions.push("HIGH: Implement enhanced monitoring".to_string());
                self.mitigation_actions.push("HIGH: Schedule manual review".to_string());
            }
            RiskLevel::Medium => {
                self.mitigation_actions.push("MEDIUM: Add to watchlist for closer monitoring".to_string());
                self.mitigation_actions.push("MEDIUM: Require secondary verification".to_string());
            }
            RiskLevel::Low => {
                self.mitigation_actions.push("LOW: Continue standard monitoring".to_string());
            }
        }

        // Add category-specific actions
        for factor in &self.risk_factors {
            match factor.category {
                RiskCategory::DeviceIntegrity => {
                    self.mitigation_actions.push("DEVICE: Verify device authenticity and IMEI status".to_string());
                }
                RiskCategory::CustomerBehavior => {
                    self.mitigation_actions.push("CUSTOMER: Review customer history and behavior patterns".to_string());
                }
                RiskCategory::ClaimPatterns => {
                    self.mitigation_actions.push("CLAIM: Analyze claim patterns and frequency".to_string());
                }
                RiskCategory::TransactionAnomalies => {
                    self.mitigation_actions.push("TRANSACTION: Implement transaction monitoring and limits".to_string());
                }
                _ => {}
            }
        }
    }

    pub fn is_expired(&self) -> bool {
        chrono::Utc::now() > self.valid_until
    }

    pub fn extend_validity(&mut self, days: i64) {
        self.valid_until = chrono::Utc::now() + chrono::Duration::days(days);
    }
}

impl RiskFactor {
    pub fn new(category: RiskCategory, severity: RiskSeverity, description: String, score: f64) -> Self {
        Self {
            id: uuid::Uuid::new_v4().to_string(),
            category,
            severity,
            description,
            score: score.min(1.0).max(0.0),
            evidence: Vec::new(),
            detected_at: chrono::Utc::now(),
            expires_at: Some(chrono::Utc::now() + chrono::Duration::days(90)),
            metadata: std::collections::HashMap::new(),
        }
    }

    pub fn add_evidence(&mut self, evidence: String) {
        self.evidence.push(evidence);
    }

    pub fn is_expired(&self) -> bool {
        self.expires_at.map_or(false, |expires| chrono::Utc::now() > expires)
    }
}

impl Default for RiskThreshold {
    fn default() -> Self {
        Self {
            category: RiskCategory::DeviceIntegrity,
            low_threshold: 0.2,
            medium_threshold: 0.4,
            high_threshold: 0.7,
            critical_threshold: 0.9,
            last_updated: chrono::Utc::now(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_risk_assessment_creation() {
        let assessment = RiskAssessment::new("device123".to_string(), RiskEntityType::Device);
        assert_eq!(assessment.entity_id, "device123");
        assert_eq!(assessment.risk_level, RiskLevel::Low);
        assert!(assessment.risk_factors.is_empty());
    }

    #[test]
    fn test_risk_factor_creation() {
        let factor = RiskFactor::new(
            RiskCategory::DeviceIntegrity,
            RiskSeverity::High,
            "Test risk factor".to_string(),
            0.8,
        );
        assert_eq!(factor.severity, RiskSeverity::High);
        assert_eq!(factor.score, 0.8);
    }

    #[test]
    fn test_score_recalculation() {
        let mut assessment = RiskAssessment::new("device123".to_string(), RiskEntityType::Device);

        let factor1 = RiskFactor::new(
            RiskCategory::DeviceIntegrity,
            RiskSeverity::High,
            "High risk factor".to_string(),
            0.8,
        );

        let factor2 = RiskFactor::new(
            RiskCategory::CustomerBehavior,
            RiskSeverity::Medium,
            "Medium risk factor".to_string(),
            0.4,
        );

        assessment.add_factor(factor1);
        assessment.add_factor(factor2);

        assert!(assessment.overall_score > 0.0);
        assert!(!assessment.risk_factors.is_empty());
    }
}
