fn main() -> Result<(), Box<dyn std::error::Error>> {
    // Try to compile protobuf, but don't fail if protoc is not available
    match tonic_build::compile_protos("proto/device_intelligence.proto") {
        Ok(_) => println!("cargo:warning=gRPC code generated successfully"),
        Err(e) => {
            println!("cargo:warning=Failed to generate gRPC code: {}", e);
            println!("cargo:warning=This is expected in development environments without protoc installed");
            println!("cargo:warning=The generated code should be committed to version control");
        }
    }
    Ok(())
}
