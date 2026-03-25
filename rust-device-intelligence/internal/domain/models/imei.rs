use crate::domain::models::ValidationResult;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use validator::Validate;

#[derive(Debug, Clone, Serialize, Deserialize, Validate)]
pub struct IMEI {
    #[validate(length(min = 14, max = 16))]
    pub value: String,
    pub tac: Option<String>,
    pub manufacturer: Option<String>,
    pub model: Option<String>,
    pub brand: Option<String>,
    pub device_type: Option<String>,
    pub manufacturing_date: Option<chrono::DateTime<chrono::Utc>>,
    pub specifications: HashMap<String, String>,
    pub validation_status: ValidationStatus,
    pub last_validated: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum ValidationStatus {
    Valid,
    Invalid,
    Suspect,
    Blacklisted,
    Unknown,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct IMEIValidationResult {
    pub imei: IMEI,
    pub is_valid: bool,
    pub validation_errors: Vec<String>,
    pub warnings: Vec<String>,
    pub risk_score: f64,
    pub risk_factors: Vec<String>,
    pub recommendations: Vec<String>,
    pub metadata: HashMap<String, String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TACInfo {
    pub tac: String,
    pub manufacturer: String,
    pub model: String,
    pub brand: String,
    pub device_type: String,
    pub specifications: HashMap<String, String>,
    pub manufacturing_date: Option<chrono::DateTime<chrono::Utc>>,
    pub allocation_date: chrono::DateTime<chrono::Utc>,
    pub status: TACStatus,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum TACStatus {
    Active,
    Withdrawn,
    Reserved,
    Unknown,
}

impl IMEI {
    pub fn new(value: String) -> Self {
        let now = chrono::Utc::now();
        Self {
            value: value.trim().to_string(),
            tac: None,
            manufacturer: None,
            model: None,
            brand: None,
            device_type: None,
            manufacturing_date: None,
            specifications: HashMap::new(),
            validation_status: ValidationStatus::Unknown,
            last_validated: now,
        }
    }

    pub fn validate(&self) -> ValidationResult<IMEIValidationResult> {
        let mut errors = Vec::new();
        let mut warnings = Vec::new();

        // Basic format validation
        if self.value.is_empty() {
            errors.push("IMEI cannot be empty".to_string());
        }

        if self.value.len() < 14 || self.value.len() > 16 {
            errors.push("IMEI must be 14-16 digits long".to_string());
        }

        // Check if all characters are digits
        if !self.value.chars().all(|c| c.is_ascii_digit()) {
            errors.push("IMEI must contain only digits".to_string());
        }

        // Luhn algorithm validation for 15-digit IMEIs
        if self.value.len() == 15 {
            if !self.is_valid_luhn() {
                errors.push("IMEI fails Luhn checksum validation".to_string());
            }
        }

        // Extract TAC if possible
        let tac = if self.value.len() >= 8 {
            Some(self.value[..8].to_string())
        } else {
            None
        };

        // Risk assessment
        let (risk_score, risk_factors) = self.assess_risk();

        // Generate recommendations
        let recommendations = self.generate_recommendations(&errors, risk_score);

        let result = IMEIValidationResult {
            imei: self.clone(),
            is_valid: errors.is_empty(),
            validation_errors: errors,
            warnings,
            risk_score,
            risk_factors,
            recommendations,
            metadata: self.generate_metadata(),
        };

        Ok(result)
    }

    fn is_valid_luhn(&self) -> bool {
        let digits: Vec<u32> = self.value.chars()
            .filter_map(|c| c.to_digit(10))
            .collect();

        if digits.len() != 15 {
            return false;
        }

        let mut sum = 0;
        let mut alternate = false;

        for &digit in digits.iter().rev() {
            let mut d = digit;
            if alternate {
                d *= 2;
                if d > 9 {
                    d -= 9;
                }
            }
            sum += d;
            alternate = !alternate;
        }

        sum % 10 == 0
    }

    fn assess_risk(&self) -> (f64, Vec<String>) {
        let mut risk_factors = Vec::new();
        let mut risk_score = 0.0;

        // Check for known fraudulent patterns
        if self.is_suspect_pattern() {
            risk_factors.push("Suspect IMEI pattern detected".to_string());
            risk_score += 0.3;
        }

        // Check length anomalies
        if self.value.len() != 15 {
            risk_factors.push("Non-standard IMEI length".to_string());
            risk_score += 0.1;
        }

        // Check for sequential digits
        if self.has_sequential_digits() {
            risk_factors.push("Sequential digits detected".to_string());
            risk_score += 0.2;
        }

        // Check for repeated digits
        if self.has_repeated_digits() {
            risk_factors.push("Repeated digits pattern".to_string());
            risk_score += 0.15;
        }

        // Clamp risk score between 0.0 and 1.0
        risk_score = risk_score.min(1.0).max(0.0);

        (risk_score, risk_factors)
    }

    fn is_suspect_pattern(&self) -> bool {
        // Common fraudulent IMEI patterns
        let suspect_patterns = [
            "00000000", // All zeros
            "11111111", // All ones
            "12345678", // Sequential
            "99999999", // All nines
        ];

        if let Some(tac) = &self.tac {
            suspect_patterns.contains(&tac.as_str())
        } else {
            false
        }
    }

    fn has_sequential_digits(&self) -> bool {
        let digits: Vec<char> = self.value.chars().collect();
        for window in digits.windows(4) {
            if window == ['1', '2', '3', '4'] ||
               window == ['2', '3', '4', '5'] ||
               window == ['3', '4', '5', '6'] ||
               window == ['4', '5', '6', '7'] ||
               window == ['5', '6', '7', '8'] ||
               window == ['6', '7', '8', '9'] {
                return true;
            }
        }
        false
    }

    fn has_repeated_digits(&self) -> bool {
        let digits: Vec<char> = self.value.chars().collect();
        for window in digits.windows(6) {
            if window.iter().all(|&c| c == window[0]) {
                return true;
            }
        }
        false
    }

    fn generate_recommendations(&self, errors: &[String], risk_score: f64) -> Vec<String> {
        let mut recommendations = Vec::new();

        if !errors.is_empty() {
            recommendations.push("IMEI validation failed - verify device authenticity".to_string());
        }

        if risk_score > 0.7 {
            recommendations.push("High-risk IMEI detected - recommend additional verification".to_string());
        } else if risk_score > 0.3 {
            recommendations.push("Medium-risk IMEI detected - monitor device activity closely".to_string());
        }

        if self.value.len() != 15 {
            recommendations.push("Consider IMEI format standardization for compliance".to_string());
        }

        recommendations
    }

    fn generate_metadata(&self) -> HashMap<String, String> {
        let mut metadata = HashMap::new();
        metadata.insert("validation_timestamp".to_string(), chrono::Utc::now().to_rfc3339());
        metadata.insert("imei_length".to_string(), self.value.len().to_string());
        metadata.insert("has_tac".to_string(), self.tac.is_some().to_string());
        metadata.insert("validation_status".to_string(), format!("{:?}", self.validation_status));
        metadata
    }

    pub fn update_validation_status(&mut self, status: ValidationStatus) {
        self.validation_status = status;
        self.last_validated = chrono::Utc::now();
    }
}

impl Default for IMEI {
    fn default() -> Self {
        Self::new(String::new())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_valid_imei_luhn() {
        let imei = IMEI::new("490154203237518".to_string());
        assert!(imei.is_valid_luhn());
    }

    #[test]
    fn test_invalid_imei_luhn() {
        let imei = IMEI::new("490154203237519".to_string());
        assert!(!imei.is_valid_luhn());
    }

    #[test]
    fn test_imei_validation() {
        let imei = IMEI::new("490154203237518".to_string());
        let result = imei.validate().unwrap();
        assert!(result.is_valid);
        assert!(result.validation_errors.is_empty());
    }

    #[test]
    fn test_empty_imei_validation() {
        let imei = IMEI::new("".to_string());
        let result = imei.validate().unwrap();
        assert!(!result.is_valid);
        assert!(!result.validation_errors.is_empty());
    }

    #[test]
    fn test_suspect_pattern_detection() {
        let imei = IMEI {
            value: "00000000123456".to_string(),
            tac: Some("00000000".to_string()),
            ..Default::default()
        };
        assert!(imei.is_suspect_pattern());
    }

    #[test]
    fn test_sequential_digits_detection() {
        let imei = IMEI::new("12345678901234".to_string());
        assert!(imei.has_sequential_digits());
    }

    #[test]
    fn test_repeated_digits_detection() {
        let imei = IMEI::new("11111111111111".to_string());
        assert!(imei.has_repeated_digits());
    }
}
