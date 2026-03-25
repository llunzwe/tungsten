package nlp

import (
	"math"
)

// LayoutAnalysis implements document layout analysis
type LayoutAnalysis struct {
	Threshold float64
}

// LayoutResult represents layout analysis result
type LayoutResult struct {
	Regions      []Region
	TextBlocks   []TextBlock
	Images       []ImageRegion
	Tables       []TableRegion
	Structure    DocumentStructure
}

// Region represents a region in document
type Region struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
	Type   string // "text", "image", "table", "header", "footer"
}

// TextBlock represents a text block
type TextBlock struct {
	Region
	Text     string
	FontSize float64
	Style    string
}

// ImageRegion represents an image region
type ImageRegion struct {
	Region
	ImageType string
}

// TableRegion represents a table region
type TableRegion struct {
	Region
	Rows    int
	Columns int
}

// DocumentStructure represents document structure
type DocumentStructure struct {
	Headers []Region
	Footers []Region
	Body    []Region
}

// NewLayoutAnalysis creates a new layout analyzer
func NewLayoutAnalysis(threshold float64) *LayoutAnalysis {
	if threshold <= 0 {
		threshold = 0.5
	}
	return &LayoutAnalysis{
		Threshold: threshold,
	}
}

// Analyze analyzes document layout
func (la *LayoutAnalysis) Analyze(boundingBoxes []Region, contentTypes []string) *LayoutResult {
	if len(boundingBoxes) == 0 {
		return &LayoutResult{}
	}

	regions := make([]Region, len(boundingBoxes))
	copy(regions, boundingBoxes)

	// Classify regions
	textBlocks := make([]TextBlock, 0)
	images := make([]ImageRegion, 0)
	tables := make([]TableRegion, 0)

	for i, region := range regions {
		contentType := "text"
		if i < len(contentTypes) {
			contentType = contentTypes[i]
		}

		switch contentType {
		case "text":
			textBlocks = append(textBlocks, TextBlock{
				Region:   region,
				FontSize: 12.0, // Default
				Style:    "normal",
			})
		case "image":
			images = append(images, ImageRegion{
				Region:    region,
				ImageType: "unknown",
			})
		case "table":
			tables = append(tables, TableRegion{
				Region:   region,
				Rows:    5, // Default
				Columns: 3, // Default
			})
		}
	}

	// Identify structure
	structure := la.identifyStructure(regions)

	return &LayoutResult{
		Regions:    regions,
		TextBlocks: textBlocks,
		Images:     images,
		Tables:     tables,
		Structure:  structure,
	}
}

// Helper to avoid unused variable
func _() {
	_ = 0
}

// identifyStructure identifies document structure
func (la *LayoutAnalysis) identifyStructure(regions []Region) DocumentStructure {
	structure := DocumentStructure{
		Headers: make([]Region, 0),
		Footers: make([]Region, 0),
		Body:    make([]Region, 0),
	}

	if len(regions) == 0 {
		return structure
	}

	// Find page bounds
	maxY := 0.0
	for _, region := range regions {
		if region.Y+region.Height > maxY {
			maxY = region.Y + region.Height
		}
	}

	// Classify regions
	headerThreshold := maxY * 0.1
	footerThreshold := maxY * 0.9

	for _, region := range regions {
		if region.Y < headerThreshold {
			structure.Headers = append(structure.Headers, region)
		} else if region.Y > footerThreshold {
			structure.Footers = append(structure.Footers, region)
		} else {
			structure.Body = append(structure.Body, region)
		}
	}

	return structure
}

// DetectColumns detects columns in layout
func (la *LayoutAnalysis) DetectColumns(regions []Region) [][]Region {
	if len(regions) == 0 {
		return [][]Region{}
	}

	// Simple column detection based on X positions
	xPositions := make([]float64, 0)
	for _, region := range regions {
		xPositions = append(xPositions, region.X)
	}

	// Cluster X positions
	columns := make([][]Region, 0)
	columnX := make([]float64, 0)
	tolerance := 50.0 // pixels

	for _, x := range xPositions {
		found := false
		for _, colX := range columnX {
			if math.Abs(x-colX) < tolerance {
				// Add to existing column
				found = true
				break
			}
		}
		if !found {
			columnX = append(columnX, x)
		}
	}

	// Assign regions to columns
	for _, colX := range columnX {
		column := make([]Region, 0)
		for _, region := range regions {
			if math.Abs(region.X-colX) < tolerance {
				column = append(column, region)
			}
		}
		columns = append(columns, column)
	}

	return columns
}

