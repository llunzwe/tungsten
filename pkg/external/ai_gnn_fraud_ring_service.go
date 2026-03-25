package external

import (
	"context"
	"fmt"

	"smartsure/pkg/algorithms/graph"
	"smartsure/pkg/algorithms/ml"

	"github.com/sirupsen/logrus"
)

// AIGNNFraudRingService provides fraud ring detection using Graph Neural Networks
type AIGNNFraudRingService struct {
	securityController *AISecurityController
	gnn                *ml.GraphNeuralNetwork
	communityDetection *graph.CommunityDetection
	logger             *logrus.Logger
}

// FraudRingDetectionRequest represents a fraud ring detection request
type FraudRingDetectionRequest struct {
	NetworkData      NetworkData
	UserNodes        []UserNode
	DeviceNodes      []DeviceNode
	ClaimNodes       []ClaimNode
	RelationshipData []Relationship
}

// NetworkData represents network structure
type NetworkData struct {
	AdjacencyMatrix [][]float64
	NodeFeatures    [][]float64
	NodeTypes       []string // "user", "device", "claim"
}

// UserNode represents a user in the network
type UserNode struct {
	UserID        string
	Features      []float64
	RiskScore     float64
	ClaimHistory  int
	DeviceCount   int
}

// DeviceNode represents a device in the network
type DeviceNode struct {
	DeviceID      string
	Features      []float64
	OwnerID       string
	ClaimCount    int
	IMEI          string
}

// ClaimNode represents a claim in the network
type ClaimNode struct {
	ClaimID       string
	Features      []float64
	UserID        string
	DeviceID      string
	Amount        float64
	Status        string
}

// Relationship represents a relationship between nodes
type Relationship struct {
	FromNodeID    string
	ToNodeID      string
	RelationshipType string // "owns", "filed", "associated"
	Weight        float64
}

// FraudRingDetectionResult represents fraud ring detection result
type FraudRingDetectionResult struct {
	FraudRingsDetected []FraudRing
	NetworkScore       float64
	SuspiciousNodes    []SuspiciousNode
	Confidence         float64
	RequiresApproval   bool // Always true for fraud ring detection
	Reasoning          string
}

// FraudRing represents a detected fraud ring
type FraudRing struct {
	RingID          string
	MemberNodes     []string
	RingType        string // "collusion", "identity_theft", "device_ring"
	RiskScore       float64
	Evidence        []string
	RecommendedAction string
}

// SuspiciousNode represents a suspicious node
type SuspiciousNode struct {
	NodeID      string
	NodeType    string
	SuspicionScore float64
	Reasons     []string
}

// NewAIGNNFraudRingService creates a new GNN fraud ring detection service
func NewAIGNNFraudRingService(
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIGNNFraudRingService {
	return &AIGNNFraudRingService{
		securityController: securityController,
		gnn:                ml.NewGraphNeuralNetwork(3, 64, 32),
		communityDetection: nil, // Will be created per request
		logger:             logger,
	}
}

// DetectFraudRings detects fraud rings using GNN and community detection
func (s *AIGNNFraudRingService) DetectFraudRings(ctx context.Context, request *FraudRingDetectionRequest) (*FraudRingDetectionResult, error) {
	// Security check - fraud ring detection is critical and requires approval
	operation := &AIOperation{
		OperationID:      "fraud_ring_detection",
		OperationType:    OperationCritical,
		SecurityLevel:    SecurityLevelHigh,
		Domain:           "fraud",
		RequiresApproval: true,
		Context:          map[string]interface{}{"network_size": len(request.NetworkData.NodeFeatures)},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("fraud ring detection operation not authorized: %w", err)
	}

	if authResult.RequiresApproval {
		s.logger.Info("Fraud ring detection requires human approval")
	}

	// Step 1: Build network graph
	networkData := s.buildNetworkGraph(request)

	// Step 2: Use GNN for node embeddings and predictions
	gnnResult := s.analyzeWithGNN(networkData)

	// Step 3: Use Community Detection for fraud ring identification
	communities := s.detectCommunities(networkData)
	if communities == nil {
		communities = &graph.CommunityResult{
			Communities:     make(map[int][]int),
			NodeCommunities: make(map[int]int),
		}
	}

	// Step 4: Identify fraud rings from communities
	fraudRings := s.identifyFraudRings(communities, gnnResult, request)

	// Step 5: Identify suspicious nodes
	suspiciousNodes := s.identifySuspiciousNodes(gnnResult, request)

	// Step 6: Calculate network risk score
	networkScore := s.calculateNetworkScore(gnnResult, fraudRings, suspiciousNodes)

	// Step 7: Generate reasoning
	reasoning := s.generateReasoning(fraudRings, suspiciousNodes, networkScore)

	// IMPORTANT: Fraud ring detection always requires approval
	result := &FraudRingDetectionResult{
		FraudRingsDetected: fraudRings,
		NetworkScore:       networkScore,
		SuspiciousNodes:    suspiciousNodes,
		Confidence:         s.calculateConfidence(gnnResult, communities),
		RequiresApproval:   true, // Always requires approval
		Reasoning:          reasoning,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("fraud ring detection result validation failed: %w", err)
	}

	return result, nil
}

// buildNetworkGraph builds network graph from request data
func (s *AIGNNFraudRingService) buildNetworkGraph(request *FraudRingDetectionRequest) NetworkData {
	// Build adjacency matrix
	numNodes := len(request.UserNodes) + len(request.DeviceNodes) + len(request.ClaimNodes)
	adjacency := make([][]float64, numNodes)
	for i := range adjacency {
		adjacency[i] = make([]float64, numNodes)
	}

	// Build node features
	nodeFeatures := make([][]float64, 0)
	nodeTypes := make([]string, 0)

	// Add user nodes
	nodeIndex := 0
	userIndexMap := make(map[string]int)
	for _, user := range request.UserNodes {
		features := make([]float64, 0)
		features = append(features, user.RiskScore/100.0)
		features = append(features, float64(user.ClaimHistory)/10.0)
		features = append(features, float64(user.DeviceCount)/5.0)
		features = append(features, user.Features...)
		nodeFeatures = append(nodeFeatures, features)
		nodeTypes = append(nodeTypes, "user")
		userIndexMap[user.UserID] = nodeIndex
		nodeIndex++
	}

	// Add device nodes
	deviceIndexMap := make(map[string]int)
	for _, device := range request.DeviceNodes {
		features := make([]float64, 0)
		features = append(features, float64(device.ClaimCount)/5.0)
		features = append(features, device.Features...)
		nodeFeatures = append(nodeFeatures, features)
		nodeTypes = append(nodeTypes, "device")
		deviceIndexMap[device.DeviceID] = nodeIndex
		nodeIndex++
	}

	// Add claim nodes
	claimIndexMap := make(map[string]int)
	for _, claim := range request.ClaimNodes {
		features := make([]float64, 0)
		features = append(features, claim.Amount/10000.0) // Normalized
		features = append(features, claim.Features...)
		nodeFeatures = append(nodeFeatures, features)
		nodeTypes = append(nodeTypes, "claim")
		claimIndexMap[claim.ClaimID] = nodeIndex
		nodeIndex++
	}

	// Build relationships in adjacency matrix
	for _, rel := range request.RelationshipData {
		fromIdx := s.getNodeIndex(rel.FromNodeID, userIndexMap, deviceIndexMap, claimIndexMap)
		toIdx := s.getNodeIndex(rel.ToNodeID, userIndexMap, deviceIndexMap, claimIndexMap)
		if fromIdx >= 0 && toIdx >= 0 && fromIdx < numNodes && toIdx < numNodes {
			adjacency[fromIdx][toIdx] = rel.Weight
			adjacency[toIdx][fromIdx] = rel.Weight // Undirected
		}
	}

	return NetworkData{
		AdjacencyMatrix: adjacency,
		NodeFeatures:    nodeFeatures,
		NodeTypes:       nodeTypes,
	}
}

// getNodeIndex gets node index from maps
func (s *AIGNNFraudRingService) getNodeIndex(nodeID string, userMap, deviceMap, claimMap map[string]int) int {
	if idx, exists := userMap[nodeID]; exists {
		return idx
	}
	if idx, exists := deviceMap[nodeID]; exists {
		return idx
	}
	if idx, exists := claimMap[nodeID]; exists {
		return idx
	}
	return -1
}

// analyzeWithGNN uses GNN for network analysis
func (s *AIGNNFraudRingService) analyzeWithGNN(networkData NetworkData) *ml.GNNResult {
	// Forward pass through GNN
	result := s.gnn.Forward(networkData.AdjacencyMatrix, networkData.NodeFeatures)
	return result
}

// detectCommunities uses community detection for fraud ring identification
func (s *AIGNNFraudRingService) detectCommunities(networkData NetworkData) *graph.CommunityResult {
	// Build graph for community detection
	graphData := graph.NewGraph()

	// Add edges from adjacency matrix
	for i := range networkData.AdjacencyMatrix {
		for j := range networkData.AdjacencyMatrix[i] {
			if networkData.AdjacencyMatrix[i][j] > 0 {
				graphData.AddEdge(i, j, networkData.AdjacencyMatrix[i][j])
			}
		}
	}

	// Detect communities using Louvain algorithm
	detector := graph.NewCommunityDetection(graphData, 1.0)
	result := detector.Louvain()

	return result
}

// identifyFraudRings identifies fraud rings from communities
func (s *AIGNNFraudRingService) identifyFraudRings(
	communities *graph.CommunityResult,
	gnnResult *ml.GNNResult,
	request *FraudRingDetectionRequest,
) []FraudRing {
	fraudRings := make([]FraudRing, 0)

	if communities == nil || communities.Communities == nil || len(communities.Communities) == 0 {
		return fraudRings
	}

	// Analyze each community for fraud indicators
	communityID := 0
	for _, community := range communities.Communities {
		// Calculate community risk score
		riskScore := s.calculateCommunityRisk(community, gnnResult, request)

		// If risk score is high, it's a potential fraud ring
		if riskScore > 0.6 {
			// Get member nodes
			memberNodes := make([]string, 0)
			for _, nodeIdx := range community {
				if nodeIdx < len(request.NetworkData.NodeTypes) {
					nodeID := s.getNodeID(nodeIdx, request)
					if nodeID != "" {
						memberNodes = append(memberNodes, nodeID)
					}
				}
			}

			// Determine ring type
			ringType := s.determineRingType(community, request)

			// Collect evidence
			evidence := s.collectEvidence(community, request, riskScore)

			fraudRings = append(fraudRings, FraudRing{
				RingID:           fmt.Sprintf("RING-%d", communityID+1),
				MemberNodes:      memberNodes,
				RingType:         ringType,
				RiskScore:        riskScore,
				Evidence:         evidence,
				RecommendedAction: "Investigate fraud ring",
			})
			communityID++
		}
	}

	return fraudRings
}

// calculateCommunityRisk calculates risk score for a community
func (s *AIGNNFraudRingService) calculateCommunityRisk(
	community []int,
	gnnResult *ml.GNNResult,
	request *FraudRingDetectionRequest,
) float64 {
	if len(community) == 0 {
		return 0.0
	}

	riskScore := 0.0

	// Use GNN predictions for nodes in community
	if gnnResult != nil && len(gnnResult.Predictions) > 0 {
		for _, nodeIdx := range community {
			if nodeIdx < len(gnnResult.Predictions) {
				riskScore += gnnResult.Predictions[nodeIdx]
			}
		}
		riskScore /= float64(len(community))
	}

	// Additional risk factors
	// High connectivity within community
	if len(community) > 3 {
		riskScore += 0.2
	}

	// Multiple claims from same community
	claimCount := 0
	for _, nodeIdx := range community {
		if nodeIdx < len(request.NetworkData.NodeTypes) {
			if request.NetworkData.NodeTypes[nodeIdx] == "claim" {
				claimCount++
			}
		}
	}
	if claimCount > 2 {
		riskScore += 0.3
	}

	// Normalize to 0-1
	if riskScore > 1.0 {
		riskScore = 1.0
	}

	return riskScore
}

// determineRingType determines the type of fraud ring
func (s *AIGNNFraudRingService) determineRingType(community []int, request *FraudRingDetectionRequest) string {
	userCount := 0
	deviceCount := 0
	claimCount := 0

	for _, nodeIdx := range community {
		if nodeIdx < len(request.NetworkData.NodeTypes) {
			switch request.NetworkData.NodeTypes[nodeIdx] {
			case "user":
				userCount++
			case "device":
				deviceCount++
			case "claim":
				claimCount++
			}
		}
	}

	if userCount > 2 && claimCount > 2 {
		return "collusion"
	} else if deviceCount > 3 {
		return "device_ring"
	} else if userCount > 1 && claimCount > 1 {
		return "identity_theft"
	}

	return "suspicious_network"
}

// collectEvidence collects evidence for fraud ring
func (s *AIGNNFraudRingService) collectEvidence(
	community []int,
	request *FraudRingDetectionRequest,
	riskScore float64,
) []string {
	evidence := make([]string, 0)

	evidence = append(evidence, fmt.Sprintf("High connectivity: %d nodes", len(community)))
	evidence = append(evidence, fmt.Sprintf("Risk score: %.2f", riskScore))

	// Count node types
	userCount := 0
	claimCount := 0
	for _, nodeIdx := range community {
		if nodeIdx < len(request.NetworkData.NodeTypes) {
			if request.NetworkData.NodeTypes[nodeIdx] == "user" {
				userCount++
			} else if request.NetworkData.NodeTypes[nodeIdx] == "claim" {
				claimCount++
			}
		}
	}

	if userCount > 1 {
		evidence = append(evidence, fmt.Sprintf("Multiple users: %d", userCount))
	}
	if claimCount > 1 {
		evidence = append(evidence, fmt.Sprintf("Multiple claims: %d", claimCount))
	}

	return evidence
}

// getNodeID gets node ID from index
func (s *AIGNNFraudRingService) getNodeID(nodeIdx int, request *FraudRingDetectionRequest) string {
	// This would map back to actual node IDs
	// Simplified for now
	return fmt.Sprintf("NODE-%d", nodeIdx)
}

// identifySuspiciousNodes identifies suspicious nodes
func (s *AIGNNFraudRingService) identifySuspiciousNodes(
	gnnResult *ml.GNNResult,
	request *FraudRingDetectionRequest,
) []SuspiciousNode {
	suspiciousNodes := make([]SuspiciousNode, 0)

	if gnnResult == nil || len(gnnResult.Predictions) == 0 {
		return suspiciousNodes
	}

	// Nodes with high prediction scores are suspicious
	for i, prediction := range gnnResult.Predictions {
		if prediction > 0.7 && i < len(request.NetworkData.NodeTypes) {
			reasons := make([]string, 0)
			reasons = append(reasons, fmt.Sprintf("High GNN prediction score: %.2f", prediction))

			suspiciousNodes = append(suspiciousNodes, SuspiciousNode{
				NodeID:        fmt.Sprintf("NODE-%d", i),
				NodeType:      request.NetworkData.NodeTypes[i],
				SuspicionScore: prediction,
				Reasons:       reasons,
			})
		}
	}

	return suspiciousNodes
}

// calculateNetworkScore calculates overall network risk score
func (s *AIGNNFraudRingService) calculateNetworkScore(
	gnnResult *ml.GNNResult,
	fraudRings []FraudRing,
	suspiciousNodes []SuspiciousNode,
) float64 {
	score := 0.0

	// Fraud rings contribute to score
	if len(fraudRings) > 0 {
		ringScore := 0.0
		for _, ring := range fraudRings {
			ringScore += ring.RiskScore
		}
		ringScore /= float64(len(fraudRings))
		score += ringScore * 0.5
	}

	// Suspicious nodes contribute to score
	if len(suspiciousNodes) > 0 {
		nodeScore := 0.0
		for _, node := range suspiciousNodes {
			nodeScore += node.SuspicionScore
		}
		nodeScore /= float64(len(suspiciousNodes))
		score += nodeScore * 0.3
	}

	// GNN graph embedding contributes
	if gnnResult != nil && len(gnnResult.GraphEmbedding) > 0 {
		embeddingScore := 0.0
		for _, val := range gnnResult.GraphEmbedding {
			embeddingScore += val
		}
		embeddingScore /= float64(len(gnnResult.GraphEmbedding))
		score += embeddingScore * 0.2
	}

	if score > 1.0 {
		score = 1.0
	}

	return score
}

// generateReasoning generates reasoning for fraud ring detection
func (s *AIGNNFraudRingService) generateReasoning(
	fraudRings []FraudRing,
	suspiciousNodes []SuspiciousNode,
	networkScore float64,
) string {
	reasoning := fmt.Sprintf("Network analysis detected %d potential fraud rings with network risk score %.2f. ", len(fraudRings), networkScore)

	if len(fraudRings) > 0 {
		reasoning += "Fraud rings identified: "
		for i, ring := range fraudRings {
			if i > 0 {
				reasoning += ", "
			}
			reasoning += fmt.Sprintf("%s (type: %s, risk: %.2f)", ring.RingID, ring.RingType, ring.RiskScore)
		}
		reasoning += ". "
	}

	if len(suspiciousNodes) > 0 {
		reasoning += fmt.Sprintf("%d suspicious nodes identified. ", len(suspiciousNodes))
	}

	reasoning += "All fraud ring detections require human investigation and approval."

	return reasoning
}

// calculateConfidence calculates confidence in fraud ring detection
func (s *AIGNNFraudRingService) calculateConfidence(
	gnnResult *ml.GNNResult,
	communities *graph.CommunityResult,
) float64 {
	confidence := 0.5

	// GNN confidence
	if gnnResult != nil && len(gnnResult.GraphEmbedding) > 0 {
		// Higher embedding variance = lower confidence
		mean := 0.0
		for _, val := range gnnResult.GraphEmbedding {
			mean += val
		}
		mean /= float64(len(gnnResult.GraphEmbedding))

		variance := 0.0
		for _, val := range gnnResult.GraphEmbedding {
			diff := val - mean
			variance += diff * diff
		}
		variance /= float64(len(gnnResult.GraphEmbedding))

		confidence += (1.0 - variance) * 0.3
	}

	// Community detection confidence
	if communities != nil && communities.NumCommunities > 0 {
		// More communities = more structure = higher confidence
		communityConfidence := 1.0 - (1.0 / float64(communities.NumCommunities+1))
		if communityConfidence < 0 {
			communityConfidence = 0
		}
		if communityConfidence > 1 {
			communityConfidence = 1
		}
		confidence += communityConfidence * 0.2
	}

	if confidence > 1.0 {
		confidence = 1.0
	}

	return confidence
}

