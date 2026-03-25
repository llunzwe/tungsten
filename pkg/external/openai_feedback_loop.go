package external

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/openai/openai-go"
	"github.com/sirupsen/logrus"
)

// FeedbackLoopService provides continuous learning through feedback collection
type FeedbackLoopService struct {
	feedbackStore map[string]*FeedbackEntry
	improvements  map[string]*ModelImprovement
	mu            sync.RWMutex
	logger        *logrus.Logger
}

// FeedbackEntry represents user feedback on AI output
type FeedbackEntry struct {
	ID            string
	RequestID     string
	ServiceType   string
	Model         string
	Input         interface{}
	Output        interface{}
	Feedback      Feedback
	Processed     bool
	CreatedAt     time.Time
	ProcessedAt   *time.Time
}

// Feedback represents user feedback
type Feedback struct {
	Type        string  // positive, negative, correction, suggestion
	Rating      float64 // 0.0 to 1.0
	Accuracy    float64 // 0.0 to 1.0
	Relevance   float64 // 0.0 to 1.0
	Completeness float64 // 0.0 to 1.0
	Comments    string
	Corrections map[string]interface{} // Corrected values if feedback type is "correction"
	UserID      string
	Timestamp   time.Time
}

// ModelImprovement represents an improvement derived from feedback
type ModelImprovement struct {
	ID              string
	ServiceType     string
	Model           string
	ImprovementType string // prompt_optimization, parameter_tuning, model_selection
	Description     string
	Impact          string // high, medium, low
	Status          string // pending, applied, rejected
	Metrics         ImprovementMetrics
	CreatedAt       time.Time
	AppliedAt       *time.Time
}

// ImprovementMetrics represents metrics for an improvement
type ImprovementMetrics struct {
	BeforeAccuracy  float64
	AfterAccuracy   float64
	BeforeCost      float64
	AfterCost       float64
	BeforeLatency   time.Duration
	AfterLatency    time.Duration
	FeedbackCount   int
	ImprovementRate float64
}

// NewFeedbackLoopService creates a new feedback loop service
func NewFeedbackLoopService(logger *logrus.Logger) *FeedbackLoopService {
	return &FeedbackLoopService{
		feedbackStore: make(map[string]*FeedbackEntry),
		improvements:   make(map[string]*ModelImprovement),
		logger:         logger,
	}
}

// RecordFeedback records user feedback on AI output
func (fl *FeedbackLoopService) RecordFeedback(
	ctx context.Context,
	requestID string,
	serviceType string,
	model string,
	input interface{},
	output interface{},
	feedback Feedback,
) (*FeedbackEntry, error) {
	fl.mu.Lock()
	defer fl.mu.Unlock()
	
	entry := &FeedbackEntry{
		ID:          uuid.New().String(),
		RequestID:   requestID,
		ServiceType: serviceType,
		Model:       model,
		Input:       input,
		Output:      output,
		Feedback:    feedback,
		Processed:   false,
		CreatedAt:   time.Now(),
	}
	
	fl.feedbackStore[entry.ID] = entry
	
	fl.logger.Info("Feedback recorded",
		"feedback_id", entry.ID,
		"request_id", requestID,
		"service_type", serviceType,
		"rating", feedback.Rating)
	
	// Trigger improvement analysis in background
	go fl.analyzeFeedback(entry)
	
	return entry, nil
}

// analyzeFeedback analyzes feedback and generates improvements
func (fl *FeedbackLoopService) analyzeFeedback(entry *FeedbackEntry) {
	// Wait a bit to collect more feedback
	time.Sleep(5 * time.Minute)
	
	fl.mu.Lock()
	defer fl.mu.Unlock()
	
	// Mark as processed
	now := time.Now()
	entry.Processed = true
	entry.ProcessedAt = &now
	
	// Analyze feedback patterns
	improvements := fl.generateImprovements(entry)
	
	// Store improvements
	for _, improvement := range improvements {
		fl.improvements[improvement.ID] = improvement
		fl.logger.Info("Improvement generated",
			"improvement_id", improvement.ID,
			"service_type", improvement.ServiceType,
			"type", improvement.ImprovementType)
	}
}

// generateImprovements generates improvement suggestions from feedback
func (fl *FeedbackLoopService) generateImprovements(entry *FeedbackEntry) []*ModelImprovement {
	improvements := make([]*ModelImprovement, 0)
	
	// Analyze feedback type and generate appropriate improvements
	switch entry.Feedback.Type {
	case "negative":
		if entry.Feedback.Rating < 0.5 {
			// Low rating - suggest prompt optimization
			improvement := &ModelImprovement{
				ID:              uuid.New().String(),
				ServiceType:     entry.ServiceType,
				Model:           entry.Model,
				ImprovementType: "prompt_optimization",
				Description:     fmt.Sprintf("Low rating (%.2f) suggests prompt needs improvement", entry.Feedback.Rating),
				Impact:          "high",
				Status:          "pending",
				CreatedAt:       time.Now(),
			}
			improvements = append(improvements, improvement)
		}
		
	case "correction":
		// Correction provided - suggest parameter tuning
		improvement := &ModelImprovement{
			ID:              uuid.New().String(),
			ServiceType:     entry.ServiceType,
			Model:           entry.Model,
			ImprovementType: "parameter_tuning",
			Description:     "User corrections indicate parameter adjustment needed",
			Impact:          "medium",
			Status:          "pending",
			CreatedAt:       time.Now(),
		}
		improvements = append(improvements, improvement)
		
	case "suggestion":
		// Suggestion provided - could indicate model selection issue
		if entry.Feedback.Comments != "" {
			improvement := &ModelImprovement{
				ID:              uuid.New().String(),
				ServiceType:     entry.ServiceType,
				Model:           entry.Model,
				ImprovementType: "model_selection",
				Description:     fmt.Sprintf("User suggestion: %s", entry.Feedback.Comments),
				Impact:          "low",
				Status:          "pending",
				CreatedAt:       time.Now(),
			}
			improvements = append(improvements, improvement)
		}
	}
	
	return improvements
}

// GetImprovements returns pending improvements for a service
func (fl *FeedbackLoopService) GetImprovements(serviceType string) []*ModelImprovement {
	fl.mu.RLock()
	defer fl.mu.RUnlock()
	
	improvements := make([]*ModelImprovement, 0)
	for _, improvement := range fl.improvements {
		if improvement.ServiceType == serviceType && improvement.Status == "pending" {
			improvements = append(improvements, improvement)
		}
	}
	
	return improvements
}

// ApplyImprovement applies an improvement and tracks metrics
func (fl *FeedbackLoopService) ApplyImprovement(
	improvementID string,
	beforeMetrics ImprovementMetrics,
) error {
	fl.mu.Lock()
	defer fl.mu.Unlock()
	
	improvement, exists := fl.improvements[improvementID]
	if !exists {
		return fmt.Errorf("improvement not found: %s", improvementID)
	}
	
	if improvement.Status != "pending" {
		return fmt.Errorf("improvement already %s", improvement.Status)
	}
	
	improvement.Status = "applied"
	now := time.Now()
	improvement.AppliedAt = &now
	improvement.Metrics = beforeMetrics
	
	fl.logger.Info("Improvement applied",
		"improvement_id", improvementID,
		"service_type", improvement.ServiceType)
	
	return nil
}

// GetFeedbackStats returns statistics on feedback
func (fl *FeedbackLoopService) GetFeedbackStats(serviceType string, timeRange time.Duration) (*FeedbackStats, error) {
	fl.mu.RLock()
	defer fl.mu.RUnlock()
	
	cutoff := time.Now().Add(-timeRange)
	stats := &FeedbackStats{
		ServiceType:     serviceType,
		TimeRange:       timeRange,
		TotalFeedback:  0,
		PositiveCount:   0,
		NegativeCount:   0,
		CorrectionCount: 0,
		AvgRating:       0.0,
		AvgAccuracy:     0.0,
		AvgRelevance:    0.0,
		AvgCompleteness: 0.0,
	}
	
	var totalRating float64
	var totalAccuracy float64
	var totalRelevance float64
	var totalCompleteness float64
	
	for _, entry := range fl.feedbackStore {
		if entry.ServiceType == serviceType && entry.CreatedAt.After(cutoff) {
			stats.TotalFeedback++
			
			switch entry.Feedback.Type {
			case "positive":
				stats.PositiveCount++
			case "negative":
				stats.NegativeCount++
			case "correction":
				stats.CorrectionCount++
			}
			
			totalRating += entry.Feedback.Rating
			totalAccuracy += entry.Feedback.Accuracy
			totalRelevance += entry.Feedback.Relevance
			totalCompleteness += entry.Feedback.Completeness
		}
	}
	
	if stats.TotalFeedback > 0 {
		stats.AvgRating = totalRating / float64(stats.TotalFeedback)
		stats.AvgAccuracy = totalAccuracy / float64(stats.TotalFeedback)
		stats.AvgRelevance = totalRelevance / float64(stats.TotalFeedback)
		stats.AvgCompleteness = totalCompleteness / float64(stats.TotalFeedback)
	}
	
	return stats, nil
}

// FeedbackStats represents feedback statistics
type FeedbackStats struct {
	ServiceType     string
	TimeRange       time.Duration
	TotalFeedback   int
	PositiveCount   int
	NegativeCount   int
	CorrectionCount int
	AvgRating       float64
	AvgAccuracy     float64
	AvgRelevance    float64
	AvgCompleteness float64
}

// GetImprovementRecommendations returns AI-generated improvement recommendations
func (fl *FeedbackLoopService) GetImprovementRecommendations(
	ctx context.Context,
	serviceType string,
	client *OpenAIClient,
) ([]string, error) {
	// Get recent feedback stats
	stats, err := fl.GetFeedbackStats(serviceType, 7*24*time.Hour)
	if err != nil {
		return nil, err
	}
	
	if stats.TotalFeedback == 0 {
		return []string{"No feedback available for recommendations"}, nil
	}
	
	// Build prompt with feedback statistics
	prompt := fmt.Sprintf(`Analyze feedback statistics for %s service and provide improvement recommendations:
- Total Feedback: %d
- Positive: %d (%.1f%%)
- Negative: %d (%.1f%%)
- Average Rating: %.2f
- Average Accuracy: %.2f
- Average Relevance: %.2f
- Average Completeness: %.2f

Provide 3-5 specific, actionable recommendations for improvement.`,
		serviceType,
		stats.TotalFeedback,
		stats.PositiveCount, float64(stats.PositiveCount)/float64(stats.TotalFeedback)*100,
		stats.NegativeCount, float64(stats.NegativeCount)/float64(stats.TotalFeedback)*100,
		stats.AvgRating,
		stats.AvgAccuracy,
		stats.AvgRelevance,
		stats.AvgCompleteness)
	
	systemPrompt := `You are an expert in AI model improvement. Analyze feedback statistics and provide actionable recommendations.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.3,
		MaxTokens:   800,
	}
	
	resp, err := client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return nil, err
	}
	
	// Parse recommendations (simplified - in production, use structured parsing)
	recommendations := fl.parseRecommendations(resp.Content)
	
	return recommendations, nil
}

// parseRecommendations parses recommendations from AI response
func (fl *FeedbackLoopService) parseRecommendations(content string) []string {
	// Simplified parsing - in production, use proper parsing
	// Split by newlines and filter empty lines
	recommendations := make([]string, 0)
	lines := strings.Split(content, "\n")
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && (strings.HasPrefix(line, "-") || strings.HasPrefix(line, "•") || 
			strings.HasPrefix(line, "1.") || strings.HasPrefix(line, "2.") || 
			strings.HasPrefix(line, "3.") || strings.HasPrefix(line, "4.") || 
			strings.HasPrefix(line, "5.")) {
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
				recommendations = append(recommendations, line)
			}
		}
	}
	
	if len(recommendations) == 0 {
		// Fallback: return the content as a single recommendation
		recommendations = append(recommendations, content)
	}
	
	return recommendations
}

