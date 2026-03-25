package external

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/openai/openai-go"
	"github.com/sirupsen/logrus"
)

// PromptOptimizer provides utilities for prompt optimization
type PromptOptimizer struct {
	client *OpenAIClient
	logger *logrus.Logger
}

// NewPromptOptimizer creates a new prompt optimizer
func NewPromptOptimizer(client *OpenAIClient, logger *logrus.Logger) *PromptOptimizer {
	return &PromptOptimizer{
		client: client,
		logger: logger,
	}
}

// OptimizePrompt optimizes a prompt based on task type and requirements
func (po *PromptOptimizer) OptimizePrompt(
	ctx context.Context,
	originalPrompt string,
	taskType string,
	requirements PromptRequirements,
) (string, error) {
	if !po.client.IsEnabled() {
		return originalPrompt, nil
	}
	
	optimizationPrompt := po.buildOptimizationPrompt(originalPrompt, taskType, requirements)
	
	systemPrompt := `You are an expert in prompt engineering. Optimize prompts for clarity, effectiveness, and desired output format. Return only the optimized prompt, no explanations.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(optimizationPrompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.2,
		MaxTokens:   1000,
	}
	
	resp, err := po.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		po.logger.Warn("Prompt optimization failed, using original", "error", err)
		return originalPrompt, nil
	}
	
	return resp.Content, nil
}

// PromptRequirements represents requirements for prompt optimization
type PromptRequirements struct {
	OutputFormat   string // json, text, structured
	MaxLength      int
	IncludeExamples bool
	Tone           string // professional, casual, technical
	Language       string
	Specificity    string // general, specific, detailed
}

// buildOptimizationPrompt builds a prompt for optimization
func (po *PromptOptimizer) buildOptimizationPrompt(
	originalPrompt string,
	taskType string,
	requirements PromptRequirements,
) string {
	prompt := fmt.Sprintf(`Optimize the following prompt for %s task:

Original Prompt:
%s

Requirements:
- Output Format: %s
- Max Length: %d tokens
- Include Examples: %v
- Tone: %s
- Language: %s
- Specificity: %s

Provide an optimized version that is clearer, more effective, and produces better results.`,
		taskType,
		originalPrompt,
		requirements.OutputFormat,
		requirements.MaxLength,
		requirements.IncludeExamples,
		requirements.Tone,
		requirements.Language,
		requirements.Specificity)
	
	return prompt
}

// AnalyzePrompt analyzes a prompt and provides suggestions
func (po *PromptOptimizer) AnalyzePrompt(
	ctx context.Context,
	prompt string,
	taskType string,
) (*PromptAnalysis, error) {
	if !po.client.IsEnabled() {
		return po.defaultAnalysis(prompt), nil
	}
	
	analysisPrompt := fmt.Sprintf(`Analyze the following prompt for %s task and provide feedback:

%s

Provide analysis on:
1. Clarity and specificity
2. Completeness of instructions
3. Potential ambiguities
4. Suggestions for improvement`,
		taskType, prompt)
	
	systemPrompt := `You are an expert in prompt engineering. Analyze prompts and provide constructive feedback.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(analysisPrompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.3,
		MaxTokens:   600,
	}
	
	resp, err := po.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return po.defaultAnalysis(prompt), err
	}
	
	analysis := &PromptAnalysis{
		Prompt:        prompt,
		TaskType:      taskType,
		Analysis:      resp.Content,
		Score:         0.7, // Would be calculated from analysis
		Suggestions:   po.parseSuggestions(resp.Content),
		AnalyzedAt:    time.Now(),
	}
	
	return analysis, nil
}

// PromptAnalysis represents analysis of a prompt
type PromptAnalysis struct {
	Prompt      string
	TaskType    string
	Analysis    string
	Score       float64 // 0.0 to 1.0
	Suggestions []string
	AnalyzedAt  time.Time
}

// defaultAnalysis returns a default analysis
func (po *PromptOptimizer) defaultAnalysis(prompt string) *PromptAnalysis {
	return &PromptAnalysis{
		Prompt:      prompt,
		Analysis:    "Analysis unavailable",
		Score:       0.5,
		Suggestions: []string{},
		AnalyzedAt:  time.Now(),
	}
}

// parseSuggestions parses suggestions from analysis
func (po *PromptOptimizer) parseSuggestions(content string) []string {
	// Simplified parsing
	suggestions := make([]string, 0)
	
	// Look for numbered or bulleted suggestions
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "•") ||
			strings.HasPrefix(line, "1.") || strings.HasPrefix(line, "2.") ||
			strings.HasPrefix(line, "3.") || strings.HasPrefix(line, "4.") ||
			strings.HasPrefix(line, "5.") {
			// Remove prefix
			line = strings.TrimPrefix(line, "-")
			line = strings.TrimPrefix(line, "•")
			line = strings.TrimPrefix(line, "1.")
			line = strings.TrimPrefix(line, "2.")
			line = strings.TrimPrefix(line, "3.")
			line = strings.TrimPrefix(line, "4.")
			line = strings.TrimPrefix(line, "5.")
			line = strings.TrimSpace(line)
			
			if line != "" {
				suggestions = append(suggestions, line)
			}
		}
	}
	
	return suggestions
}

// GetBestPractices returns best practices for prompt engineering
func (po *PromptOptimizer) GetBestPractices(taskType string) []string {
	// Task-specific best practices
	practices := map[string][]string{
		"fraud_detection": {
			"Be specific about what constitutes fraud indicators",
			"Include examples of positive and negative cases",
			"Request structured JSON output for consistency",
			"Specify confidence thresholds",
			"Ask for reasoning behind predictions",
		},
		"document_processing": {
			"Clearly specify document types to classify",
			"Request structured metadata extraction",
			"Include format requirements for output",
			"Specify handling of edge cases",
		},
		"communication": {
			"Specify target audience and tone",
			"Include context about the communication purpose",
			"Request appropriate length and format",
			"Specify compliance requirements",
		},
		"underwriting": {
			"Request professional, regulatory-compliant language",
			"Specify risk factor analysis requirements",
			"Include format for assessment notes",
			"Request consistency with industry standards",
		},
	}
	
	if taskPractices, exists := practices[taskType]; exists {
		return taskPractices
	}
	
	// General best practices
	return []string{
		"Be clear and specific about desired output",
		"Include examples when possible",
		"Specify output format and structure",
		"Define constraints and requirements explicitly",
		"Use consistent terminology",
	}
}

