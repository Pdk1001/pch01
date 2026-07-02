package config

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// PLCTag represents a PLC tag configuration from PCH01.csv
type PLCTag struct {
	Name        string
	Description string
	DataType    string
	Timebase    string // e.g., "seconds", "minutes", etc.
}

// ProductionConfig holds all production-related configuration
type ProductionConfig struct {
	PLCTags          map[string]PLCTag
	ProductionTags   []string // List of production-related tag names
	EquipmentStates  []string // VP1, VP2 state tags
	ShiftDayTag      string   // Shift_Day tag name
	RuntimeTags      []string // Runtime array tags
	ProductionCounts []string // Production count array tags
}

// LoadProductionConfig loads PLC configuration from PCH01.csv
func LoadProductionConfig(csvPath string) (*ProductionConfig, error) {
	config := &ProductionConfig{
		PLCTags:        make(map[string]PLCTag),
		ProductionTags: []string{},
		ShiftDayTag:    "Shift_Day",
	}

	file, err := os.Open(csvPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV file: %v", err)
	}

	// Skip header row
	for i, record := range records {
		if i == 0 {
			continue // Skip header
		}

		if len(record) < 6 {
			continue // Skip incomplete records
		}

		// PCH01.csv format: topic_name,ip_address,tag_name,update_rate,description,data_type
		tagName := strings.TrimSpace(record[2])     // tag_name column
		description := strings.TrimSpace(record[4]) // description column
		dataType := strings.TrimSpace(record[5])    // data_type column
		timebase := ""

		// Extract timebase from description if present
		if strings.Contains(description, "(seconds)") {
			timebase = "seconds"
		} else if strings.Contains(description, "(minutes)") {
			timebase = "minutes"
		}

		tag := PLCTag{
			Name:        tagName,
			Description: description,
			DataType:    dataType,
			Timebase:    timebase,
		}

		config.PLCTags[tagName] = tag

		// Categorize production-related tags
		if isProductionTag(tagName, description) {
			config.ProductionTags = append(config.ProductionTags, tagName)
		}

		if isEquipmentStateTag(tagName) {
			config.EquipmentStates = append(config.EquipmentStates, tagName)
		}

		if isRuntimeTag(tagName) {
			config.RuntimeTags = append(config.RuntimeTags, tagName)
		}

		if isProductionCountTag(tagName) {
			config.ProductionCounts = append(config.ProductionCounts, tagName)
		}
	}

	return config, nil
}

// isProductionTag determines if a tag is production-related
func isProductionTag(name, description string) bool {
	productionKeywords := []string{
		"Shift_Day", "VP1_Runtime", "VP2_Runtime",
		"VP1_Production", "VP2_Production", "VP1_Count", "VP2_Count",
		"Day_Shift", "Night_Shift", "Production", "Count", "Runtime",
	}

	nameLower := strings.ToLower(name)
	descLower := strings.ToLower(description)

	for _, keyword := range productionKeywords {
		keywordLower := strings.ToLower(keyword)
		if strings.Contains(nameLower, keywordLower) || strings.Contains(descLower, keywordLower) {
			return true
		}
	}

	return false
}

// isEquipmentStateTag determines if a tag represents equipment state
func isEquipmentStateTag(name string) bool {
	return strings.Contains(name, "VP1_") || strings.Contains(name, "VP2_")
}

// isRuntimeTag determines if a tag is a runtime array tag
func isRuntimeTag(name string) bool {
	return strings.Contains(name, "Runtime") && (strings.Contains(name, "[") || strings.Contains(name, "_"))
}

// isProductionCountTag determines if a tag is a production count array tag
func isProductionCountTag(name string) bool {
	return (strings.Contains(name, "Production") || strings.Contains(name, "Count")) &&
		(strings.Contains(name, "[") || strings.Contains(name, "_"))
}

// GetArrayIndex extracts array index from tag name like "VP1_Runtime_Day_Shift[3]"
func GetArrayIndex(tagName string) (int, error) {
	// Look for [X] pattern
	start := strings.Index(tagName, "[")
	end := strings.Index(tagName, "]")

	if start == -1 || end == -1 || end <= start {
		return -1, fmt.Errorf("no array index found in tag: %s", tagName)
	}

	indexStr := tagName[start+1 : end]
	return strconv.Atoi(indexStr)
}

// IsShiftDayTag checks if this is the Shift_Day tag
func (pc *ProductionConfig) IsShiftDayTag(tagName string) bool {
	return tagName == pc.ShiftDayTag
}

// GetProductionTags returns all production-related tag names
func (pc *ProductionConfig) GetProductionTags() []string {
	return pc.ProductionTags
}

// GetTag returns tag configuration by name
func (pc *ProductionConfig) GetTag(name string) (PLCTag, bool) {
	tag, exists := pc.PLCTags[name]
	return tag, exists
}
