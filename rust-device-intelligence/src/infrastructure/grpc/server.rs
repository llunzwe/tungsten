use crate::domain::models::*;
use crate::domain::services::*;
use crate::infrastructure::config::Config;
use crate::infrastructure::metrics::MetricsCollector;

use std::sync::Arc;
use tonic::{transport::Server, Request, Response, Status};

// Import generated gRPC code
mod device_intelligence {
    include!("../../../generated/device_intelligence.rs");
}

use device_intelligence::{
    device_intelligence_server::{DeviceIntelligence, DeviceIntelligenceServer},
    imei_validation_server::{ImeiValidation, ImeiValidationServer},
    fraud_detection_server::{FraudDetection, FraudDetectionServer},
    health_server::{Health, HealthServer},
    *,
};

pub struct DeviceIntelligenceServerImpl {
    config: Config,
    metrics: Arc<MetricsCollector>,
    imei_service: Option<Arc<dyn ImeiServiceTrait>>,
    fraud_service: Option<Arc<dyn FraudServiceTrait>>,
    device_service: Option<Arc<dyn DeviceServiceTrait>>,
}

impl DeviceIntelligenceServerImpl {
    pub fn new(
        config: Config,
        metrics: Arc<MetricsCollector>,
        imei_service: Option<Arc<dyn ImeiServiceTrait>>,
        fraud_service: Option<Arc<dyn FraudServiceTrait>>,
        device_service: Option<Arc<dyn DeviceServiceTrait>>,
    ) -> Self {
        Self {
            config,
            metrics,
            imei_service,
            fraud_service,
            device_service,
        }
    }

    fn check_service_enabled(&self, service_name: &str) -> Result<(), Status> {
        let enabled = match service_name {
            "imei_validation" => self.config.services.imei_validation.enabled,
            "fraud_detection" => self.config.services.fraud_detection.enabled,
            "device_intelligence" => self.config.services.device_intelligence.enabled,
            _ => false,
        };

        if !enabled {
            return Err(Status::unimplemented(format!("{} service is disabled", service_name)));
        }

        Ok(())
    }
}

// Implement IMEI Validation Service
#[tonic::async_trait]
impl ImeiValidation for DeviceIntelligenceServerImpl {
    async fn validate_imei(
        &self,
        request: Request<ValidateImeiRequest>,
    ) -> Result<Response<ValidateImeiResponse>, Status> {
        self.check_service_enabled("imei_validation")?;

        let req = request.into_inner();
        let start_time = std::time::Instant::now();

        // Record request metric
        self.metrics.increment_counter("imei_validation_requests_total");

        match &self.imei_service {
            Some(service) => {
                match service.validate_imei(&req.imei, &req.context).await {
                    Ok(result) => {
                        // Record success metric
                        self.metrics.increment_counter("imei_validation_requests_success");
                        self.metrics.record_histogram("imei_validation_duration", start_time.elapsed().as_secs_f64());

                        let response = ValidateImeiResponse {
                            is_valid: result.is_valid,
                            device_info: Some(DeviceInfo {
                                imei: result.imei.value.clone(),
                                tac: result.imei.tac.clone().unwrap_or_default(),
                                manufacturer: result.imei.manufacturer.clone().unwrap_or_default(),
                                model: result.imei.model.clone().unwrap_or_default(),
                                brand: result.imei.brand.clone().unwrap_or_default(),
                                device_type: result.imei.device_type.clone(),
                                manufacturing_date: result.imei.manufacturing_date.map(|dt| {
                                    prost_types::Timestamp {
                                        seconds: dt.timestamp(),
                                        nanos: dt.timestamp_subsec_nanos() as i32,
                                    }
                                }),
                                specifications: result.imei.specifications.clone(),
                            }),
                            risk_assessment: Some(RiskAssessment {
                                overall_score: result.risk_score,
                                risk_level: match result.risk_score {
                                    s if s >= 0.8 => "CRITICAL".to_string(),
                                    s if s >= 0.6 => "HIGH".to_string(),
                                    s if s >= 0.3 => "MEDIUM".to_string(),
                                    _ => "LOW".to_string(),
                                },
                                risk_factors: result.risk_factors.clone(),
                                last_assessed: Some(prost_types::Timestamp {
                                    seconds: chrono::Utc::now().timestamp(),
                                    nanos: 0,
                                }),
                            }),
                            validation_status: "VALID".to_string(),
                            warnings: result.warnings,
                            errors: result.validation_errors,
                        };

                        Ok(Response::new(response))
                    }
                    Err(e) => {
                        // Record error metric
                        self.metrics.increment_counter("imei_validation_requests_error");

                        Err(Status::internal(format!("Validation failed: {:?}", e)))
                    }
                }
            }
            None => Err(Status::unimplemented("IMEI validation service not available")),
        }
    }

    async fn batch_validate_imei(
        &self,
        request: Request<BatchValidateImeiRequest>,
    ) -> Result<Response<BatchValidateImeiResponse>, Status> {
        self.check_service_enabled("imei_validation")?;

        let req = request.into_inner();
        let start_time = std::time::Instant::now();

        self.metrics.increment_counter("imei_batch_validation_requests_total");

        match &self.imei_service {
            Some(service) => {
                let imeis = req.requests.into_iter().map(|r| r.imei).collect();
                match service.batch_validate_imeis(imeis, "batch").await {
                    Ok(results) => {
                        self.metrics.increment_counter("imei_batch_validation_requests_success");
                        self.metrics.record_histogram("imei_batch_validation_duration", start_time.elapsed().as_secs_f64());

                        let responses: Vec<ValidateImeiResponse> = results.into_iter().map(|result| {
                            ValidateImeiResponse {
                                is_valid: result.is_valid,
                                device_info: Some(DeviceInfo {
                                    imei: result.imei.value.clone(),
                                    tac: result.imei.tac.clone().unwrap_or_default(),
                                    manufacturer: result.imei.manufacturer.clone().unwrap_or_default(),
                                    model: result.imei.model.clone().unwrap_or_default(),
                                    brand: result.imei.brand.clone().unwrap_or_default(),
                                    device_type: result.imei.device_type.clone(),
                                    manufacturing_date: result.imei.manufacturing_date.map(|dt| {
                                        prost_types::Timestamp {
                                            seconds: dt.timestamp(),
                                            nanos: dt.timestamp_subsec_nanos() as i32,
                                        }
                                    }),
                                    specifications: result.imei.specifications.clone(),
                                }),
                                risk_assessment: Some(RiskAssessment {
                                    overall_score: result.risk_score,
                                    risk_level: match result.risk_score {
                                        s if s >= 0.8 => "CRITICAL".to_string(),
                                        s if s >= 0.6 => "HIGH".to_string(),
                                        s if s >= 0.3 => "MEDIUM".to_string(),
                                        _ => "LOW".to_string(),
                                    },
                                    risk_factors: result.risk_factors.clone(),
                                    last_assessed: Some(prost_types::Timestamp {
                                        seconds: chrono::Utc::now().timestamp(),
                                        nanos: 0,
                                    }),
                                }),
                                validation_status: if result.is_valid { "VALID" } else { "INVALID" }.to_string(),
                                warnings: result.warnings,
                                errors: result.validation_errors,
                            }
                        }).collect();

                        let total_valid = responses.iter().filter(|r| r.is_valid).count();

                        let response = BatchValidateImeiResponse {
                            responses,
                            total_processed: responses.len() as i32,
                            total_valid: total_valid as i32,
                            total_invalid: (responses.len() - total_valid) as i32,
                        };

                        Ok(Response::new(response))
                    }
                    Err(e) => {
                        self.metrics.increment_counter("imei_batch_validation_requests_error");
                        Err(Status::internal(format!("Batch validation failed: {:?}", e)))
                    }
                }
            }
            None => Err(Status::unimplemented("IMEI validation service not available")),
        }
    }

    async fn get_imei_history(
        &self,
        request: Request<GetImeiHistoryRequest>,
    ) -> Result<Response<GetImeiHistoryResponse>, Status> {
        self.check_service_enabled("imei_validation")?;

        let req = request.into_inner();

        match &self.imei_service {
            Some(service) => {
                let start_date = chrono::DateTime::from_timestamp(req.start_date.unwrap_or_default().seconds, 0)
                    .unwrap_or_else(|| chrono::Utc::now() - chrono::Duration::days(30));
                let end_date = chrono::DateTime::from_timestamp(req.end_date.unwrap_or_default().seconds, 0)
                    .unwrap_or(chrono::Utc::now());

                match service.get_imei_history(&req.imei, start_date, end_date).await {
                    Ok(history) => {
                        let history_entries: Vec<ImeiHistoryEntry> = history.into_iter().map(|entry| {
                            ImeiHistoryEntry {
                                event_type: entry.event_type,
                                timestamp: Some(prost_types::Timestamp {
                                    seconds: entry.timestamp.timestamp(),
                                    nanos: entry.timestamp.timestamp_subsec_nanos() as i32,
                                }),
                                description: entry.description,
                                metadata: entry.metadata,
                            }
                        }).collect();

                        let response = GetImeiHistoryResponse {
                            imei: req.imei,
                            history: history_entries,
                        };

                        Ok(Response::new(response))
                    }
                    Err(e) => Err(Status::internal(format!("Failed to get IMEI history: {:?}", e))),
                }
            }
            None => Err(Status::unimplemented("IMEI validation service not available")),
        }
    }
}

// Implement Fraud Detection Service
#[tonic::async_trait]
impl FraudDetection for DeviceIntelligenceServerImpl {
    async fn calculate_fraud_score(
        &self,
        request: Request<CalculateFraudScoreRequest>,
    ) -> Result<Response<CalculateFraudScoreResponse>, Status> {
        self.check_service_enabled("fraud_detection")?;

        let req = request.into_inner();
        let start_time = std::time::Instant::now();

        self.metrics.increment_counter("fraud_detection_requests_total");

        match &self.fraud_service {
            Some(service) => {
                let request_data = crate::domain::models::fraud::FraudScoringRequest {
                    device_id: req.device_id,
                    customer_id: req.customer_id,
                    policy_id: req.policy_id,
                    claim_amount: req.claim_amount,
                    claim_type: req.claim_type,
                    claim_data: req.claim_data,
                    customer_history: req.customer_history,
                    device_history: req.device_history,
                    context: "grpc_api".to_string(),
                };

                match service.calculate_fraud_score(&request_data).await {
                    Ok(score) => {
                        self.metrics.increment_counter("fraud_detection_requests_success");
                        self.metrics.record_histogram("fraud_detection_duration", start_time.elapsed().as_secs_f64());

                        let response = CalculateFraudScoreResponse {
                            fraud_score: score.overall_score,
                            risk_level: format!("{:?}", score.risk_level),
                            factor_contributions: score.factor_contributions,
                            risk_indicators: score.indicators.iter().map(|i| i.description.clone()).collect(),
                            recommendation: score.recommendation,
                            explanation: std::collections::HashMap::new(), // Could be populated from score metadata
                            calculated_at: Some(prost_types::Timestamp {
                                seconds: score.calculated_at.timestamp(),
                                nanos: score.calculated_at.timestamp_subsec_nanos() as i32,
                            }),
                        };

                        Ok(Response::new(response))
                    }
                    Err(e) => {
                        self.metrics.increment_counter("fraud_detection_requests_error");
                        Err(Status::internal(format!("Fraud score calculation failed: {:?}", e)))
                    }
                }
            }
            None => Err(Status::unimplemented("Fraud detection service not available")),
        }
    }

    async fn analyze_claim_fraud(
        &self,
        request: Request<AnalyzeClaimFraudRequest>,
    ) -> Result<Response<AnalyzeClaimFraudResponse>, Status> {
        self.check_service_enabled("fraud_detection")?;

        let req = request.into_inner();

        match &self.fraud_service {
            Some(service) => {
                match service.analyze_claim(&req).await {
                    Ok(analysis) => {
                        let indicators: Vec<FraudIndicator> = analysis.indicators.into_iter().map(|indicator| {
                            FraudIndicator {
                                indicator_type: indicator.indicator_type,
                                severity: format!("{:?}", indicator.severity),
                                description: indicator.description,
                                confidence_score: indicator.confidence_score,
                                metadata: indicator.metadata,
                            }
                        }).collect();

                        let response = AnalyzeClaimFraudResponse {
                            fraud_probability: analysis.fraud_probability,
                            fraud_classification: format!("{:?}", analysis.classification),
                            anomaly_scores: analysis.anomaly_scores,
                            indicators,
                            investigation_recommendation: analysis.investigation_recommendation,
                            analysis_details: analysis.analysis_details,
                        };

                        Ok(Response::new(response))
                    }
                    Err(e) => Err(Status::internal(format!("Claim fraud analysis failed: {:?}", e))),
                }
            }
            None => Err(Status::unimplemented("Fraud detection service not available")),
        }
    }

    async fn get_fraud_analytics(
        &self,
        request: Request<GetFraudAnalyticsRequest>,
    ) -> Result<Response<GetFraudAnalyticsResponse>, Status> {
        self.check_service_enabled("fraud_detection")?;

        let req = request.into_inner();

        match &self.fraud_service {
            Some(service) => {
                let start_date = chrono::DateTime::from_timestamp(req.start_date.unwrap_or_default().seconds, 0)
                    .unwrap_or_else(|| chrono::Utc::now() - chrono::Duration::days(30));
                let end_date = chrono::DateTime::from_timestamp(req.end_date.unwrap_or_default().seconds, 0)
                    .unwrap_or(chrono::Utc::now());

                match service.get_fraud_analytics(start_date, end_date).await {
                    Ok(analytics) => {
                        let trends: Vec<FraudTrend> = analytics.trends.into_iter().map(|trend| {
                            FraudTrend {
                                period: trend.period,
                                average_score: trend.average_score,
                                high_risk_claims: trend.high_risk_claims as i32,
                                trend_direction: trend.trend_direction,
                                change_percentage: trend.change_percentage,
                            }
                        }).collect();

                        let patterns: Vec<FraudPattern> = analytics.patterns.into_iter().map(|pattern| {
                            FraudPattern {
                                pattern_type: pattern.pattern_type,
                                description: pattern.description,
                                frequency: pattern.frequency,
                                severity: format!("{:?}", pattern.severity),
                                affected_customers: pattern.affected_customers,
                                first_detected: Some(prost_types::Timestamp {
                                    seconds: pattern.first_detected.timestamp(),
                                    nanos: pattern.first_detected.timestamp_subsec_nanos() as i32,
                                }),
                                last_detected: Some(prost_types::Timestamp {
                                    seconds: pattern.last_detected.timestamp(),
                                    nanos: pattern.last_detected.timestamp_subsec_nanos() as i32,
                                }),
                            }
                        }).collect();

                        let response = GetFraudAnalyticsResponse {
                            summary: Some(FraudAnalyticsSummary {
                                total_claims_analyzed: analytics.summary.total_claims_analyzed as i32,
                                fraudulent_claims_detected: analytics.summary.fraudulent_claims_detected as i32,
                                average_fraud_score: analytics.summary.average_fraud_score,
                                prevention_effectiveness: analytics.summary.prevention_effectiveness,
                                generated_at: Some(prost_types::Timestamp {
                                    seconds: analytics.summary.period_start.timestamp(),
                                    nanos: 0,
                                }),
                            }),
                            trends,
                            patterns,
                            risk_distribution: analytics.risk_distribution,
                        };

                        Ok(Response::new(response))
                    }
                    Err(e) => Err(Status::internal(format!("Failed to get fraud analytics: {:?}", e))),
                }
            }
            None => Err(Status::unimplemented("Fraud detection service not available")),
        }
    }
}

// Implement Device Intelligence Service
#[tonic::async_trait]
impl DeviceIntelligence for DeviceIntelligenceServerImpl {
    async fn analyze_device(
        &self,
        request: Request<AnalyzeDeviceRequest>,
    ) -> Result<Response<AnalyzeDeviceResponse>, Status> {
        self.check_service_enabled("device_intelligence")?;

        let req = request.into_inner();

        match &self.device_service {
            Some(service) => {
                match service.analyze_device(&req).await {
                    Ok(analysis) => {
                        let recommendations: Vec<Recommendation> = analysis.recommendations.into_iter().map(|rec| {
                            Recommendation {
                                recommendation_type: rec.category,
                                priority: format!("{:?}", rec.priority),
                                title: rec.title,
                                description: rec.description,
                                rationale: rec.rationale,
                                estimated_cost: rec.estimated_cost.map(|c| c as f64),
                                estimated_benefit: rec.estimated_benefit.map(|b| b as f64),
                            }
                        }).collect();

                        let response = AnalyzeDeviceResponse {
                            device_info: Some(DeviceInfo {
                                imei: analysis.device.imei,
                                tac: "".to_string(), // Would need to extract from device data
                                manufacturer: analysis.device.manufacturer,
                                model: analysis.device.model,
                                brand: analysis.device.brand,
                                device_type: analysis.device.device_type,
                                manufacturing_date: analysis.device.manufacturing_date.map(|dt| {
                                    prost_types::Timestamp {
                                        seconds: dt.timestamp(),
                                        nanos: dt.timestamp_subsec_nanos() as i32,
                                    }
                                }),
                                specifications: analysis.device.specifications,
                            }),
                            risk_profile: Some(RiskAssessment {
                                overall_score: analysis.device.risk_profile.overall_risk_score,
                                risk_level: format!("{:?}", analysis.device.risk_profile.risk_level),
                                risk_factors: analysis.device.risk_profile.risk_factors.iter().map(|f| f.description.clone()).collect(),
                                last_assessed: Some(prost_types::Timestamp {
                                    seconds: analysis.device.risk_profile.last_assessed.timestamp(),
                                    nanos: analysis.device.risk_profile.last_assessed.timestamp_subsec_nanos() as i32,
                                }),
                            }),
                            health_metrics: Some(DeviceHealthMetrics {
                                overall_health_score: analysis.device.health_metrics.overall_health_score,
                                component_scores: analysis.device.health_metrics.component_scores,
                                issues_detected: analysis.device.health_metrics.issues_detected,
                                last_assessed: Some(prost_types::Timestamp {
                                    seconds: analysis.device.health_metrics.last_assessed.timestamp(),
                                    nanos: analysis.device.health_metrics.last_assessed.timestamp_subsec_nanos() as i32,
                                }),
                                next_recommended_check: Some(prost_types::Timestamp {
                                    seconds: analysis.device.health_metrics.next_recommended_check.timestamp(),
                                    nanos: analysis.device.health_metrics.next_recommended_check.timestamp_subsec_nanos() as i32,
                                }),
                                health_status: format!("{:?}", analysis.device.health_metrics.health_status),
                            }),
                            intelligence_insights: analysis.insights,
                            recommendations,
                        };

                        Ok(Response::new(response))
                    }
                    Err(e) => Err(Status::internal(format!("Device analysis failed: {:?}", e))),
                }
            }
            None => Err(Status::unimplemented("Device intelligence service not available")),
        }
    }

    async fn get_device_risk_profile(
        &self,
        request: Request<GetDeviceRiskProfileRequest>,
    ) -> Result<Response<GetDeviceRiskProfileResponse>, Status> {
        self.check_service_enabled("device_intelligence")?;

        let req = request.into_inner();

        match &self.device_service {
            Some(service) => {
                match service.get_risk_profile(&req.device_id, &req.imei).await {
                    Ok(profile) => {
                        let historical_risk: Vec<RiskAssessment> = Vec::new(); // Would need to implement historical data retrieval
                        let risk_trend = RiskTrend {
                            trend_direction: "stable".to_string(),
                            trend_magnitude: 0.0,
                            start_date: Some(prost_types::Timestamp {
                                seconds: chrono::Utc::now().timestamp() - 86400 * 30,
                                nanos: 0,
                            }),
                            end_date: Some(prost_types::Timestamp {
                                seconds: chrono::Utc::now().timestamp(),
                                nanos: 0,
                            }),
                            confidence_level: "medium".to_string(),
                        };

                        let response = GetDeviceRiskProfileResponse {
                            device_id: req.device_id,
                            current_risk: Some(RiskAssessment {
                                overall_score: profile.overall_risk_score,
                                risk_level: format!("{:?}", profile.risk_level),
                                risk_factors: profile.risk_factors.iter().map(|f| f.description.clone()).collect(),
                                last_assessed: Some(prost_types::Timestamp {
                                    seconds: profile.last_assessed.timestamp(),
                                    nanos: profile.last_assessed.timestamp_subsec_nanos() as i32,
                                }),
                            }),
                            historical_risk,
                            risk_trend: Some(risk_trend),
                            risk_factors: std::collections::HashMap::new(),
                        };

                        Ok(Response::new(response))
                    }
                    Err(e) => Err(Status::internal(format!("Failed to get device risk profile: {:?}", e))),
                }
            }
            None => Err(Status::unimplemented("Device intelligence service not available")),
        }
    }

    async fn update_device_intelligence(
        &self,
        request: Request<UpdateDeviceIntelligenceRequest>,
    ) -> Result<Response<UpdateDeviceIntelligenceResponse>, Status> {
        self.check_service_enabled("device_intelligence")?;

        let req = request.into_inner();

        match &self.device_service {
            Some(service) => {
                match service.update_intelligence(&req).await {
                    Ok(_) => {
                        let response = UpdateDeviceIntelligenceResponse {
                            success: true,
                            message: "Device intelligence updated successfully".to_string(),
                            updated_at: Some(prost_types::Timestamp {
                                seconds: chrono::Utc::now().timestamp(),
                                nanos: 0,
                            }),
                            records_processed: 1,
                        };

                        Ok(Response::new(response))
                    }
                    Err(e) => Err(Status::internal(format!("Failed to update device intelligence: {:?}", e))),
                }
            }
            None => Err(Status::unimplemented("Device intelligence service not available")),
        }
    }
}

// Implement Health Service
#[tonic::async_trait]
impl Health for DeviceIntelligenceServerImpl {
    async fn check(
        &self,
        request: Request<HealthCheckRequest>,
    ) -> Result<Response<HealthCheckResponse>, Status> {
        let req = request.into_inner();

        // Basic health check
        let mut status = "SERVING";
        let mut details = std::collections::HashMap::new();

        // Check service availability
        if req.service.is_empty() || req.service == "all" {
            details.insert("imei_validation".to_string(), self.imei_service.is_some().to_string());
            details.insert("fraud_detection".to_string(), self.fraud_service.is_some().to_string());
            details.insert("device_intelligence".to_string(), self.device_service.is_some().to_string());
        } else {
            let service_available = match req.service.as_str() {
                "imei_validation" => self.imei_service.is_some() && self.config.services.imei_validation.enabled,
                "fraud_detection" => self.fraud_service.is_some() && self.config.services.fraud_detection.enabled,
                "device_intelligence" => self.device_service.is_some() && self.config.services.device_intelligence.enabled,
                _ => false,
            };

            if !service_available {
                status = "NOT_SERVING";
            }

            details.insert(req.service, service_available.to_string());
        }

        let response = HealthCheckResponse {
            status: status.to_string(),
            message: format!("Service is {}", status.to_lowercase()),
            timestamp: Some(prost_types::Timestamp {
                seconds: chrono::Utc::now().timestamp(),
                nanos: 0,
            }),
            details,
        };

        Ok(Response::new(response))
    }
}

pub struct DeviceIntelligenceServer {
    server_impl: DeviceIntelligenceServerImpl,
}

impl DeviceIntelligenceServer {
    pub fn new(
        config: Config,
        metrics: Arc<MetricsCollector>,
        imei_service: Option<Arc<dyn ImeiServiceTrait>>,
        fraud_service: Option<Arc<dyn FraudServiceTrait>>,
        device_service: Option<Arc<dyn DeviceServiceTrait>>,
    ) -> Self {
        let server_impl = DeviceIntelligenceServerImpl::new(
            config,
            metrics,
            imei_service,
            fraud_service,
            device_service,
        );

        Self { server_impl }
    }

    pub async fn start(&self, addr: &str) -> Result<(), Box<dyn std::error::Error>> {
        let addr = addr.parse()?;

        Server::builder()
            .add_service(ImeiValidationServer::new(self.server_impl.clone()))
            .add_service(FraudDetectionServer::new(self.server_impl.clone()))
            .add_service(DeviceIntelligenceServer::new(self.server_impl.clone()))
            .add_service(HealthServer::new(self.server_impl.clone()))
            .serve(addr)
            .await?;

        Ok(())
    }
}

impl Clone for DeviceIntelligenceServerImpl {
    fn clone(&self) -> Self {
        Self {
            config: self.config.clone(),
            metrics: self.metrics.clone(),
            imei_service: self.imei_service.clone(),
            fraud_service: self.fraud_service.clone(),
            device_service: self.device_service.clone(),
        }
    }
}
