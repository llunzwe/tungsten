use axum::{
    extract::{Path, Query, State},
    http::StatusCode,
    response::Json,
    routing::{get, post},
    Router,
};
use serde::{Deserialize, Serialize};
use std::sync::Arc;
use tower_http::cors::CorsLayer;

use crate::domain::{
    models::*,
    services::*,
};

// Request/Response types for HTTP API
#[derive(Debug, Deserialize)]
pub struct ValidateImeiRequest {
    pub imei: String,
    pub context: Option<String>,
}

#[derive(Debug, Serialize)]
pub struct ValidateImeiResponse {
    pub imei: String,
    pub is_valid: bool,
    pub risk_score: f64,
    pub risk_level: String,
    pub validation_errors: Vec<String>,
    pub warnings: Vec<String>,
    pub device_info: Option<DeviceInfo>,
    pub recommendations: Vec<String>,
}

#[derive(Debug, Deserialize)]
pub struct FraudScoreRequest {
    pub device_id: String,
    pub customer_id: String,
    pub policy_id: Option<String>,
    pub claim_amount: Option<f64>,
    pub claim_type: Option<String>,
    pub claim_data: std::collections::HashMap<String, String>,
    pub customer_history: std::collections::HashMap<String, String>,
    pub device_history: std::collections::HashMap<String, String>,
}

#[derive(Debug, Serialize)]
pub struct FraudScoreResponse {
    pub fraud_score: f64,
    pub risk_level: String,
    pub recommendation: String,
    pub factor_contributions: std::collections::HashMap<String, f64>,
    pub indicators: Vec<String>,
    pub confidence: f64,
}

#[derive(Debug, Deserialize)]
pub struct DeviceAnalysisRequest {
    pub device_id: String,
    pub imei: String,
    pub device_data: std::collections::HashMap<String, serde_json::Value>,
}

#[derive(Debug, Serialize)]
pub struct DeviceAnalysisResponse {
    pub device_id: String,
    pub overall_risk_score: f64,
    pub risk_level: String,
    pub health_score: f64,
    pub recommendations: Vec<String>,
    pub insights: Vec<String>,
    pub risk_factors: Vec<String>,
    pub action_items: Vec<String>,
}

#[derive(Debug, Serialize)]
pub struct HealthResponse {
    pub status: String,
    pub timestamp: String,
    pub version: String,
    pub services: std::collections::HashMap<String, bool>,
}

#[derive(Clone)]
pub struct AppState {
    pub imei_service: Option<Arc<dyn ImeiServiceTrait>>,
    pub fraud_service: Option<Arc<dyn FraudServiceTrait>>,
    pub device_service: Option<Arc<dyn DeviceServiceTrait>>,
    pub config: crate::infrastructure::config::Config,
}

pub async fn create_router(state: AppState) -> Router {
    Router::new()
        .route("/health", get(health_check))
        .route("/api/v1/imei/validate", post(validate_imei))
        .route("/api/v1/fraud/score", post(calculate_fraud_score))
        .route("/api/v1/device/analyze", post(analyze_device))
        .route("/api/v1/device/:device_id/risk", get(get_device_risk_profile))
        .layer(CorsLayer::permissive())
        .with_state(state)
}

async fn health_check(
    State(state): State<AppState>,
) -> Result<Json<HealthResponse>, StatusCode> {
    let services = std::collections::HashMap::from([
        ("imei_validation".to_string(), state.imei_service.is_some()),
        ("fraud_detection".to_string(), state.fraud_service.is_some()),
        ("device_intelligence".to_string(), state.device_service.is_some()),
    ]);

    let response = HealthResponse {
        status: "healthy".to_string(),
        timestamp: chrono::Utc::now().to_rfc3339(),
        version: env!("CARGO_PKG_VERSION").to_string(),
        services,
    };

    Ok(Json(response))
}

async fn validate_imei(
    State(state): State<AppState>,
    Json(request): Json<ValidateImeiRequest>,
) -> Result<Json<ValidateImeiResponse>, StatusCode> {
    if state.imei_service.is_none() {
        return Err(StatusCode::SERVICE_UNAVAILABLE);
    }

    let service = state.imei_service.as_ref().unwrap();
    let context = request.context.unwrap_or_else(|| "api_call".to_string());

    match service.validate_imei(&request.imei, &context).await {
        Ok(result) => {
            let response = ValidateImeiResponse {
                imei: result.imei.value,
                is_valid: result.is_valid,
                risk_score: result.risk_score,
                risk_level: format!("{:?}", match result.risk_score {
                    s if s >= 0.8 => RiskLevel::Critical,
                    s if s >= 0.6 => RiskLevel::High,
                    s if s >= 0.3 => RiskLevel::Medium,
                    _ => RiskLevel::Low,
                }),
                validation_errors: result.validation_errors,
                warnings: result.warnings,
                device_info: Some(imei::DeviceInfo {
                    imei: result.imei.value.clone(),
                    tac: result.imei.tac.unwrap_or_default(),
                    manufacturer: result.imei.manufacturer.unwrap_or_default(),
                    model: result.imei.model.unwrap_or_default(),
                    brand: result.imei.brand.unwrap_or_default(),
                    device_type: result.imei.device_type,
                    manufacturing_date: result.imei.manufacturing_date,
                    specifications: result.imei.specifications,
                }),
                recommendations: result.recommendations,
            };

            Ok(Json(response))
        }
        Err(_) => Err(StatusCode::INTERNAL_SERVER_ERROR),
    }
}

async fn calculate_fraud_score(
    State(state): State<AppState>,
    Json(request): Json<FraudScoreRequest>,
) -> Result<Json<FraudScoreResponse>, StatusCode> {
    if state.fraud_service.is_none() {
        return Err(StatusCode::SERVICE_UNAVAILABLE);
    }

    let service = state.fraud_service.as_ref().unwrap();
    let fraud_request = fraud::FraudScoringRequest {
        device_id: request.device_id,
        customer_id: request.customer_id,
        policy_id: request.policy_id,
        claim_amount: request.claim_amount,
        claim_type: request.claim_type,
        claim_data: request.claim_data,
        customer_history: request.customer_history,
        device_history: request.device_history,
        context: "api_call".to_string(),
    };

    match service.calculate_fraud_score(&fraud_request).await {
        Ok(score) => {
            let response = FraudScoreResponse {
                fraud_score: score.overall_score,
                risk_level: format!("{:?}", score.risk_level),
                recommendation: score.recommendation,
                factor_contributions: score.factor_contributions,
                indicators: score.indicators.iter().map(|i| i.description.clone()).collect(),
                confidence: score.confidence,
            };

            Ok(Json(response))
        }
        Err(_) => Err(StatusCode::INTERNAL_SERVER_ERROR),
    }
}

async fn analyze_device(
    State(state): State<AppState>,
    Json(request): Json<DeviceAnalysisRequest>,
) -> Result<Json<DeviceAnalysisResponse>, StatusCode> {
    if state.device_service.is_none() {
        return Err(StatusCode::SERVICE_UNAVAILABLE);
    }

    let service = state.device_service.as_ref().unwrap();
    let device_data = serde_json::to_value(request.device_data)
        .map_err(|_| StatusCode::BAD_REQUEST)?;

    match service.analyze_device(&device_data).await {
        Ok(analysis) => {
            let response = DeviceAnalysisResponse {
                device_id: analysis.device.id,
                overall_risk_score: analysis.device.risk_profile.overall_risk_score,
                risk_level: format!("{:?}", analysis.device.risk_profile.risk_level),
                health_score: analysis.device.health_metrics.overall_health_score,
                recommendations: analysis.recommendations.iter().map(|r| r.description.clone()).collect(),
                insights: analysis.insights,
                risk_factors: analysis.device.risk_profile.risk_factors.iter().map(|f| f.description.clone()).collect(),
                action_items: analysis.action_items.iter().map(|a| a.description.clone()).collect(),
            };

            Ok(Json(response))
        }
        Err(_) => Err(StatusCode::INTERNAL_SERVER_ERROR),
    }
}

async fn get_device_risk_profile(
    State(state): State<AppState>,
    Path(device_id): Path<String>,
    Query(params): Query<std::collections::HashMap<String, String>>,
) -> Result<Json<serde_json::Value>, StatusCode> {
    if state.device_service.is_none() {
        return Err(StatusCode::SERVICE_UNAVAILABLE);
    }

    let imei = params.get("imei").cloned().unwrap_or_default();
    let service = state.device_service.as_ref().unwrap();

    match service.get_risk_profile(&device_id, &imei).await {
        Ok(profile) => {
            let response = serde_json::json!({
                "device_id": device_id,
                "risk_score": profile.overall_risk_score,
                "risk_level": format!("{:?}", profile.risk_level),
                "last_assessed": profile.last_assessed.to_rfc3339(),
                "risk_factors": profile.risk_factors.iter().map(|f| f.description.clone()).collect::<Vec<_>>()
            });
            Ok(Json(response))
        }
        Err(_) => Err(StatusCode::INTERNAL_SERVER_ERROR),
    }
}

pub async fn start_http_server(
    state: AppState,
    host: &str,
    port: u16,
) -> Result<(), Box<dyn std::error::Error>> {
    let addr = format!("{}:{}", host, port);
    let app = create_router(state).into_make_service();

    let listener = tokio::net::TcpListener::bind(&addr).await?;
    info!("Device Intelligence HTTP server listening on {}", addr);

    axum::serve(listener, app).await?;

    Ok(())
}
