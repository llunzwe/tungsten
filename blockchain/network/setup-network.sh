#!/bin/bash

# SmartSure Insurance Network Setup Script
# This script sets up the Hyperledger Fabric network for the insurance platform

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Function to print status messages
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Docker and Docker Compose are available
check_prerequisites() {
    print_status "Checking prerequisites..."

    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed or not in PATH"
        exit 1
    fi

    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose is not installed or not in PATH"
        exit 1
    fi

    print_success "Prerequisites check passed"
}

# Generate cryptographic material
generate_crypto() {
    print_status "Generating cryptographic material..."

    if [ ! -d "../config/crypto-config" ]; then
        mkdir -p ../config/crypto-config
    fi

    # Use cryptogen to generate certificates
    if command -v cryptogen &> /dev/null; then
        cryptogen generate --config=../config/crypto-config.yaml --output=../config/crypto-config
        print_success "Cryptographic material generated"
    else
        print_warning "cryptogen not found. Please install Hyperledger Fabric binaries"
        print_status "You can download from: https://github.com/hyperledger/fabric/releases"
        exit 1
    fi
}

# Generate genesis block and channel configuration
generate_artifacts() {
    print_status "Generating genesis block and channel artifacts..."

    if [ ! -d "../config/channel-artifacts" ]; then
        mkdir -p ../config/channel-artifacts
    fi

    # Generate genesis block
    if command -v configtxgen &> /dev/null; then
        export FABRIC_CFG_PATH=$PWD/../config
        configtxgen -profile InsuranceOrdererGenesis -channelID system-channel -outputBlock ../config/channel-artifacts/genesis.block
        print_success "Genesis block generated"

        # Generate channel configuration
        configtxgen -profile InsuranceChannel -outputCreateChannelTx ../config/channel-artifacts/channel.tx -channelID policy-channel
        print_success "Channel configuration generated"

        # Generate anchor peer update
        configtxgen -profile InsuranceChannel -outputAnchorPeersUpdate ../config/channel-artifacts/InsurerMSPanchors.tx -channelID policy-channel -asOrg InsurerMSP
        print_success "Anchor peer update generated"
    else
        print_warning "configtxgen not found. Please install Hyperledger Fabric binaries"
        exit 1
    fi
}

# Start the network
start_network() {
    print_status "Starting Hyperledger Fabric network..."

    # Ensure we're in the network directory
    cd "$(dirname "$0")"

    # Start the network
    docker-compose up -d

    print_success "Network containers started"

    # Wait for services to be ready
    print_status "Waiting for network to be ready..."
    sleep 10

    # Check if services are running
    if docker ps | grep -q "orderer.insurer.example.com"; then
        print_success "Orderer is running"
    else
        print_error "Orderer failed to start"
        exit 1
    fi

    if docker ps | grep -q "peer0.insurer.example.com"; then
        print_success "Peer is running"
    else
        print_error "Peer failed to start"
        exit 1
    fi

    if docker ps | grep -q "couchdb"; then
        print_success "CouchDB is running"
    else
        print_warning "CouchDB not running (optional)"
    fi
}

# Create and join channel
setup_channel() {
    print_status "Setting up channel..."

    # Wait for peer to be ready
    sleep 5

    # Create channel
    docker exec cli peer channel create -o orderer.insurer.example.com:7050 -c policy-channel -f ./channel-artifacts/channel.tx --outputBlock ./channel-artifacts/policy-channel.block

    if [ $? -eq 0 ]; then
        print_success "Channel created"
    else
        print_error "Failed to create channel"
        exit 1
    fi

    # Join peer to channel
    docker exec cli peer channel join -b ./channel-artifacts/policy-channel.block

    if [ $? -eq 0 ]; then
        print_success "Peer joined channel"
    else
        print_error "Failed to join channel"
        exit 1
    fi

    # Update anchor peer
    docker exec cli peer channel update -o orderer.insurer.example.com:7050 -c policy-channel -f ./channel-artifacts/InsurerMSPanchors.tx

    if [ $? -eq 0 ]; then
        print_success "Anchor peer updated"
    else
        print_error "Failed to update anchor peer"
    fi
}

# Package and install chaincodes
setup_chaincodes() {
    print_status "Setting up chaincodes..."

    # Package policy chaincode
    docker exec cli peer lifecycle chaincode package insurance.tar.gz --path github.com/chaincode/policy --lang golang --label insurance_1.0

    # Install on peer
    docker exec cli peer lifecycle chaincode install insurance.tar.gz

    # Approve for organization
    PACKAGE_ID=$(docker exec cli peer lifecycle chaincode queryinstalled | grep "insurance_1.0" | awk '{print $3}' | sed 's/,$//')
    docker exec cli peer lifecycle chaincode approveformyorg -o orderer.insurer.example.com:7050 --channelID policy-channel --name insurance --version 1.0 --sequence 1 --package-id $PACKAGE_ID

    # Check commit readiness
    docker exec cli peer lifecycle chaincode checkcommitreadiness --channelID policy-channel --name insurance --version 1.0 --sequence 1

    # Commit chaincode
    docker exec cli peer lifecycle chaincode commit -o orderer.insurer.example.com:7050 --channelID policy-channel --name insurance --version 1.0 --sequence 1

    print_success "Chaincodes deployed"
}

# Main execution
main() {
    echo "🚀 SmartSure Insurance Network Setup"
    echo "===================================="

    check_prerequisites
    generate_crypto
    generate_artifacts
    start_network
    setup_channel
    setup_chaincodes

    echo ""
    print_success "🎉 SmartSure Insurance Network Setup Complete!"
    echo ""
    echo "Network Information:"
    echo "  Orderer: orderer.insurer.example.com:7050"
    echo "  Peer: peer0.insurer.example.com:7051"
    echo "  Channel: policy-channel"
    echo "  Chaincode: insurance (version 1.0)"
    echo ""
    echo "To stop the network:"
    echo "  cd blockchain/network && docker-compose down"
    echo ""
    echo "To view logs:"
    echo "  docker logs peer0.insurer.example.com"
    echo "  docker logs orderer.insurer.example.com"
}

# Handle command line arguments
case "${1:-}" in
    --help|-h)
        echo "SmartSure Insurance Network Setup Script"
        echo ""
        echo "Usage: $0 [command]"
        echo ""
        echo "Commands:"
        echo "  (no command)    Run full setup"
        echo "  --crypto        Generate cryptographic material only"
        echo "  --artifacts     Generate artifacts only"
        echo "  --start         Start network only"
        echo "  --channel       Setup channel only"
        echo "  --chaincode     Setup chaincode only"
        echo "  --help, -h      Show this help"
        exit 0
        ;;
    --crypto)
        check_prerequisites
        generate_crypto
        ;;
    --artifacts)
        generate_artifacts
        ;;
    --start)
        start_network
        ;;
    --channel)
        setup_channel
        ;;
    --chaincode)
        setup_chaincodes
        ;;
    *)
        main
        ;;
esac
