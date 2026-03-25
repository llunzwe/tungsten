package nlp

import (
	"regexp"
	"strings"
)

// NamedEntityRecognition implements NER for information extraction
type NamedEntityRecognition struct {
	patterns map[string]*regexp.Regexp
}

// Entity represents a named entity
type Entity struct {
	Text      string
	Type      string // "PERSON", "ORG", "LOCATION", "MONEY", "DATE", "TIME", "DEVICE", "IMEI", "PHONE"
	Start     int
	End       int
	Confidence float64
}

// NERResult represents NER extraction result
type NERResult struct {
	Entities   []Entity
	Text       string
	Confidence float64
}

// NewNER creates a new NER instance
func NewNER() *NamedEntityRecognition {
	ner := &NamedEntityRecognition{
		patterns: make(map[string]*regexp.Regexp),
	}

	// Initialize patterns
	ner.initPatterns()

	return ner
}

// Extract extracts named entities from text
func (ner *NamedEntityRecognition) Extract(text string) *NERResult {
	entities := make([]Entity, 0)

	// Extract each entity type
	entities = append(entities, ner.extractPersons(text)...)
	entities = append(entities, ner.extractOrganizations(text)...)
	entities = append(entities, ner.extractLocations(text)...)
	entities = append(entities, ner.extractMoney(text)...)
	entities = append(entities, ner.extractDates(text)...)
	entities = append(entities, ner.extractTimes(text)...)
	entities = append(entities, ner.extractDevices(text)...)
	entities = append(entities, ner.extractIMEIs(text)...)
	entities = append(entities, ner.extractPhones(text)...)
	entities = append(entities, ner.extractEmails(text)...)
	entities = append(entities, ner.extractURLs(text)...)

	// Remove overlaps (keep longer entities)
	entities = ner.removeOverlaps(entities)

	// Calculate confidence
	confidence := ner.calculateConfidence(entities, text)

	return &NERResult{
		Entities:   entities,
		Text:       text,
		Confidence: confidence,
	}
}

// initPatterns initializes regex patterns
func (ner *NamedEntityRecognition) initPatterns() {
	// IMEI pattern (15 or 17 digits)
	ner.patterns["IMEI"] = regexp.MustCompile(`\b\d{15,17}\b`)

	// Phone number patterns
	ner.patterns["PHONE_US"] = regexp.MustCompile(`\b\d{3}[-.]?\d{3}[-.]?\d{4}\b`)
	ner.patterns["PHONE_INTL"] = regexp.MustCompile(`\+?\d{1,3}[-.\s]?\d{1,4}[-.\s]?\d{1,4}[-.\s]?\d{1,9}`)

	// Email pattern
	ner.patterns["EMAIL"] = regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b`)

	// URL pattern
	ner.patterns["URL"] = regexp.MustCompile(`https?://[^\s]+|www\.[^\s]+`)

	// Money patterns
	ner.patterns["MONEY"] = regexp.MustCompile(`\$?\d{1,3}(?:,\d{3})*(?:\.\d{2})?|\d+\.\d{2}\s*(?:USD|EUR|GBP|JPY)`)

	// Date patterns
	ner.patterns["DATE"] = regexp.MustCompile(`\b\d{1,2}[/-]\d{1,2}[/-]\d{2,4}\b|\b(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)[a-z]*\s+\d{1,2},?\s+\d{4}\b`)

	// Time patterns
	ner.patterns["TIME"] = regexp.MustCompile(`\b\d{1,2}:\d{2}(?::\d{2})?\s*(?:AM|PM|am|pm)?\b`)

	// Device model patterns
	ner.patterns["DEVICE_MODEL"] = regexp.MustCompile(`\b(?:iPhone|Samsung|Google Pixel|OnePlus|Xiaomi|Huawei)\s+[A-Z0-9\s]+\b`)
}

// extractPersons extracts person names
func (ner *NamedEntityRecognition) extractPersons(text string) []Entity {
	entities := make([]Entity, 0)

	// Pattern: Capitalized words (potential names)
	// This is simplified - in production would use ML model
	words := strings.Fields(text)
	for i := 0; i < len(words)-1; i++ {
		word1 := strings.Trim(words[i], ".,!?;:")
		word2 := strings.Trim(words[i+1], ".,!?;:")

		if ner.isCapitalized(word1) && ner.isCapitalized(word2) {
			// Potential name
			start := strings.Index(text, word1)
			if start >= 0 {
				end := start + len(word1) + 1 + len(word2)
				entities = append(entities, Entity{
					Text:      word1 + " " + word2,
					Type:      "PERSON",
					Start:     start,
					End:       end,
					Confidence: 0.6, // Lower confidence for pattern-based
				})
			}
		}
	}

	return entities
}

// extractOrganizations extracts organization names
func (ner *NamedEntityRecognition) extractOrganizations(text string) []Entity {
	entities := make([]Entity, 0)

	// Common organization indicators
	orgKeywords := []string{"Inc", "LLC", "Corp", "Ltd", "Company", "Corporation"}
	words := strings.Fields(text)

	for i, word := range words {
		for _, keyword := range orgKeywords {
			if strings.Contains(word, keyword) {
				// Extract potential organization name (2-4 words before keyword)
				start := i - 3
				if start < 0 {
					start = 0
				}
				end := i + 1
				if end > len(words) {
					end = len(words)
				}

				orgName := strings.Join(words[start:end], " ")
				startPos := strings.Index(text, orgName)
				if startPos >= 0 {
					entities = append(entities, Entity{
						Text:      orgName,
						Type:      "ORG",
						Start:     startPos,
						End:       startPos + len(orgName),
						Confidence: 0.7,
					})
				}
			}
		}
	}

	return entities
}

// extractLocations extracts location names
func (ner *NamedEntityRecognition) extractLocations(text string) []Entity {
	entities := make([]Entity, 0)

	// Common location indicators
	locationKeywords := []string{"Street", "Avenue", "Road", "City", "State", "Country", "Zip", "Postal"}
	words := strings.Fields(text)

	for i, word := range words {
		for _, keyword := range locationKeywords {
			if strings.Contains(word, keyword) {
				// Extract potential location (1-3 words before keyword)
				start := i - 2
				if start < 0 {
					start = 0
				}
				end := i + 1
				if end > len(words) {
					end = len(words)
				}

				location := strings.Join(words[start:end], " ")
				startPos := strings.Index(text, location)
				if startPos >= 0 {
					entities = append(entities, Entity{
						Text:      location,
						Type:      "LOCATION",
						Start:     startPos,
						End:       startPos + len(location),
						Confidence: 0.7,
					})
				}
			}
		}
	}

	return entities
}

// extractMoney extracts monetary amounts
func (ner *NamedEntityRecognition) extractMoney(text string) []Entity {
	entities := make([]Entity, 0)

	matches := ner.patterns["MONEY"].FindAllStringIndex(text, -1)
	for _, match := range matches {
		entities = append(entities, Entity{
			Text:      text[match[0]:match[1]],
			Type:      "MONEY",
			Start:     match[0],
			End:       match[1],
			Confidence: 0.9,
		})
	}

	return entities
}

// extractDates extracts dates
func (ner *NamedEntityRecognition) extractDates(text string) []Entity {
	entities := make([]Entity, 0)

	matches := ner.patterns["DATE"].FindAllStringIndex(text, -1)
	for _, match := range matches {
		entities = append(entities, Entity{
			Text:      text[match[0]:match[1]],
			Type:      "DATE",
			Start:     match[0],
			End:       match[1],
			Confidence: 0.85,
		})
	}

	return entities
}

// extractTimes extracts times
func (ner *NamedEntityRecognition) extractTimes(text string) []Entity {
	entities := make([]Entity, 0)

	matches := ner.patterns["TIME"].FindAllStringIndex(text, -1)
	for _, match := range matches {
		entities = append(entities, Entity{
			Text:      text[match[0]:match[1]],
			Type:      "TIME",
			Start:     match[0],
			End:       match[1],
			Confidence: 0.9,
		})
	}

	return entities
}

// extractDevices extracts device models
func (ner *NamedEntityRecognition) extractDevices(text string) []Entity {
	entities := make([]Entity, 0)

	matches := ner.patterns["DEVICE_MODEL"].FindAllStringIndex(text, -1)
	for _, match := range matches {
		entities = append(entities, Entity{
			Text:      text[match[0]:match[1]],
			Type:      "DEVICE",
			Start:     match[0],
			End:       match[1],
			Confidence: 0.8,
		})
	}

	return entities
}

// extractIMEIs extracts IMEI numbers
func (ner *NamedEntityRecognition) extractIMEIs(text string) []Entity {
	entities := make([]Entity, 0)

	matches := ner.patterns["IMEI"].FindAllStringIndex(text, -1)
	for _, match := range matches {
		imei := text[match[0]:match[1]]
		// Validate IMEI using Luhn algorithm
		if ner.validateIMEI(imei) {
			entities = append(entities, Entity{
				Text:      imei,
				Type:      "IMEI",
				Start:     match[0],
				End:       match[1],
				Confidence: 0.95,
			})
		}
	}

	return entities
}

// extractPhones extracts phone numbers
func (ner *NamedEntityRecognition) extractPhones(text string) []Entity {
	entities := make([]Entity, 0)

	// US phone numbers
	matches := ner.patterns["PHONE_US"].FindAllStringIndex(text, -1)
	for _, match := range matches {
		entities = append(entities, Entity{
			Text:      text[match[0]:match[1]],
			Type:      "PHONE",
			Start:     match[0],
			End:       match[1],
			Confidence: 0.85,
		})
	}

	// International phone numbers
	matches = ner.patterns["PHONE_INTL"].FindAllStringIndex(text, -1)
	for _, match := range matches {
		entities = append(entities, Entity{
			Text:      text[match[0]:match[1]],
			Type:      "PHONE",
			Start:     match[0],
			End:       match[1],
			Confidence: 0.8,
		})
	}

	return entities
}

// extractEmails extracts email addresses
func (ner *NamedEntityRecognition) extractEmails(text string) []Entity {
	entities := make([]Entity, 0)

	matches := ner.patterns["EMAIL"].FindAllStringIndex(text, -1)
	for _, match := range matches {
		entities = append(entities, Entity{
			Text:      text[match[0]:match[1]],
			Type:      "EMAIL",
			Start:     match[0],
			End:       match[1],
			Confidence: 0.95,
		})
	}

	return entities
}

// extractURLs extracts URLs
func (ner *NamedEntityRecognition) extractURLs(text string) []Entity {
	entities := make([]Entity, 0)

	matches := ner.patterns["URL"].FindAllStringIndex(text, -1)
	for _, match := range matches {
		entities = append(entities, Entity{
			Text:      text[match[0]:match[1]],
			Type:      "URL",
			Start:     match[0],
			End:       match[1],
			Confidence: 0.9,
		})
	}

	return entities
}

// Helper methods

func (ner *NamedEntityRecognition) isCapitalized(word string) bool {
	if len(word) == 0 {
		return false
	}
	first := word[0]
	return first >= 'A' && first <= 'Z'
}

func (ner *NamedEntityRecognition) validateIMEI(imei string) bool {
	if len(imei) != 15 && len(imei) != 17 {
		return false
	}

	// Luhn algorithm validation
	sum := 0
	for i := len(imei) - 2; i >= 0; i-- {
		digit := int(imei[i] - '0')
		if (len(imei)-i)%2 == 0 {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}

	checkDigit := (10 - (sum % 10)) % 10
	return checkDigit == int(imei[len(imei)-1]-'0')
}

func (ner *NamedEntityRecognition) removeOverlaps(entities []Entity) []Entity {
	if len(entities) == 0 {
		return entities
	}

	// Sort by start position
	sorted := make([]Entity, len(entities))
	copy(sorted, entities)

	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i].Start > sorted[j].Start {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	// Remove overlaps (keep longer entities)
	result := make([]Entity, 0)
	for i, entity := range sorted {
		overlaps := false
		for j := i + 1; j < len(sorted); j++ {
			if entity.Start < sorted[j].End && entity.End > sorted[j].Start {
				// Overlap detected
				if len(entity.Text) < len(sorted[j].Text) {
					overlaps = true
					break
				}
			}
		}
		if !overlaps {
			result = append(result, entity)
		}
	}

	return result
}

func (ner *NamedEntityRecognition) calculateConfidence(entities []Entity, text string) float64 {
	if len(entities) == 0 {
		return 0.0
	}

	totalConfidence := 0.0
	for _, entity := range entities {
		totalConfidence += entity.Confidence
	}

	return totalConfidence / float64(len(entities))
}


