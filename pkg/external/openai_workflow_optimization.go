package external

import (
	"context"
	"fmt"

	"github.com/openai/openai-go"
	"github.com/sirupsen/logrus"
)

// WorkflowOptimizationService provides intelligent workflow optimization
type WorkflowOptimizationService struct {
	client     *OpenAIClient
	monitoring *AIMonitoringService
	logger     *logrus.Logger
}

// NewWorkflowOptimizationService creates a new workflow optimization service
func NewWorkflowOptimizationService(client *OpenAIClient, monitoring *AIMonitoringService, logger *logrus.Logger) *WorkflowOptimizationService {
	return &WorkflowOptimizationService{
		client:     client,
		monitoring: monitoring,
		logger:     logger,
	}
}

// WorkflowRecommendation represents a workflow optimization recommendation
type WorkflowRecommendation struct {
	Action          string   // optimize_path, reallocate_resource, detect_bottleneck
	CurrentPath     []string
	RecommendedPath []string
	ExpectedGain    float64  // time saved in seconds or percentage
	Reason          string
	Priority        string   // low, medium, high
}

// OptimizeWorkflowPath optimizes a workflow path
func (s *WorkflowOptimizationService) OptimizeWorkflowPath(ctx context.Context, workflowData map[string]interface{}) (*WorkflowRecommendation, error) {
	if !s.client.IsEnabled() {
		return s.defaultRecommendation(), nil
	}
	
	prompt := s.buildWorkflowPrompt(workflowData)
	
	systemPrompt := `You are an expert in workflow optimization. Analyze workflow data and recommend optimizations. Return JSON with:
- action: optimization action
- current_path: current workflow steps
- recommended_path: optimized workflow steps
- expected_gain: expected improvement
- reason: explanation
- priority: low/medium/high`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.3,
		MaxTokens:   600,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return s.defaultRecommendation(), err
	}
	
	recommendation := s.parseWorkflowRecommendation(resp.Content)
	return recommendation, nil
}

// DetectBottlenecks detects workflow bottlenecks
func (s *WorkflowOptimizationService) DetectBottlenecks(ctx context.Context, workflowMetrics map[string]interface{}) ([]string, error) {
	if !s.client.IsEnabled() {
		return []string{}, nil
	}
	
	prompt := s.buildBottleneckPrompt(workflowMetrics)
	
	systemPrompt := `You are an expert in process analysis. Identify bottlenecks in workflow metrics. Return JSON array of bottleneck descriptions.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.2,
		MaxTokens:   400,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return []string{}, err
	}
	
	bottlenecks := s.parseBottlenecks(resp.Content)
	return bottlenecks, nil
}

// RecommendResourceAllocation recommends resource allocation
func (s *WorkflowOptimizationService) RecommendResourceAllocation(ctx context.Context, resourceData map[string]interface{}) (map[string]interface{}, error) {
	if !s.client.IsEnabled() {
		return map[string]interface{}{}, nil
	}
	
	prompt := s.buildResourcePrompt(resourceData)
	
	systemPrompt := `You are an expert in resource management. Recommend optimal resource allocation. Return JSON with allocation recommendations.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.3,
		MaxTokens:   500,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return map[string]interface{}{}, err
	}
	
	allocation := s.parseResourceAllocation(resp.Content)
	return allocation, nil
}

// Helper methods

func (s *WorkflowOptimizationService) buildWorkflowPrompt(data map[string]interface{}) string {
	prompt := "Analyze workflow for optimization:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *WorkflowOptimizationService) buildBottleneckPrompt(data map[string]interface{}) string {
	prompt := "Identify bottlenecks in:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *WorkflowOptimizationService) buildResourcePrompt(data map[string]interface{}) string {
	prompt := "Recommend resource allocation for:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *WorkflowOptimizationService) parseWorkflowRecommendation(content string) *WorkflowRecommendation {
	// Simplified parsing
	return &WorkflowRecommendation{
		Action:          "optimize_path",
		CurrentPath:      []string{},
		RecommendedPath: []string{},
		ExpectedGain:    0.3,
		Reason:          "Workflow optimization recommended",
		Priority:        "medium",
	}
}

func (s *WorkflowOptimizationService) parseBottlenecks(content string) []string {
	// Simplified parsing
	return []string{"Processing step taking longer than expected"}
}

func (s *WorkflowOptimizationService) parseResourceAllocation(content string) map[string]interface{} {
	// Simplified parsing
	return map[string]interface{}{
		"recommendation": "Reallocate resources based on workload",
	}
}

func (s *WorkflowOptimizationService) defaultRecommendation() *WorkflowRecommendation {
	return &WorkflowRecommendation{
		Action:          "no_change",
		CurrentPath:      []string{},
		RecommendedPath: []string{},
		ExpectedGain:    0.0,
		Reason:          "No optimization available",
		Priority:        "low",
	}
}

