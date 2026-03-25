package ml

import (
	"math"
)

// CollaborativeFiltering implements collaborative filtering for recommendations
type CollaborativeFiltering struct {
	UserItemMatrix map[int]map[int]float64 // user -> item -> rating
	ItemSimilarity map[int]map[int]float64 // item -> item -> similarity
	UserSimilarity map[int]map[int]float64 // user -> user -> similarity
	Method         string                  // "user_based", "item_based"
}

// CFResult represents collaborative filtering result
type CFResult struct {
	Recommendations []Recommendation
	Confidence      float64
}

// Recommendation represents a recommendation
type Recommendation struct {
	ItemID     int
	Score      float64
	Confidence float64
	Reason     string
}

// NewCollaborativeFiltering creates a new CF instance
func NewCollaborativeFiltering(method string) *CollaborativeFiltering {
	if method == "" {
		method = "item_based"
	}
	return &CollaborativeFiltering{
		UserItemMatrix: make(map[int]map[int]float64),
		ItemSimilarity: make(map[int]map[int]float64),
		UserSimilarity: make(map[int]map[int]float64),
		Method:         method,
	}
}

// Fit trains the collaborative filter
func (cf *CollaborativeFiltering) Fit(ratings []Rating) error {
	// Build user-item matrix
	for _, rating := range ratings {
		if cf.UserItemMatrix[rating.UserID] == nil {
			cf.UserItemMatrix[rating.UserID] = make(map[int]float64)
		}
		cf.UserItemMatrix[rating.UserID][rating.ItemID] = rating.Score
	}

	// Calculate similarities
	if cf.Method == "item_based" {
		cf.calculateItemSimilarities()
	} else {
		cf.calculateUserSimilarities()
	}

	return nil
}

// Rating represents a user-item rating
type Rating struct {
	UserID int
	ItemID int
	Score  float64
}

// calculateItemSimilarities calculates item-item similarities
func (cf *CollaborativeFiltering) calculateItemSimilarities() {
	// Get all items
	items := make(map[int]bool)
	for _, userRatings := range cf.UserItemMatrix {
		for itemID := range userRatings {
			items[itemID] = true
		}
	}

	// Calculate cosine similarity between items
	for item1 := range items {
		cf.ItemSimilarity[item1] = make(map[int]float64)
		for item2 := range items {
			if item1 == item2 {
				cf.ItemSimilarity[item1][item2] = 1.0
			} else {
				cf.ItemSimilarity[item1][item2] = cf.itemCosineSimilarity(item1, item2)
			}
		}
	}
}

// calculateUserSimilarities calculates user-user similarities
func (cf *CollaborativeFiltering) calculateUserSimilarities() {
	// Get all users
	users := make(map[int]bool)
	for userID := range cf.UserItemMatrix {
		users[userID] = true
	}

	// Calculate cosine similarity between users
	for user1 := range users {
		cf.UserSimilarity[user1] = make(map[int]float64)
		for user2 := range users {
			if user1 == user2 {
				cf.UserSimilarity[user1][user2] = 1.0
			} else {
				cf.UserSimilarity[user1][user2] = cf.userCosineSimilarity(user1, user2)
			}
		}
	}
}

// itemCosineSimilarity calculates cosine similarity between two items
func (cf *CollaborativeFiltering) itemCosineSimilarity(item1, item2 int) float64 {
	// Get users who rated both items
	commonUsers := make([]int, 0)
	userSet := make(map[int]bool)

	for userID, ratings := range cf.UserItemMatrix {
		if ratings[item1] > 0 && ratings[item2] > 0 {
			if !userSet[userID] {
				commonUsers = append(commonUsers, userID)
				userSet[userID] = true
			}
		}
	}

	if len(commonUsers) == 0 {
		return 0.0
	}

	// Calculate cosine similarity
	dotProduct := 0.0
	norm1 := 0.0
	norm2 := 0.0

	for _, userID := range commonUsers {
		rating1 := cf.UserItemMatrix[userID][item1]
		rating2 := cf.UserItemMatrix[userID][item2]

		dotProduct += rating1 * rating2
		norm1 += rating1 * rating1
		norm2 += rating2 * rating2
	}

	if norm1 == 0 || norm2 == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(norm1) * math.Sqrt(norm2))
}

// userCosineSimilarity calculates cosine similarity between two users
func (cf *CollaborativeFiltering) userCosineSimilarity(user1, user2 int) float64 {
	ratings1 := cf.UserItemMatrix[user1]
	ratings2 := cf.UserItemMatrix[user2]

	if ratings1 == nil || ratings2 == nil {
		return 0.0
	}

	// Find common items
	commonItems := make([]int, 0)
	itemSet := make(map[int]bool)

	for itemID := range ratings1 {
		if ratings2[itemID] > 0 {
			if !itemSet[itemID] {
				commonItems = append(commonItems, itemID)
				itemSet[itemID] = true
			}
		}
	}

	if len(commonItems) == 0 {
		return 0.0
	}

	// Calculate cosine similarity
	dotProduct := 0.0
	norm1 := 0.0
	norm2 := 0.0

	for _, itemID := range commonItems {
		rating1 := ratings1[itemID]
		rating2 := ratings2[itemID]

		dotProduct += rating1 * rating2
		norm1 += rating1 * rating1
		norm2 += rating2 * rating2
	}

	if norm1 == 0 || norm2 == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(norm1) * math.Sqrt(norm2))
}

// Predict predicts ratings for a user
func (cf *CollaborativeFiltering) Predict(userID int, itemID int) float64 {
	if cf.Method == "item_based" {
		return cf.predictItemBased(userID, itemID)
	}
	return cf.predictUserBased(userID, itemID)
}

// predictItemBased predicts using item-based collaborative filtering
func (cf *CollaborativeFiltering) predictItemBased(userID int, itemID int) float64 {
	userRatings := cf.UserItemMatrix[userID]
	if userRatings == nil {
		return 0.0
	}

	// Get user's mean rating
	meanRating := cf.getUserMeanRating(userID)

	// Weighted sum of similar items
	numerator := 0.0
	denominator := 0.0

	for ratedItem, rating := range userRatings {
		if similarity, exists := cf.ItemSimilarity[itemID][ratedItem]; exists && similarity > 0 {
			numerator += similarity * (rating - meanRating)
			denominator += math.Abs(similarity)
		}
	}

	if denominator == 0 {
		return meanRating
	}

	return meanRating + numerator/denominator
}

// predictUserBased predicts using user-based collaborative filtering
func (cf *CollaborativeFiltering) predictUserBased(userID int, itemID int) float64 {
	userRatings := cf.UserItemMatrix[userID]
	if userRatings == nil {
		return 0.0
	}

	// Get user's mean rating
	meanRating := cf.getUserMeanRating(userID)

	// Weighted sum of similar users
	numerator := 0.0
	denominator := 0.0

	for otherUserID, ratings := range cf.UserItemMatrix {
		if otherUserID == userID {
			continue
		}
		if rating, exists := ratings[itemID]; exists && rating > 0 {
			similarity := cf.UserSimilarity[userID][otherUserID]
			if similarity > 0 {
				otherMean := cf.getUserMeanRating(otherUserID)
				numerator += similarity * (rating - otherMean)
				denominator += math.Abs(similarity)
			}
		}
	}

	if denominator == 0 {
		return meanRating
	}

	return meanRating + numerator/denominator
}

// Recommend recommends items for a user
func (cf *CollaborativeFiltering) Recommend(userID int, numRecommendations int) *CFResult {
	userRatings := cf.UserItemMatrix[userID]
	if userRatings == nil {
		return &CFResult{Recommendations: []Recommendation{}}
	}

	// Get all items
	allItems := make(map[int]bool)
	for _, ratings := range cf.UserItemMatrix {
		for itemID := range ratings {
			allItems[itemID] = true
		}
	}

	// Predict ratings for unrated items
	candidates := make([]Recommendation, 0)
	for itemID := range allItems {
		if userRatings[itemID] == 0 {
			score := cf.Predict(userID, itemID)
			confidence := cf.calculateConfidence(userID, itemID)
			candidates = append(candidates, Recommendation{
				ItemID:     itemID,
				Score:      score,
				Confidence: confidence,
				Reason:     "Based on similar items/users",
			})
		}
	}

	// Sort by score
	for i := 0; i < len(candidates)-1; i++ {
		for j := i + 1; j < len(candidates); j++ {
			if candidates[i].Score < candidates[j].Score {
				candidates[i], candidates[j] = candidates[j], candidates[i]
			}
		}
	}

	// Return top N
	if numRecommendations > len(candidates) {
		numRecommendations = len(candidates)
	}

	recommendations := candidates[:numRecommendations]
	avgConfidence := 0.0
	for _, rec := range recommendations {
		avgConfidence += rec.Confidence
	}
	if len(recommendations) > 0 {
		avgConfidence /= float64(len(recommendations))
	}

	return &CFResult{
		Recommendations: recommendations,
		Confidence:      avgConfidence,
	}
}

// Helper methods

func (cf *CollaborativeFiltering) getUserMeanRating(userID int) float64 {
	ratings := cf.UserItemMatrix[userID]
	if ratings == nil || len(ratings) == 0 {
		return 0.0
	}

	sum := 0.0
	count := 0
	for _, rating := range ratings {
		if rating > 0 {
			sum += rating
			count++
		}
	}

	if count == 0 {
		return 0.0
	}

	return sum / float64(count)
}

func (cf *CollaborativeFiltering) calculateConfidence(userID int, itemID int) float64 {
	if cf.Method == "item_based" {
		// Confidence based on number of similar items rated
		userRatings := cf.UserItemMatrix[userID]
		if userRatings == nil {
			return 0.0
		}

		similarCount := 0
		for ratedItem := range userRatings {
			if similarity, exists := cf.ItemSimilarity[itemID][ratedItem]; exists && similarity > 0.5 {
				similarCount++
			}
		}

		return math.Min(1.0, float64(similarCount)/10.0)
	}

	// User-based: confidence based on number of similar users
	similarCount := 0
	for otherUserID, ratings := range cf.UserItemMatrix {
		if otherUserID == userID {
			continue
		}
		if ratings[itemID] > 0 {
			if similarity, exists := cf.UserSimilarity[userID][otherUserID]; exists && similarity > 0.5 {
				similarCount++
			}
		}
	}

	return math.Min(1.0, float64(similarCount)/10.0)
}


