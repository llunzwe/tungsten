pub mod device;
pub mod fraud;
pub mod imei;
pub mod risk;

pub use device::*;
pub use fraud::*;
pub use imei::*;
pub use risk::*;

// Common types for domain operations
pub type ValidationResult<T> = Result<T, String>;
