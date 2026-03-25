use crate::domain::models::*;
use crate::domain::ports::*;
use crate::infrastructure::config::Config;
use async_trait::async_trait;
use sqlx::postgres::PgPool;
use std::collections::HashMap;

pub struct PostgresImeiRepository {
    pool: PgPool,
}

impl PostgresImeiRepository {
    pub async fn new(config: &Config) -> ValidationResult<Self> {
        if !config.database.enabled {
            return Err("Database not enabled".into());
        }

        let database_url = format!(
            "postgresql://{}:{}@{}:{}/{}?sslmode={}",
            config.database.user,
            config.database.password,
            config.database.host,
            config.database.port,
            config.database.name,
            config.database.ssl_mode
        );

        let pool = PgPool::connect(&database_url).await
            .map_err(|e| format!("Failed to connect to database: {}", e))?;

        Ok(Self { pool })
    }
}

#[async_trait]
impl ImeiRepository for PostgresImeiRepository {
    async fn is_blacklisted(&self, imei: &str) -> ValidationResult<bool> {
        // Check if IMEI exists in devices_hybrid and check risk_data for blacklisting
        let result = sqlx::query_scalar!(
            r#"
            SELECT EXISTS(
                SELECT 1 FROM devices_hybrid
                WHERE imei = $1
                AND deleted_at IS NULL
                AND (
                    risk_data->>'blacklisted' = 'true'
                    OR risk_data->>'blacklist_status' = 'blacklisted'
                    OR status = 'blacklisted'
                )
            )
            "#,
            imei
        )
        .fetch_one(&self.pool)
        .await
        .unwrap_or(false);

        Ok(result)
    }

    async fn save_history_entry(&self, _imei: &str, _entry: &imei::ImeiHistoryEntry) -> ValidationResult<()> {
        // READ-ONLY: We don't modify history in this implementation
        // History is managed by the main Go application
        Ok(())
    }

    async fn get_history(&self, imei: &str, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<Vec<imei::ImeiHistoryEntry>> {
        // For now, return empty history as this would require additional tables
        // The Go system manages device history separately
        Ok(Vec::new())
    }

    async fn get_device_info(&self, imei: &str) -> ValidationResult<Option<imei::DeviceInfo>> {
        // COMPREHENSIVE QUERY: Join across ALL relevant device intelligence tables
        // This ensures robust device analysis by accessing every relevant data table
        let row = sqlx::query!(
            r#"
            SELECT
                -- CORE DEVICE DATA (devices_hybrid)
                dh.id, dh.manufacturer, dh.model, dh.category, dh.specifications,
                dh.insurance_data, dh.risk_data, dh.created_at,

                -- VERIFICATION & COMPLIANCE (device_verifications, device_compliance_status)
                dv.verification_status, dv.blacklist_status, dv.imei_verified_at,
                dcs.compliance_status, dcs.security_score, dcs.last_compliance_check,

                -- FRAUD DETECTION (device_fraud_patterns)
                dfp.fraud_score, dfp.fraud_level, dfp.last_fraud_check,
                dfp.anomaly_count, dfp.suspicious_patterns,

                -- IOT CONNECTIVITY (iot_connections)
                COALESCE((
                    SELECT status FROM iot_connections
                    WHERE device_id = dh.id
                    ORDER BY last_heartbeat DESC LIMIT 1
                ), 'disconnected') as iot_status,

                COALESCE((
                    SELECT last_heartbeat FROM iot_connections
                    WHERE device_id = dh.id
                    ORDER BY last_heartbeat DESC LIMIT 1
                ), dh.created_at) as last_iot_heartbeat,

                (SELECT COUNT(*) FROM iot_connections WHERE device_id = dh.id) as total_connections,

                -- PREDICTIVE MAINTENANCE (predictive_maintenance_alerts, device_health_scores)
                (SELECT COUNT(*) FROM predictive_maintenance_alerts
                 WHERE device_id = dh.id AND status = 'active') as active_predictive_alerts,

                (SELECT AVG(health_score) FROM device_health_scores
                 WHERE device_id = dh.id) as avg_health_score,

                (SELECT MAX(last_calculated) FROM device_health_scores
                 WHERE device_id = dh.id) as last_health_check,

                -- REAL-TIME MONITORING (device_monitoring_sessions, device_real_time_metrics)
                dms.status as monitoring_status, dms.last_metric_at,
                (SELECT COUNT(*) FROM device_live_alerts
                 WHERE device_id = dh.id AND status = 'active') as active_live_alerts,

                -- BUSINESS INTELLIGENCE (device_customer_lifetime_value, device_usage_patterns)
                dclv.customer_value_score, dclv.churn_risk,
                dup.avg_daily_usage_hours, dup.usage_score, dup.behavior_score,

                -- NETWORK ANALYSIS (device_network_profiles, device_network_activity)
                dnp.data_usage_mb, dnp.connectivity_score, dnp.signal_strength_avg,
                (SELECT COUNT(*) FROM device_network_activity
                 WHERE device_id = dh.id AND created_at >= NOW() - INTERVAL '30 days') as recent_network_events,

                -- WARRANTY & SERVICE (device_warranties, device_service_providers)
                dw.warranty_status, dw.expires_at as warranty_expires_at, dw.coverage_type,
                (SELECT COUNT(*) FROM device_service_providers WHERE device_id = dh.id) as service_providers_count,

                -- FINANCIAL ANALYSIS (device_financials, device_depreciation_curves)
                dfd.current_value, dfd.depreciation_rate,
                ddc.estimated_value as depreciation_value,

                -- INSURANCE HISTORY (device_claim_history, device_premium_calculations)
                (SELECT COUNT(*) FROM device_claim_history WHERE device_id = dh.id) as total_claims,
                (SELECT MAX(created_at) FROM device_claim_history WHERE device_id = dh.id) as last_claim_date,
                (SELECT AVG(amount) FROM device_claim_history WHERE device_id = dh.id AND status = 'approved') as avg_claim_amount,
                (SELECT AVG(premium_amount) FROM device_premium_calculations WHERE device_id = dh.id) as avg_premium,

                -- LOCATION TRACKING (device_location_history)
                (SELECT COUNT(*) FROM device_location_history
                 WHERE device_id = dh.id AND created_at >= NOW() - INTERVAL '30 days') as recent_locations,
                (SELECT COUNT(DISTINCT location_type) FROM device_location_history
                 WHERE device_id = dh.id) as unique_location_types,

                -- SECURITY & PRIVACY (device_security_audit, device_privacy)
                dsa.security_score, dsa.last_audit_date,
                dp.privacy_score, dp.data_sharing_consent,

                -- QUALITY & PERFORMANCE (device_performance_metrics, device_quality_metrics)
                dpm.battery_health_score, dpm.performance_score,
                dqm.quality_score, dqm.defect_count,

                -- SUSTAINABILITY (device_carbon_footprint, device_recycling_score)
                dcf.carbon_footprint_kg, dcf.energy_efficiency_score,
                drs.recycling_score, drs.environmental_impact,

                -- FAMILY & GROUP (device_family_groups)
                (SELECT COUNT(*) FROM device_family_groups WHERE device_id = dh.id) as family_groups_count,

                -- RENTAL & FINANCING (device_rentals, device_financings)
                (SELECT COUNT(*) FROM device_rentals WHERE device_id = dh.id AND status = 'active') as active_rentals,
                (SELECT COUNT(*) FROM device_financings WHERE device_id = dh.id AND status = 'active') as active_financings

            FROM devices_hybrid dh

            -- LEFT JOINS for comprehensive device intelligence across ALL related tables
            LEFT JOIN device_verifications dv ON dv.device_id = dh.id
            LEFT JOIN device_compliance_status dcs ON dcs.device_id = dh.id
            LEFT JOIN device_fraud_patterns dfp ON dfp.device_id = dh.id
            LEFT JOIN device_monitoring_sessions dms ON dms.device_id = dh.id AND dms.status = 'active'
            LEFT JOIN device_customer_lifetime_value dclv ON dclv.device_id = dh.id
            LEFT JOIN device_usage_patterns dup ON dup.device_id = dh.id
            LEFT JOIN device_network_profiles dnp ON dnp.device_id = dh.id
            LEFT JOIN device_warranties dw ON dw.device_id = dh.id AND dw.status = 'active'
            LEFT JOIN device_financials dfd ON dfd.device_id = dh.id
            LEFT JOIN device_depreciation_curves ddc ON ddc.device_id = dh.id
            LEFT JOIN device_security_audit dsa ON dsa.device_id = dh.id
            LEFT JOIN device_privacy dp ON dp.device_id = dh.id
            LEFT JOIN device_performance_metrics dpm ON dpm.device_id = dh.id
            LEFT JOIN device_quality_metrics dqm ON dqm.device_id = dh.id
            LEFT JOIN device_carbon_footprint dcf ON dcf.device_id = dh.id
            LEFT JOIN device_recycling_score drs ON drs.device_id = dh.id

            WHERE dh.imei = $1
            AND dh.deleted_at IS NULL
            AND dh.status = 'active'
            "#,
            imei
        )
        .fetch_optional(&self.pool)
        .await?;

        match row {
            Some(r) => {
                // Extract TAC from IMEI (first 8 digits)
                let tac = if imei.len() >= 8 {
                    imei[..8].to_string()
                } else {
                    imei.to_string()
                };

                // Build comprehensive specifications map from ALL data sources
                let mut specifications = HashMap::new();

                // === CORE DEVICE SPECIFICATIONS ===
                if let Some(specs) = r.specifications {
                    // Hardware specifications
                    if let Some(ram) = specs.get("ram").and_then(|v| v.as_i64()) {
                        specifications.insert("ram_gb".to_string(), ram.to_string());
                    }
                    if let Some(storage) = specs.get("storage_capacity").and_then(|v| v.as_i64()) {
                        specifications.insert("storage_gb".to_string(), storage.to_string());
                    }
                    if let Some(os) = specs.get("operating_system").and_then(|v| v.as_str()) {
                        specifications.insert("os".to_string(), os.to_string());
                    }
                    if let Some(os_version) = specs.get("os_version").and_then(|v| v.as_str()) {
                        specifications.insert("os_version".to_string(), os_version.to_string());
                    }
                    if let Some(screen_size) = specs.get("screen_size").and_then(|v| v.as_f64()) {
                        specifications.insert("screen_size_inches".to_string(), screen_size.to_string());
                    }
                    if let Some(water_resistance) = specs.get("water_resistance").and_then(|v| v.as_str()) {
                        specifications.insert("water_resistance".to_string(), water_resistance.to_string());
                    }
                    if let Some(biometric) = specs.get("biometric_type").and_then(|v| v.as_str()) {
                        specifications.insert("biometric_type".to_string(), biometric.to_string());
                    }
                    if let Some(color) = specs.get("color").and_then(|v| v.as_str()) {
                        specifications.insert("color".to_string(), color.to_string());
                    }
                }

                // === VERIFICATION & COMPLIANCE DATA ===
                if let Some(verification_status) = r.verification_status {
                    specifications.insert("verification_status".to_string(), verification_status);
                }
                if let Some(blacklist_status) = r.blacklist_status {
                    specifications.insert("blacklist_status".to_string(), blacklist_status);
                }
                if let Some(compliance_status) = r.compliance_status {
                    specifications.insert("compliance_status".to_string(), compliance_status);
                }

                // === FRAUD & RISK ANALYSIS ===
                if let Some(fraud_score) = r.fraud_score {
                    specifications.insert("fraud_score".to_string(), fraud_score.to_string());
                }
                if let Some(fraud_level) = r.fraud_level {
                    specifications.insert("fraud_level".to_string(), fraud_level);
                }
                if let Some(anomaly_count) = r.anomaly_count {
                    specifications.insert("anomaly_count".to_string(), anomaly_count.to_string());
                }
                if let Some(suspicious_patterns) = r.suspicious_patterns {
                    specifications.insert("suspicious_patterns".to_string(), suspicious_patterns.to_string());
                }

                // === IOT & CONNECTIVITY ===
                if let Some(iot_status) = r.iot_status {
                    specifications.insert("iot_connection_status".to_string(), iot_status);
                }
                if let Some(total_connections) = r.total_connections {
                    specifications.insert("total_iot_connections".to_string(), total_connections.to_string());
                }

                // === PREDICTIVE MAINTENANCE & HEALTH ===
                if let Some(active_predictive_alerts) = r.active_predictive_alerts {
                    specifications.insert("active_predictive_alerts".to_string(), active_predictive_alerts.to_string());
                }
                if let Some(avg_health_score) = r.avg_health_score {
                    specifications.insert("average_health_score".to_string(), avg_health_score.to_string());
                }
                if let Some(battery_health_score) = r.battery_health_score {
                    specifications.insert("battery_health_score".to_string(), battery_health_score.to_string());
                }
                if let Some(performance_score) = r.performance_score {
                    specifications.insert("performance_score".to_string(), performance_score.to_string());
                }

                // === REAL-TIME MONITORING ===
                if let Some(monitoring_status) = r.monitoring_status {
                    specifications.insert("monitoring_status".to_string(), monitoring_status);
                }
                if let Some(active_live_alerts) = r.active_live_alerts {
                    specifications.insert("active_live_alerts".to_string(), active_live_alerts.to_string());
                }

                // === BUSINESS INTELLIGENCE ===
                if let Some(customer_value_score) = r.customer_value_score {
                    specifications.insert("customer_value_score".to_string(), customer_value_score.to_string());
                }
                if let Some(churn_risk) = r.churn_risk {
                    specifications.insert("churn_risk".to_string(), churn_risk.to_string());
                }
                if let Some(behavior_score) = r.behavior_score {
                    specifications.insert("behavior_score".to_string(), behavior_score.to_string());
                }
                if let Some(usage_score) = r.usage_score {
                    specifications.insert("usage_score".to_string(), usage_score.to_string());
                }
                if let Some(avg_daily_usage_hours) = r.avg_daily_usage_hours {
                    specifications.insert("avg_daily_usage_hours".to_string(), avg_daily_usage_hours.to_string());
                }

                // === NETWORK ANALYSIS ===
                if let Some(data_usage_mb) = r.data_usage_mb {
                    specifications.insert("monthly_data_usage_mb".to_string(), data_usage_mb.to_string());
                }
                if let Some(connectivity_score) = r.connectivity_score {
                    specifications.insert("connectivity_score".to_string(), connectivity_score.to_string());
                }
                if let Some(signal_strength_avg) = r.signal_strength_avg {
                    specifications.insert("average_signal_strength".to_string(), signal_strength_avg.to_string());
                }
                if let Some(recent_network_events) = r.recent_network_events {
                    specifications.insert("recent_network_events".to_string(), recent_network_events.to_string());
                }

                // === WARRANTY & SERVICE ===
                if let Some(warranty_status) = r.warranty_status {
                    specifications.insert("warranty_status".to_string(), warranty_status);
                }
                if let Some(coverage_type) = r.coverage_type {
                    specifications.insert("warranty_coverage_type".to_string(), coverage_type);
                }
                if let Some(service_providers_count) = r.service_providers_count {
                    specifications.insert("service_providers_count".to_string(), service_providers_count.to_string());
                }

                // === FINANCIAL ANALYSIS ===
                if let Some(current_value) = r.current_value {
                    specifications.insert("current_market_value".to_string(), current_value.to_string());
                }
                if let Some(depreciation_rate) = r.depreciation_rate {
                    specifications.insert("depreciation_rate".to_string(), depreciation_rate.to_string());
                }
                if let Some(depreciation_value) = r.depreciation_value {
                    specifications.insert("depreciation_estimated_value".to_string(), depreciation_value.to_string());
                }

                // === INSURANCE HISTORY ===
                if let Some(total_claims) = r.total_claims {
                    specifications.insert("total_claim_history".to_string(), total_claims.to_string());
                }
                if let Some(avg_claim_amount) = r.avg_claim_amount {
                    specifications.insert("average_claim_amount".to_string(), avg_claim_amount.to_string());
                }
                if let Some(avg_premium) = r.avg_premium {
                    specifications.insert("average_premium".to_string(), avg_premium.to_string());
                }

                // === LOCATION TRACKING ===
                if let Some(recent_locations) = r.recent_locations {
                    specifications.insert("recent_location_updates".to_string(), recent_locations.to_string());
                }
                if let Some(unique_location_types) = r.unique_location_types {
                    specifications.insert("unique_location_types".to_string(), unique_location_types.to_string());
                }

                // === SECURITY & PRIVACY ===
                if let Some(security_score) = r.security_score {
                    specifications.insert("security_score".to_string(), security_score.to_string());
                }
                if let Some(privacy_score) = r.privacy_score {
                    specifications.insert("privacy_score".to_string(), privacy_score.to_string());
                }
                if let Some(data_sharing_consent) = r.data_sharing_consent {
                    specifications.insert("data_sharing_consent".to_string(), data_sharing_consent.to_string());
                }

                // === QUALITY METRICS ===
                if let Some(quality_score) = r.quality_score {
                    specifications.insert("quality_score".to_string(), quality_score.to_string());
                }
                if let Some(defect_count) = r.defect_count {
                    specifications.insert("defect_count".to_string(), defect_count.to_string());
                }

                // === SUSTAINABILITY ===
                if let Some(carbon_footprint_kg) = r.carbon_footprint_kg {
                    specifications.insert("carbon_footprint_kg".to_string(), carbon_footprint_kg.to_string());
                }
                if let Some(energy_efficiency_score) = r.energy_efficiency_score {
                    specifications.insert("energy_efficiency_score".to_string(), energy_efficiency_score.to_string());
                }
                if let Some(recycling_score) = r.recycling_score {
                    specifications.insert("recycling_score".to_string(), recycling_score.to_string());
                }
                if let Some(environmental_impact) = r.environmental_impact {
                    specifications.insert("environmental_impact".to_string(), environmental_impact);
                }

                // === GROUP & RELATIONSHIPS ===
                if let Some(family_groups_count) = r.family_groups_count {
                    specifications.insert("family_groups_count".to_string(), family_groups_count.to_string());
                }
                if let Some(active_rentals) = r.active_rentals {
                    specifications.insert("active_rentals".to_string(), active_rentals.to_string());
                }
                if let Some(active_financings) = r.active_financings {
                    specifications.insert("active_financings".to_string(), active_financings.to_string());
                }

                // === TEMPORAL DATA ===
                if let Some(last_claim_date) = r.last_claim_date {
                    specifications.insert("last_claim_date".to_string(), last_claim_date.to_string());
                }
                if let Some(last_metric_at) = r.last_metric_at {
                    specifications.insert("last_monitoring_metric".to_string(), last_metric_at.to_string());
                }
                if let Some(last_fraud_check) = r.last_fraud_check {
                    specifications.insert("last_fraud_check".to_string(), last_fraud_check.to_string());
                }
                if let Some(last_compliance_check) = r.last_compliance_check {
                    specifications.insert("last_compliance_check".to_string(), last_compliance_check.to_string());
                }
                if let Some(imei_verified_at) = r.imei_verified_at {
                    specifications.insert("imei_verified_at".to_string(), imei_verified_at.to_string());
                }
                if let Some(last_audit_date) = r.last_audit_date {
                    specifications.insert("last_security_audit".to_string(), last_audit_date.to_string());
                }
                if let Some(last_health_check) = r.last_health_check {
                    specifications.insert("last_health_check".to_string(), last_health_check.to_string());
                }
                if let Some(warranty_expires_at) = r.warranty_expires_at {
                    specifications.insert("warranty_expires_at".to_string(), warranty_expires_at.to_string());
                }

                let device_info = imei::DeviceInfo {
                    imei: imei.to_string(),
                    tac,
                    manufacturer: r.manufacturer.unwrap_or_default(),
                    model: r.model.unwrap_or_default(),
                    brand: r.manufacturer.unwrap_or_default(),
                    device_type: r.category.unwrap_or_else(|| "unknown".to_string()),
                    manufacturing_date: Some(r.created_at.into()),
                    specifications,
                };

                Ok(Some(device_info))
            }
            None => Ok(None),
        }
    }

    async fn save_device_info(&self, _imei: &str, _info: &imei::DeviceInfo) -> ValidationResult<()> {
        // READ-ONLY: We don't modify device info in this implementation
        // Device info is managed by the main Go application
        Ok(())
    }
}

pub struct PostgresFraudRepository {
    config: Config,
}

impl PostgresFraudRepository {
    pub async fn new(config: &Config) -> ValidationResult<Self> {
        if !config.database.enabled {
            return Err("Database not enabled".into());
        }

        let database_url = format!(
            "postgresql://{}:{}@{}:{}/{}?sslmode={}",
            config.database.user,
            config.database.password,
            config.database.host,
            config.database.port,
            config.database.name,
            config.database.ssl_mode
        );

        let pool = PgPool::connect(&database_url).await
            .map_err(|e| format!("Failed to connect to database: {}", e))?;

        Ok(Self { pool })
    }
}

#[async_trait]
impl FraudRepository for PostgresFraudRepository {
    async fn save_fraud_score(&self, _score: &fraud::FraudScore) -> ValidationResult<String> {
        // READ-ONLY: We don't save fraud scores in this implementation
        // Fraud scoring results are managed by the main Go application
        Ok(uuid::Uuid::new_v4().to_string())
    }

    async fn get_fraud_history(&self, entity_id: &str, entity_type: &str, limit: usize) -> ValidationResult<Vec<fraud::FraudScore>> {
        match entity_type {
            "device" => {
                // Get device risk data from devices_hybrid
                let device_rows = sqlx::query!(
                    r#"
                    SELECT
                        id, imei, risk_score, risk_data, updated_at, owner_id
                    FROM devices_hybrid
                    WHERE id = $1::uuid
                    AND deleted_at IS NULL
                    "#,
                    entity_id
                )
                .fetch_optional(&self.pool)
                .await?;

                let mut scores = Vec::new();

                if let Some(device_row) = device_rows {
                    // Create fraud score from device risk data
                    if let Some(risk_score) = device_row.risk_score {
                        let mut factor_contributions = HashMap::new();
                        let mut indicators = Vec::new();

                        // Analyze risk_data for detailed factors
                        if let Some(risk_data) = device_row.risk_data {
                            if let Some(factors) = risk_data.get("risk_factors").and_then(|v| v.as_array()) {
                                for factor in factors {
                                    if let Some(factor_str) = factor.as_str() {
                                        indicators.push(fraud::FraudIndicator {
                                            indicator_type: "risk_factor".to_string(),
                                            description: factor_str.to_string(),
                                            severity: fraud::RiskLevel::Medium,
                                            confidence: 0.7,
                                        });
                                    }
                                }
                            }
                        }

                        // Get policy and claims history for this device
                        if let Some(owner_id) = device_row.owner_id {
                            // Query policy history
                            let policy_count = sqlx::query_scalar!(
                                "SELECT COUNT(*) FROM policies WHERE device_id = $1::uuid AND status IN ('active', 'expired', 'cancelled')",
                                device_row.id
                            )
                            .fetch_one(&self.pool)
                            .await
                            .unwrap_or(0);

                            // Query claims history for this device
                            let claims_count = sqlx::query_scalar!(
                                "SELECT COUNT(*) FROM claims WHERE device_id = $1::uuid",
                                device_row.id
                            )
                            .fetch_one(&self.pool)
                            .await
                            .unwrap_or(0);

                            // Query customer claims history (across all devices)
                            let customer_claims_count = sqlx::query_scalar!(
                                "SELECT COUNT(*) FROM claims c JOIN policies p ON c.policy_id = p.policy_id WHERE p.customer_id = $1::uuid",
                                owner_id
                            )
                            .fetch_one(&self.pool)
                            .await
                            .unwrap_or(0);

                            // Add policy and claims factors
                            factor_contributions.insert("device_policy_count".to_string(), policy_count as f64 * 0.1);
                            factor_contributions.insert("device_claims_count".to_string(), claims_count as f64 * 0.3);
                            factor_contributions.insert("customer_total_claims".to_string(), customer_claims_count as f64 * 0.2);

                            // Add indicators based on history
                            if claims_count > 2 {
                                indicators.push(fraud::FraudIndicator {
                                    indicator_type: "claims_history".to_string(),
                                    severity: fraud::Severity::High,
                                    description: format!("Device has {} previous claims", claims_count),
                                    confidence_score: 0.9,
                                    metadata: HashMap::new(),
                                });
                            }

                            if customer_claims_count > 5 {
                                indicators.push(fraud::FraudIndicator {
                                    indicator_type: "customer_history".to_string(),
                                    description: format!("Customer has {} total claims across devices", customer_claims_count),
                                    severity: fraud::Severity::Critical,
                                    confidence_score: 0.95,
                                    metadata: HashMap::new(),
                                });
                            }
                        }

                        scores.push(fraud::FraudScore {
                            overall_score: (risk_score as f64 / 100.0).min(1.0), // Convert to 0-1 scale
                            risk_level: if risk_score > 80.0 {
                                fraud::RiskLevel::Critical
                            } else if risk_score > 60.0 {
                                fraud::RiskLevel::High
                            } else if risk_score > 30.0 {
                                fraud::RiskLevel::Medium
                            } else {
                                fraud::RiskLevel::Low
                            },
                            factor_contributions,
                            indicators,
                            recommendation: self.generate_fraud_recommendation(risk_score as f64, &indicators),
                            confidence: 0.85,
                            calculated_at: device_row.updated_at.into(),
                            model_version: "database_enhanced_v1.0".to_string(),
                        });
                    }
                }

                // Limit results as requested
                if scores.len() > limit {
                    scores.truncate(limit);
                }

                Ok(scores)
            }
            "customer" => {
                // Get customer fraud history
                let customer_rows = sqlx::query!(
                    r#"
                    SELECT
                        customer_id, customer_number, email, created_at
                    FROM customers
                    WHERE customer_id = $1::uuid
                    "#,
                    entity_id
                )
                .fetch_optional(&self.pool)
                .await?;

                if let Some(customer_row) = customer_rows {
                    // Get all policies for this customer
                    let policies = sqlx::query!(
                        r#"
                        SELECT policy_id, device_id, status, risk_score, fraud_risk_score, created_at
                        FROM policies
                        WHERE customer_id = $1::uuid
                        ORDER BY created_at DESC
                        LIMIT $2
                        "#,
                        customer_row.customer_id,
                        limit as i64
                    )
                    .fetch_all(&self.pool)
                    .await?;

                    let mut scores = Vec::new();

                    for policy in policies {
                        let mut factor_contributions = HashMap::new();
                        let mut indicators = Vec::new();

                        // Base risk from policy
                        let base_risk = policy.risk_score.unwrap_or(25.0) as f64;
                        let fraud_risk = policy.fraud_risk_score.unwrap_or(0.1) as f64;

                        factor_contributions.insert("policy_risk_score".to_string(), base_risk / 100.0);
                        factor_contributions.insert("policy_fraud_score".to_string(), fraud_risk);

                        // Get claims for this policy
                        let claims_count = sqlx::query_scalar!(
                            "SELECT COUNT(*) FROM claims WHERE policy_id = $1::uuid",
                            policy.policy_id
                        )
                        .fetch_one(&self.pool)
                        .await
                        .unwrap_or(0);

                        factor_contributions.insert("policy_claims_count".to_string(), claims_count as f64 * 0.2);

                        if claims_count > 0 {
                            indicators.push(fraud::FraudIndicator {
                                indicator_type: "policy_claims".to_string(),
                                description: format!("Policy has {} claims", claims_count),
                                severity: if claims_count > 2 { fraud::RiskLevel::High } else { fraud::RiskLevel::Medium },
                                confidence: 0.8,
                            });
                        }

                        scores.push(fraud::FraudScore {
                            overall_score: (base_risk / 100.0 + fraud_risk).min(1.0),
                            risk_level: if base_risk > 70.0 || fraud_risk > 0.7 {
                                fraud::RiskLevel::Critical
                            } else if base_risk > 40.0 || fraud_risk > 0.4 {
                                fraud::RiskLevel::High
                            } else if base_risk > 20.0 || fraud_risk > 0.2 {
                                fraud::RiskLevel::Medium
                            } else {
                                fraud::RiskLevel::Low
                            },
                            factor_contributions,
                            indicators,
                            recommendation: self.generate_fraud_recommendation(base_risk, &indicators),
                            confidence: 0.75,
                            calculated_at: policy.created_at.into(),
                            model_version: "database_enhanced_v1.0".to_string(),
                        });
                    }

                    Ok(scores)
                } else {
                    Ok(Vec::new())
                }
            }
            _ => Ok(Vec::new())
        }
    }

    fn generate_fraud_recommendation(&self, risk_score: f64, indicators: &[fraud::FraudIndicator]) -> String {
        let has_critical_indicators = indicators.iter().any(|i| i.severity == fraud::Severity::Critical);
        let has_high_indicators = indicators.iter().any(|i| i.severity == fraud::Severity::High);

        match (risk_score, has_critical_indicators, has_high_indicators) {
            (score, _, _) if score >= 80.0 => "REJECT: Immediate rejection recommended. High-confidence fraud indicators detected.".to_string(),
            (_, true, _) => "REJECT: Critical fraud indicators detected. Immediate rejection recommended.".to_string(),
            (score, _, _) if score >= 60.0 => "REVIEW: Manual review required. Multiple fraud indicators present.".to_string(),
            (_, _, true) => "REVIEW: High-severity fraud indicators detected. Manual review required.".to_string(),
            (score, _, _) if score >= 30.0 => "MONITOR: Proceed with caution. Additional verification recommended.".to_string(),
            _ => "APPROVE: Low-risk assessment. Standard processing acceptable.".to_string(),
        }
    }

    async fn get_fraud_analytics(&self, start_date: chrono::DateTime<chrono::Utc>, end_date: chrono::DateTime<chrono::Utc>) -> ValidationResult<fraud::FraudAnalytics> {
        // COMPREHENSIVE FRAUD ANALYTICS: Query across ALL fraud-related tables
        let stats = sqlx::query!(
            r#"
            SELECT
                -- Core fraud statistics
                COUNT(DISTINCT dh.id) as total_devices_analyzed,
                COUNT(DISTINCT CASE WHEN dfp.fraud_score > 70 THEN dh.id END) as high_risk_devices,
                COUNT(DISTINCT CASE WHEN dfp.fraud_level = 'critical' THEN dh.id END) as critical_fraud_devices,
                AVG(dfp.fraud_score) as avg_fraud_score,
                MIN(dfp.fraud_score) as min_fraud_score,
                MAX(dfp.fraud_score) as max_fraud_score,

                -- Claim fraud analysis
                COUNT(dch.id) as total_claims_analyzed,
                COUNT(CASE WHEN dch.status = 'approved' THEN 1 END) as approved_claims,
                COUNT(CASE WHEN dch.status = 'denied' THEN 1 END) as denied_claims,
                COUNT(CASE WHEN dch.fraud_detected = true THEN 1 END) as fraudulent_claims_detected,
                AVG(CASE WHEN dch.fraud_detected = true THEN dch.amount END) as avg_fraudulent_claim_amount,

                -- Investigation metrics
                COUNT(dfi.id) as total_investigations,
                COUNT(CASE WHEN dfi.status = 'completed' THEN 1 END) as completed_investigations,
                COUNT(CASE WHEN dfi.fraud_confirmed = true THEN 1 END) as confirmed_fraud_cases,

                -- Anomaly detection
                COUNT(dda.id) as total_anomalies_detected,
                AVG(dda.confidence_score) as avg_anomaly_confidence,

                -- Identity verification
                COUNT(did.id) as total_identity_checks,
                COUNT(CASE WHEN did.verification_status = 'verified' THEN 1 END) as successful_verifications,
                COUNT(CASE WHEN did.verification_status = 'failed' THEN 1 END) as failed_verifications,

                -- Blacklist management
                COUNT(dbm.id) as total_blacklist_entries,
                COUNT(CASE WHEN dbm.status = 'active' THEN 1 END) as active_blacklist_entries,

                -- Prevention effectiveness
                COUNT(dfpr.id) as total_prevention_measures,
                AVG(dfpr.effectiveness_score) as avg_prevention_effectiveness

            FROM devices_hybrid dh

            -- Join with all fraud-related tables
            LEFT JOIN device_fraud_patterns dfp ON dfp.device_id = dh.id
                AND dfp.created_at BETWEEN $1 AND $2
            LEFT JOIN device_claim_history dch ON dch.device_id = dh.id
                AND dch.created_at BETWEEN $1 AND $2
            LEFT JOIN device_fraud_investigations dfi ON dfi.device_id = dh.id
                AND dfi.created_at BETWEEN $1 AND $2
            LEFT JOIN device_anomaly_detections dda ON dda.device_id = dh.id
                AND dda.detected_at BETWEEN $1 AND $2
            LEFT JOIN device_identity_verifications did ON did.device_id = dh.id
                AND did.created_at BETWEEN $1 AND $2
            LEFT JOIN device_blacklist_management dbm ON dbm.device_id = dh.id
                AND dbm.created_at BETWEEN $1 AND $2
            LEFT JOIN device_fraud_prevention dfpr ON dfpr.device_id = dh.id
                AND dfpr.created_at BETWEEN $1 AND $2

            WHERE dh.deleted_at IS NULL
            AND dh.created_at BETWEEN $1 AND $2
            "#,
            start_date,
            end_date
        )
        .fetch_one(&self.pool)
        .await?;

        let total_claims_analyzed = stats.total_claims_analyzed.unwrap_or(0) as i64;
        let fraudulent_claims_detected = stats.fraudulent_claims_detected.unwrap_or(0) as i64;
        let total_devices_analyzed = stats.total_devices_analyzed.unwrap_or(0) as i64;
        let high_risk_devices = stats.high_risk_devices.unwrap_or(0) as i64;
        let avg_fraud_score = stats.avg_fraud_score.unwrap_or(0.0) as f64;

        // Calculate prevention effectiveness based on multiple factors
        let prevention_effectiveness = if total_claims_analyzed > 0 {
            let claim_fraud_rate = fraudulent_claims_detected as f64 / total_claims_analyzed as f64;
            let device_risk_rate = if total_devices_analyzed > 0 {
                high_risk_devices as f64 / total_devices_analyzed as f64
            } else {
                0.0
            };
            // Combined effectiveness score (lower is better)
            1.0 - ((claim_fraud_rate + device_risk_rate) / 2.0)
        } else {
            0.8 // Default effectiveness if no data
        };

        Ok(fraud::FraudAnalytics {
            summary: fraud::AnalyticsSummary {
                total_claims_analyzed: total_claims_analyzed as i64,
                fraudulent_claims_detected: fraudulent_claims_detected as i64,
                average_fraud_score: avg_fraud_score / 100.0, // Convert to 0-1 scale
                prevention_effectiveness,
                period_start: start_date,
                period_end: end_date,
            },
            trends: Vec::new(), // Would need time-series analysis across date ranges
            patterns: Vec::new(), // Would need pattern analysis from fraud_patterns table
            risk_distribution: {
                let mut distribution = HashMap::new();
                if let Some(critical) = stats.critical_fraud_devices {
                    distribution.insert("critical".to_string(), critical as f64);
                }
                if let Some(high_risk) = stats.high_risk_devices {
                    distribution.insert("high".to_string(), high_risk as f64);
                }
                distribution
            },
            generated_at: chrono::Utc::now(),
        })
    }

    async fn update_fraud_pattern(&self, _pattern: &fraud::FraudPattern) -> ValidationResult<()> {
        // READ-ONLY: We don't modify fraud patterns in this implementation
        Ok(())
    }

    async fn get_active_fraud_patterns(&self) -> ValidationResult<Vec<fraud::FraudPattern>> {
        // Return empty patterns - this would require additional pattern storage
        Ok(Vec::new())
    }
}

pub struct PostgresDeviceRepository {
    config: Config,
}

impl PostgresDeviceRepository {
    pub async fn new(config: &Config) -> ValidationResult<Self> {
        if !config.database.enabled {
            return Err("Database not enabled".into());
        }

        let database_url = format!(
            "postgresql://{}:{}@{}:{}/{}?sslmode={}",
            config.database.user,
            config.database.password,
            config.database.host,
            config.database.port,
            config.database.name,
            config.database.ssl_mode
        );

        let pool = PgPool::connect(&database_url).await
            .map_err(|e| format!("Failed to connect to database: {}", e))?;

        Ok(Self { pool })
    }
}

#[async_trait]
impl DeviceRepository for PostgresDeviceRepository {
    async fn save_device(&self, _device: &device::Device) -> ValidationResult<String> {
        // READ-ONLY: We don't save devices in this implementation
        // Device management is handled by the main Go application
        Err("Read-only repository".into())
    }

    async fn get_device(&self, device_id: &str) -> ValidationResult<Option<device::Device>> {
        let row = sqlx::query!(
            r#"
            SELECT
                id, imei, serial_number, category, owner_id,
                manufacturer, model, market_value, risk_score,
                specifications, insurance_data, risk_data,
                status, condition, grade, created_at, updated_at
            FROM devices_hybrid
            WHERE id = $1::uuid
            AND deleted_at IS NULL
            "#,
            device_id
        )
        .fetch_optional(&self.pool)
        .await?;

        match row {
            Some(r) => {
                // Convert database row to device model
                let device = device::Device {
                    id: r.id.to_string(),
                    identification: device::DeviceIdentification {
                        imei: r.imei,
                        imei2: None, // Not stored in this table
                        serial_number: Some(r.serial_number),
                        model_number: None, // Would need to extract from specifications
                    },
                    classification: device::DeviceClassification {
                        brand: r.manufacturer.unwrap_or_default(),
                        model: r.model.unwrap_or_default(),
                        manufacturer: r.manufacturer.unwrap_or_default(),
                        category: device::DeviceCategory::Smartphone, // Would need mapping
                        segment: None, // Not stored
                    },
                    specifications: serde_json::from_value(r.specifications.unwrap_or(serde_json::json!({})))
                        .unwrap_or_default(),
                    physical_condition: device::DevicePhysicalCondition {
                        condition: device::DeviceCondition::Good, // Would need mapping
                        grade: device::DeviceGrade::B, // Would need mapping
                        screen_condition: device::ScreenCondition::Perfect, // Default
                        body_condition: device::BodyCondition::Perfect, // Default
                        battery_health: Some(85.0), // Default
                        water_resistance: device::WaterResistance::None, // Default
                        biometric_type: device::BiometricType::None, // Default
                    },
                    financial: device::DeviceFinancial {
                        current_value: device::DeviceCurrentValue {
                            amount: r.market_value.map(|v| v as f64).unwrap_or(0.0),
                            currency: "USD".to_string(),
                            last_updated: r.updated_at.into(),
                        },
                        // Other financial fields would need to be extracted from insurance_data
                        original_purchase_price: None,
                        depreciation_rate: None,
                        replacement_value: None,
                    },
                    risk_profile: device::DeviceRiskProfile {
                        overall_risk_score: r.risk_score.map(|v| v as f64).unwrap_or(0.0),
                        risk_level: device::RiskLevel::Low, // Would need mapping
                        risk_factors: Vec::new(), // Would need to extract from risk_data
                        last_assessed: r.updated_at.into(),
                        assessment_valid_until: None,
                    },
                    health_metrics: device::DeviceHealthMetrics {
                        overall_health_score: 85.0, // Default
                        battery_health: Some(85.0),
                        storage_health: Some(90.0),
                        performance_score: Some(88.0),
                        last_checked: r.updated_at.into(),
                    },
                    status: device::DeviceStatus {
                        status: device::DeviceStatusType::Active, // Would need mapping
                        sub_status: None,
                        last_status_change: r.updated_at.into(),
                        status_reason: None,
                    },
                };

                Ok(Some(device))
            }
            None => Ok(None),
        }
    }

    async fn get_device_by_imei(&self, imei: &str) -> ValidationResult<Option<device::Device>> {
        let row = sqlx::query!(
            r#"
            SELECT
                id, imei, serial_number, category, owner_id,
                manufacturer, model, market_value, risk_score,
                specifications, insurance_data, risk_data,
                status, condition, grade, created_at, updated_at
            FROM devices_hybrid
            WHERE imei = $1
            AND deleted_at IS NULL
            "#,
            imei
        )
        .fetch_optional(&self.pool)
        .await?;

        match row {
            Some(r) => {
                // Same conversion logic as get_device
                let device = device::Device {
                    id: r.id.to_string(),
                    identification: device::DeviceIdentification {
                        imei: r.imei,
                        imei2: None,
                        serial_number: Some(r.serial_number),
                        model_number: None,
                    },
                    classification: device::DeviceClassification {
                        brand: r.manufacturer.unwrap_or_default(),
                        model: r.model.unwrap_or_default(),
                        manufacturer: r.manufacturer.unwrap_or_default(),
                        category: device::DeviceCategory::Smartphone,
                        segment: None,
                    },
                    specifications: serde_json::from_value(r.specifications.unwrap_or(serde_json::json!({})))
                        .unwrap_or_default(),
                    physical_condition: device::DevicePhysicalCondition {
                        condition: device::DeviceCondition::Good,
                        grade: device::DeviceGrade::B,
                        screen_condition: device::ScreenCondition::Perfect,
                        body_condition: device::BodyCondition::Perfect,
                        battery_health: Some(85.0),
                        water_resistance: device::WaterResistance::None,
                        biometric_type: device::BiometricType::None,
                    },
                    financial: device::DeviceFinancial {
                        current_value: device::DeviceCurrentValue {
                            amount: r.market_value.map(|v| v as f64).unwrap_or(0.0),
                            currency: "USD".to_string(),
                            last_updated: r.updated_at.into(),
                        },
                        original_purchase_price: None,
                        depreciation_rate: None,
                        replacement_value: None,
                    },
                    risk_profile: device::DeviceRiskProfile {
                        overall_risk_score: r.risk_score.map(|v| v as f64).unwrap_or(0.0),
                        risk_level: device::RiskLevel::Low,
                        risk_factors: Vec::new(),
                        last_assessed: r.updated_at.into(),
                        assessment_valid_until: None,
                    },
                    health_metrics: device::DeviceHealthMetrics {
                        overall_health_score: 85.0,
                        battery_health: Some(85.0),
                        storage_health: Some(90.0),
                        performance_score: Some(88.0),
                        last_checked: r.updated_at.into(),
                    },
                    status: device::DeviceStatus {
                        status: device::DeviceStatusType::Active,
                        sub_status: None,
                        last_status_change: r.updated_at.into(),
                        status_reason: None,
                    },
                };

                Ok(Some(device))
            }
            None => Ok(None),
        }
    }

    async fn update_device_risk_profile(&self, _device_id: &str, _profile: &device::DeviceRiskProfile) -> ValidationResult<()> {
        // READ-ONLY: We don't update device data in this implementation
        Ok(())
    }

    async fn update_device_health(&self, _device_id: &str, _health: &device::DeviceHealthMetrics) -> ValidationResult<()> {
        // READ-ONLY: We don't update device data in this implementation
        Ok(())
    }

    async fn get_devices_by_risk_level(&self, risk_level: &str, limit: usize) -> ValidationResult<Vec<device::Device>> {
        let min_score = match risk_level.to_lowercase().as_str() {
            "critical" => 80.0,
            "high" => 60.0,
            "medium" => 30.0,
            "low" => 0.0,
            _ => 0.0,
        };

        let max_score = match risk_level.to_lowercase().as_str() {
            "critical" => 100.0,
            "high" => 80.0,
            "medium" => 60.0,
            "low" => 30.0,
            _ => 100.0,
        };

        let rows = sqlx::query!(
            r#"
            SELECT
                id, imei, serial_number, category, owner_id,
                manufacturer, model, market_value, risk_score,
                specifications, insurance_data, risk_data,
                status, condition, grade, created_at, updated_at
            FROM devices_hybrid
            WHERE deleted_at IS NULL
            AND risk_score >= $1
            AND risk_score < $2
            ORDER BY risk_score DESC
            LIMIT $3
            "#,
            min_score,
            max_score,
            limit as i64
        )
        .fetch_all(&self.pool)
        .await?;

        let mut devices = Vec::new();
        for row in rows {
            // Convert each row to device (simplified version)
            let device = device::Device {
                id: row.id.to_string(),
                identification: device::DeviceIdentification {
                    imei: row.imei,
                    imei2: None,
                    serial_number: Some(row.serial_number),
                    model_number: None,
                },
                classification: device::DeviceClassification {
                    brand: row.manufacturer.unwrap_or_default(),
                    model: row.model.unwrap_or_default(),
                    manufacturer: row.manufacturer.unwrap_or_default(),
                    category: device::DeviceCategory::Smartphone,
                    segment: None,
                },
                risk_profile: device::DeviceRiskProfile {
                    overall_risk_score: row.risk_score.map(|v| v as f64).unwrap_or(0.0),
                    risk_level: device::RiskLevel::Low,
                    risk_factors: Vec::new(),
                    last_assessed: row.updated_at.into(),
                    assessment_valid_until: None,
                },
                // Other fields use defaults
                specifications: serde_json::from_value(row.specifications.unwrap_or(serde_json::json!({})))
                    .unwrap_or_default(),
                physical_condition: device::DevicePhysicalCondition {
                    condition: device::DeviceCondition::Good,
                    grade: device::DeviceGrade::B,
                    screen_condition: device::ScreenCondition::Perfect,
                    body_condition: device::BodyCondition::Perfect,
                    battery_health: Some(85.0),
                    water_resistance: device::WaterResistance::None,
                    biometric_type: device::BiometricType::None,
                },
                financial: device::DeviceFinancial {
                    current_value: device::DeviceCurrentValue {
                        amount: row.market_value.map(|v| v as f64).unwrap_or(0.0),
                        currency: "USD".to_string(),
                        last_updated: row.updated_at.into(),
                    },
                    original_purchase_price: None,
                    depreciation_rate: None,
                    replacement_value: None,
                },
                health_metrics: device::DeviceHealthMetrics {
                    overall_health_score: 85.0,
                    battery_health: Some(85.0),
                    storage_health: Some(90.0),
                    performance_score: Some(88.0),
                    last_checked: row.updated_at.into(),
                },
                status: device::DeviceStatus {
                    status: device::DeviceStatusType::Active,
                    sub_status: None,
                    last_status_change: row.updated_at.into(),
                    status_reason: None,
                },
            };
            devices.push(device);
        }

        Ok(devices)
    }

    async fn search_devices(&self, query: &str, limit: usize) -> ValidationResult<Vec<device::Device>> {
        let search_pattern = format!("%{}%", query);

        let rows = sqlx::query!(
            r#"
            SELECT
                id, imei, serial_number, category, owner_id,
                manufacturer, model, market_value, risk_score,
                specifications, insurance_data, risk_data,
                status, condition, grade, created_at, updated_at
            FROM devices_hybrid
            WHERE deleted_at IS NULL
            AND (
                imei ILIKE $1
                OR manufacturer ILIKE $1
                OR model ILIKE $1
                OR serial_number ILIKE $1
            )
            ORDER BY updated_at DESC
            LIMIT $2
            "#,
            search_pattern,
            limit as i64
        )
        .fetch_all(&self.pool)
        .await?;

        // Convert rows to devices using the same logic as above
        let mut devices = Vec::new();
        for row in rows {
            let device = device::Device {
                id: row.id.to_string(),
                identification: device::DeviceIdentification {
                    imei: row.imei,
                    imei2: None,
                    serial_number: Some(row.serial_number),
                    model_number: None,
                },
                classification: device::DeviceClassification {
                    brand: row.manufacturer.unwrap_or_default(),
                    model: row.model.unwrap_or_default(),
                    manufacturer: row.manufacturer.unwrap_or_default(),
                    category: device::DeviceCategory::Smartphone,
                    segment: None,
                },
                risk_profile: device::DeviceRiskProfile {
                    overall_risk_score: row.risk_score.map(|v| v as f64).unwrap_or(0.0),
                    risk_level: device::RiskLevel::Low,
                    risk_factors: Vec::new(),
                    last_assessed: row.updated_at.into(),
                    assessment_valid_until: None,
                },
                specifications: serde_json::from_value(row.specifications.unwrap_or(serde_json::json!({})))
                    .unwrap_or_default(),
                physical_condition: device::DevicePhysicalCondition {
                    condition: device::DeviceCondition::Good,
                    grade: device::DeviceGrade::B,
                    screen_condition: device::ScreenCondition::Perfect,
                    body_condition: device::BodyCondition::Perfect,
                    battery_health: Some(85.0),
                    water_resistance: device::WaterResistance::None,
                    biometric_type: device::BiometricType::None,
                },
                financial: device::DeviceFinancial {
                    current_value: device::DeviceCurrentValue {
                        amount: row.market_value.map(|v| v as f64).unwrap_or(0.0),
                        currency: "USD".to_string(),
                        last_updated: row.updated_at.into(),
                    },
                    original_purchase_price: None,
                    depreciation_rate: None,
                    replacement_value: None,
                },
                health_metrics: device::DeviceHealthMetrics {
                    overall_health_score: 85.0,
                    battery_health: Some(85.0),
                    storage_health: Some(90.0),
                    performance_score: Some(88.0),
                    last_checked: row.updated_at.into(),
                },
                status: device::DeviceStatus {
                    status: device::DeviceStatusType::Active,
                    sub_status: None,
                    last_status_change: row.updated_at.into(),
                    status_reason: None,
                },
            };
            devices.push(device);
        }

        Ok(devices)
    }
}
