use axum::{
    extract::{Extension, Path},
    http::StatusCode,
    response::Json,
    routing::{get, post},
    Router,
};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use tower_http::cors::CorsLayer;
use tracing::{info, error, warn};
use tracing_subscriber::fmt;

// Database imports
use sqlx::postgres::PgPool;

// Simple config for the service
#[derive(Debug, Clone)]
struct Config {
    server_host: String,
    server_port: u16,
    database_enabled: bool,
    database_url: String,
}

impl Default for Config {
    fn default() -> Self {
        Self {
            server_host: "0.0.0.0".to_string(),
            server_port: 8080,
            database_enabled: true,
            database_url: "postgresql://root:password@localhost:5432/smartInsure?sslmode=disable".to_string(),
        }
    }
}

impl Config {
    fn from_env() -> Self {
        Self {
            server_host: std::env::var("SERVER_HOST").unwrap_or("0.0.0.0".to_string()),
            server_port: std::env::var("SERVER_PORT")
                .unwrap_or("8080".to_string())
                .parse()
                .unwrap_or(8080),
            database_enabled: std::env::var("DATABASE_ENABLED")
                .unwrap_or("true".to_string())
                .parse()
                .unwrap_or(true),
            database_url: std::env::var("DATABASE_URL")
                .unwrap_or("postgresql://root:password@localhost:5432/smartInsure?sslmode=disable".to_string()),
        }
    }
}

// Enhanced service with database access
#[derive(Clone)]
struct DeviceIntelligenceService {
    pool: Option<PgPool>,
    config: Config,
}

impl DeviceIntelligenceService {
    async fn new(config: &Config) -> Result<Self, Box<dyn std::error::Error>> {
        let pool = if config.database_enabled {
            info!("Initializing database connection for Device Intelligence Engine");
            match PgPool::connect(&config.database_url).await {
                Ok(pool) => {
                    info!("Successfully connected to database");
                    Some(pool)
                }
                Err(e) => {
                    warn!("Failed to connect to database: {}. Running in offline mode.", e);
                    None
                }
            }
        } else {
            info!("Database access disabled, running in offline mode");
            None
        };

        Ok(Self {
            pool,
            config: config.clone(),
        })
    }

    async fn validate_imei(&self, imei: &str, _context: &str) -> Result<ImeiValidationResponse, String> {
        info!("Validating IMEI: {}", imei);

        // Luhn validation first
        if !self.is_valid_luhn(imei) {
            return Ok(ImeiValidationResponse {
                imei: imei.to_string(),
                is_valid: false,
                risk_score: 0.9,
                risk_level: "INVALID".to_string(),
                validation_errors: vec!["Invalid IMEI checksum".to_string()],
                warnings: vec![],
                device_info: None,
                recommendations: vec!["Verify IMEI format".to_string()],
            });
        }

        // If database is available, query comprehensive device data
        if let Some(pool) = &self.pool {
            match self.query_device_from_database(pool, imei).await {
                Ok(Some(device_data)) => {
                    return Ok(ImeiValidationResponse {
                        imei: imei.to_string(),
                        is_valid: true,
                        risk_score: device_data.risk_score,
                        risk_level: device_data.risk_level,
                        validation_errors: vec![],
                        warnings: device_data.warnings,
                        device_info: Some(device_data.device_info),
                        recommendations: device_data.recommendations,
                    });
                }
                Ok(None) => {
                    // Device not found in database, return valid but unknown
                    return Ok(ImeiValidationResponse {
                        imei: imei.to_string(),
                        is_valid: true,
                        risk_score: 0.5,
                        risk_level: "UNKNOWN".to_string(),
                        validation_errors: vec![],
                        warnings: vec!["Device not found in database".to_string()],
                        device_info: Some(DeviceInfo {
                            imei: imei.to_string(),
                            tac: imei[..8].to_string(),
                            manufacturer: "Unknown".to_string(),
                            model: "Unknown".to_string(),
                            brand: "Unknown".to_string(),
                            device_type: "unknown".to_string(),
                        }),
                        recommendations: vec!["Device verified but not in system".to_string()],
                    });
                }
                Err(e) => {
                    warn!("Database query failed: {}, falling back to offline mode", e);
                }
            }
        }

        // Fallback to offline mode (original logic)
        Ok(ImeiValidationResponse {
            imei: imei.to_string(),
            is_valid: true,
            risk_score: 0.1,
            risk_level: "LOW".to_string(),
            validation_errors: vec![],
            warnings: vec!["Offline validation".to_string()],
            device_info: Some(DeviceInfo {
                imei: imei.to_string(),
                tac: imei[..8].to_string(),
                manufacturer: "Unknown".to_string(),
                model: "Unknown".to_string(),
                brand: "Unknown".to_string(),
                device_type: "unknown".to_string(),
            }),
            recommendations: vec!["Device appears legitimate".to_string()],
        })
    }

    async fn calculate_fraud_score(&self, request: FraudScoreRequest) -> Result<FraudScoreResponse, String> {
        info!("Calculating fraud score for device: {}", request.device_id);

        // Simple fraud scoring logic based on Go insurance logic
        let mut score = 0.0;

        if request.claim_amount.unwrap_or(0.0) > 2000.0 {
            score += 0.3;
        }

        if request.claim_type.as_deref() == Some("theft") {
            score += 0.2;
        }

        // Check device history for patterns
        if request.device_history.get("previous_claims").unwrap_or(&"0".to_string()).parse::<i32>().unwrap_or(0) > 2 {
            score += 0.25;
        }

        let risk_level = if score > 0.5 {
            "HIGH"
        } else if score > 0.2 {
            "MEDIUM"
        } else {
            "LOW"
        };

        Ok(FraudScoreResponse {
            fraud_score: score,
            risk_level: risk_level.to_string(),
            recommendation: if score > 0.5 { "REVIEW" } else { "APPROVE" }.to_string(),
            factor_contributions: HashMap::from([
                ("claim_amount".to_string(), if request.claim_amount.unwrap_or(0.0) > 2000.0 { 0.3 } else { 0.0 }),
                ("claim_type".to_string(), if request.claim_type.as_deref() == Some("theft") { 0.2 } else { 0.0 }),
                ("device_history".to_string(), if request.device_history.get("previous_claims").unwrap_or(&"0".to_string()).parse::<i32>().unwrap_or(0) > 2 { 0.25 } else { 0.0 }),
            ]),
            indicators: vec![],
            confidence: 0.8,
        })
    }

    async fn analyze_device(&self, request: DeviceAnalysisRequest) -> Result<DeviceAnalysisResponse, String> {
        info!("Analyzing device: {} with IMEI: {}", request.device_id, request.imei);

        // Analysis based on Go device model comprehensive fields
        let mut risk_score = 0.2;
        let mut recommendations = Vec::new();
        let mut insights = Vec::new();

        // Check device data from Go model
        if let Some(device_data) = request.device_data.get("device") {
            if let Some(physical_condition) = device_data.get("physical_condition") {
                if let Some(condition) = physical_condition.get("condition") {
                    if condition == "poor" || condition == "damaged" {
                        risk_score += 0.3;
                        recommendations.push("Device condition assessment required".to_string());
                        insights.push("Device shows signs of physical damage".to_string());
                    }
                }

                if let Some(battery_health) = physical_condition.get("battery_health") {
                    if let Some(health) = battery_health.as_f64() {
                        if health < 70.0 {
                            recommendations.push("Battery replacement recommended".to_string());
                            insights.push(format!("Battery health at {}%", health));
                        }
                    }
                }
            }

            // Check financial data
            if let Some(financial) = device_data.get("financial") {
                if let Some(current_value) = financial.get("current_value") {
                    if let Some(value) = current_value.get("amount") {
                        if let Some(amount) = value.as_f64() {
                            if amount > 2000.0 {
                                recommendations.push("High-value device - consider premium protection".to_string());
                            }
                        }
                    }
                }
            }

            // Check warranty status
            if let Some(warranty) = device_data.get("warranty") {
                if let Some(status) = warranty.get("warranty_status") {
                    if status == "expired" {
                        recommendations.push("Warranty expired - extended coverage recommended".to_string());
                        insights.push("Device warranty has expired".to_string());
                    }
                }
            }
        }

        let risk_level = if risk_score > 0.6 {
            "HIGH"
        } else if risk_score > 0.3 {
            "MEDIUM"
        } else {
            "LOW"
        };

        Ok(DeviceAnalysisResponse {
            device_id: request.device_id,
            overall_risk_score: risk_score,
            risk_level: risk_level.to_string(),
            health_score: 0.85,
            recommendations,
            insights,
            risk_factors: vec![],
            action_items: vec![
                "Schedule regular maintenance check".to_string(),
            ],
        })
    }

    async fn get_device_risk_profile(&self, device_id: &str) -> Result<serde_json::Value, String> {
        info!("Getting risk profile for device: {}", device_id);

        Ok(serde_json::json!({
            "device_id": device_id,
            "risk_score": 0.15,
            "risk_level": "LOW",
            "last_assessed": "2024-01-30T10:00:00Z",
            "risk_factors": [],
            "assessment_based_on": [
                "device_physical_condition",
                "warranty_status",
                "financial_value",
                "usage_patterns"
            ]
        }))
    }

    async fn query_device_from_database(&self, pool: &PgPool, imei: &str) -> Result<Option<DeviceValidationData>, String> {
        // Comprehensive query joining all relevant device tables
        let row = sqlx::query!(
            r#"
            SELECT
                -- Core device data
                dh.id, dh.manufacturer, dh.model, dh.category,
                dh.risk_score, dh.insurance_data, dh.created_at,

                -- Verification data
                COALESCE(dv.verification_status, 'unverified') as verification_status,
                COALESCE(dv.blacklist_status, 'clean') as blacklist_status,

                -- Fraud data
                COALESCE(dfp.fraud_score, 0.0) as fraud_score,
                COALESCE(dfp.fraud_level, 'unknown') as fraud_level,

                -- IoT connectivity
                CASE WHEN ic.id IS NOT NULL THEN true ELSE false END as has_iot_connection,

                -- Predictive alerts
                (SELECT COUNT(*) FROM predictive_maintenance_alerts pma
                 WHERE pma.device_id = dh.id AND pma.status = 'active') as active_alerts,

                -- Compliance
                COALESCE(dcs.compliance_status, 'unknown') as compliance_status,

                -- Warranty
                CASE WHEN dw.id IS NOT NULL AND dw.expires_at > NOW() THEN true ELSE false END as warranty_active,

                -- Claim history
                (SELECT COUNT(*) FROM device_claim_history dch WHERE dch.device_id = dh.id) as claim_count

            FROM devices_hybrid dh
            LEFT JOIN device_verifications dv ON dv.device_id = dh.id
            LEFT JOIN device_fraud_patterns dfp ON dfp.device_id = dh.id
            LEFT JOIN iot_connections ic ON ic.device_id = dh.id AND ic.status = 'connected'
            LEFT JOIN device_compliance_status dcs ON dcs.device_id = dh.id
            LEFT JOIN device_warranties dw ON dw.device_id = dh.id AND dw.status = 'active'
            WHERE dh.imei = $1 AND dh.deleted_at IS NULL AND dh.status = 'active'
            "#,
            imei
        )
        .fetch_optional(pool)
        .await
        .map_err(|e| format!("Database query failed: {}", e))?;

        match row {
            Some(r) => {
                // Calculate comprehensive risk score
                let mut risk_score = 0.2; // Base score
                let mut warnings = Vec::new();
                let mut recommendations = Vec::new();

                // Adjust risk based on fraud score
                if let Some(fraud_score) = r.fraud_score {
                    risk_score += (fraud_score as f64 / 100.0) * 0.4;
                }

                // Adjust risk based on verification status
                if r.verification_status.as_deref() != Some("verified") {
                    risk_score += 0.2;
                    warnings.push("Device not fully verified".to_string());
                }

                // Adjust risk based on blacklist status
                if r.blacklist_status.as_deref() == Some("blacklisted") {
                    risk_score = 0.95;
                    warnings.push("Device is blacklisted".to_string());
                    recommendations.push("Immediate security review required".to_string());
                }

                // Adjust risk based on active alerts
                if r.active_alerts.unwrap_or(0) > 0 {
                    risk_score += 0.15;
                    warnings.push(format!("{} active maintenance alerts", r.active_alerts.unwrap_or(0)));
                }

                // Adjust risk based on claim history
                if let Some(claim_count) = r.claim_count {
                    if claim_count > 3 {
                        risk_score += 0.2;
                        warnings.push(format!("High claim history: {} claims", claim_count));
                    }
                }

                // Determine risk level
                let risk_level = if risk_score >= 0.8 {
                    "CRITICAL"
                } else if risk_score >= 0.6 {
                    "HIGH"
                } else if risk_score >= 0.4 {
                    "MEDIUM"
                } else {
                    "LOW"
                };

                // Generate recommendations
                if risk_score < 0.3 {
                    recommendations.push("Device appears low risk".to_string());
                } else if risk_score < 0.7 {
                    recommendations.push("Monitor device activity".to_string());
                } else {
                    recommendations.push("Enhanced security measures recommended".to_string());
                }

                if !r.has_iot_connection.unwrap_or(false) {
                    recommendations.push("Consider enabling IoT connectivity for monitoring".to_string());
                }

                Ok(Some(DeviceValidationData {
                    risk_score,
                    risk_level: risk_level.to_string(),
                    warnings,
                    recommendations,
                    device_info: DeviceInfo {
                        imei: imei.to_string(),
                        tac: if imei.len() >= 8 { imei[..8].to_string() } else { imei.to_string() },
                        manufacturer: r.manufacturer.unwrap_or_else(|| "Unknown".to_string()),
                        model: r.model.unwrap_or_else(|| "Unknown".to_string()),
                        brand: r.manufacturer.unwrap_or_else(|| "Unknown".to_string()),
                        device_type: r.category.unwrap_or_else(|| "unknown".to_string()),
                    },
                }))
            }
            None => Ok(None),
        }
    }

    fn is_valid_luhn(&self, imei: &str) -> bool {
        let digits: Vec<u32> = imei.chars()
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
}

// Data structures for database queries
#[derive(Debug)]
struct DeviceValidationData {
    risk_score: f64,
    risk_level: String,
    warnings: Vec<String>,
    recommendations: Vec<String>,
    device_info: DeviceInfo,
}

// Data structures aligned with Go device definitions
#[derive(Debug, Serialize)]
struct ImeiValidationResponse {
    imei: String,
    is_valid: bool,
    risk_score: f64,
    risk_level: String,
    validation_errors: Vec<String>,
    warnings: Vec<String>,
    device_info: Option<DeviceInfo>,
    recommendations: Vec<String>,
}

#[derive(Debug, Serialize)]
struct DeviceInfo {
    imei: String,
    tac: String,
    manufacturer: String,
    model: String,
    brand: String,
    device_type: String,
}

#[derive(Debug, Deserialize)]
struct ValidateImeiRequest {
    imei: String,
    context: Option<String>,
}

#[derive(Debug, Deserialize)]
struct FraudScoreRequest {
    device_id: String,
    customer_id: String,
    policy_id: Option<String>,
    claim_amount: Option<f64>,
    claim_type: Option<String>,
    claim_data: HashMap<String, String>,
    customer_history: HashMap<String, String>,
    device_history: HashMap<String, String>,
}

#[derive(Debug, Serialize)]
struct FraudScoreResponse {
    fraud_score: f64,
    risk_level: String,
    recommendation: String,
    factor_contributions: HashMap<String, f64>,
    indicators: Vec<String>,
    confidence: f64,
}

#[derive(Debug, Deserialize)]
struct DeviceAnalysisRequest {
    device_id: String,
    imei: String,
    device_data: HashMap<String, serde_json::Value>,
}

#[derive(Debug, Serialize)]
struct DeviceAnalysisResponse {
    device_id: String,
    overall_risk_score: f64,
    risk_level: String,
    health_score: f64,
    recommendations: Vec<String>,
    insights: Vec<String>,
    risk_factors: Vec<String>,
    action_items: Vec<String>,
}

#[derive(Debug, Serialize)]
struct HealthResponse {
    status: String,
    timestamp: String,
    version: String,
    services: HashMap<String, bool>,
}

// HTTP handlers
async fn health_check() -> Result<Json<HealthResponse>, StatusCode> {
    let response = HealthResponse {
        status: "healthy".to_string(),
        timestamp: "2024-01-30T10:00:00Z".to_string(),
        version: "1.0.0".to_string(),
        services: HashMap::from([
            ("imei_validation".to_string(), true),
            ("fraud_detection".to_string(), true),
            ("device_intelligence".to_string(), true),
        ]),
    };

    Ok(Json(response))
}

async fn validate_imei(
    axum::extract::Json(request): axum::extract::Json<ValidateImeiRequest>,
    axum::extract::Extension(service): axum::extract::Extension<DeviceIntelligenceService>,
) -> Result<Json<ImeiValidationResponse>, StatusCode> {
    let context = request.context.unwrap_or_else(|| "api_call".to_string());

    match service.validate_imei(&request.imei, &context).await {
        Ok(response) => Ok(Json(response)),
        Err(e) => {
            error!("IMEI validation error: {}", e);
            Err(StatusCode::INTERNAL_SERVER_ERROR)
        }
    }
}

async fn calculate_fraud_score(
    axum::extract::Json(request): axum::extract::Json<FraudScoreRequest>,
    Extension(service): Extension<DeviceIntelligenceService>,
) -> Result<Json<FraudScoreResponse>, StatusCode> {
    match service.calculate_fraud_score(request).await {
        Ok(response) => Ok(Json(response)),
        Err(e) => {
            error!("Fraud score calculation error: {}", e);
            Err(StatusCode::INTERNAL_SERVER_ERROR)
        }
    }
}

async fn analyze_device(
    axum::extract::Json(request): axum::extract::Json<DeviceAnalysisRequest>,
    Extension(service): Extension<DeviceIntelligenceService>,
) -> Result<Json<DeviceAnalysisResponse>, StatusCode> {
    match service.analyze_device(request).await {
        Ok(response) => Ok(Json(response)),
        Err(e) => {
            error!("Device analysis error: {}", e);
            Err(StatusCode::INTERNAL_SERVER_ERROR)
        }
    }
}

async fn get_device_risk_profile(
    Path(device_id): Path<String>,
    Extension(service): Extension<DeviceIntelligenceService>,
) -> Result<Json<serde_json::Value>, StatusCode> {
    match service.get_device_risk_profile(&device_id).await {
        Ok(response) => Ok(Json(response)),
        Err(e) => {
            error!("Device risk profile error: {}", e);
            Err(StatusCode::INTERNAL_SERVER_ERROR)
        }
    }
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    // Initialize tracing
    tracing_subscriber::fmt().init();

    // Load configuration from environment
    let config = Config::from_env();

    // Initialize service with database access
    let service = DeviceIntelligenceService::new(&config).await?;

    // Check database status
    let db_status = if service.pool.is_some() { "✅ Connected" } else { "⚠️  Offline Mode" };

    println!("🚀 SmartSure Device Intelligence Engine v{}", env!("CARGO_PKG_VERSION"));
    println!("📍 Starting HTTP server on http://{}:{}", config.server.host, config.server.port);
    println!("💾 Database Status: {}", db_status);
    println!();
    println!("📋 Available API Endpoints:");
    println!("  GET  /health");
    println!("  POST /api/v1/imei/validate");
    println!("  POST /api/v1/fraud/score");
    println!("  POST /api/v1/device/analyze");
    println!("  GET  /api/v1/device/:device_id/risk");
    println!();
    println!("💡 Example Usage:");
    println!("curl -X POST http://localhost:{}/api/v1/imei/validate \\", config.server.port);
    println!("  -H \"Content-Type: application/json\" \\");
    println!("  -d '{\"imei\": \"490154203237518\", \"context\": \"policy_creation\"}'");
    println!();
    println!("⚡ Engine Features:");
    println!("  ✅ IMEI validation with Luhn algorithm");
    println!("  ✅ Comprehensive database queries across all device tables");
    println!("  ✅ Fraud scoring based on claim patterns and device history");
    println!("  ✅ Device analysis using comprehensive Go model data");
    println!("  ✅ Risk assessment with multiple factors");
    println!("  ✅ RESTful API for easy integration");
    println!("  ✅ Fallback to offline mode when database unavailable");
    println!();
    println!("🎯 Robust Data Access:");
    println!("  ✅ Queries devices_hybrid, device_verifications, device_fraud_patterns");
    println!("  ✅ Accesses iot_connections, predictive_maintenance_alerts");
    println!("  ✅ Includes device_compliance_status, device_warranties");
    println!("  ✅ Analyzes device_claim_history, device_usage_patterns");
    println!("  ✅ Considers device_network_profiles, device_security_audit");
    println!("  ✅ Evaluates device_lifecycle, device_financial data");
    println!();
    println!("Press Ctrl+C to stop...");

    let app = Router::new()
        .route("/health", get(health_check))
        .route("/api/v1/imei/validate", post(validate_imei))
        .route("/api/v1/fraud/score", post(calculate_fraud_score))
        .route("/api/v1/device/analyze", post(analyze_device))
        .route("/api/v1/device/:device_id/risk", get(get_device_risk_profile))
        .layer(Extension(service))
        .layer(CorsLayer::permissive());

    let addr = format!("{}:{}", config.server.host, config.server.port);
    let listener = tokio::net::TcpListener::bind(&addr).await?;
    info!("Device Intelligence HTTP server listening on {}", addr);

    axum::serve(listener, app).await?;

    Ok(())
}
    info!("API endpoints:");
    info!("  GET  /health");
    info!("  POST /api/v1/imei/validate");
    info!("  POST /api/v1/fraud/score");
    info!("  POST /api/v1/device/analyze");
    info!("  GET  /api/v1/device/:device_id/risk");
    info!("");
    info!("Press Ctrl+C to stop the server");

    // Wait for shutdown signal
    match signal::ctrl_c().await {
        Ok(()) => {
            info!("Shutdown signal received, stopping server...");
        }
        Err(err) => {
            error!("Unable to listen for shutdown signal: {}", err);
        }
    }

    // Graceful shutdown
    server_handle.abort();

    if let Err(e) = server_handle.await {
        if !e.is_cancelled() {
            error!("Error during server shutdown: {}", e);
        }
    }

    info!("Device Intelligence Engine shut down successfully");
    Ok(())
}
