package tags

import (
	"encoding/csv"
	"fmt"
	"gologix_publisher/pkg/types"
	"io"
	"os"
	"strings"
)

// LoadTags reads tag definitions from a CSV file, skipping comment lines and disabled tags
// Expected columns: tag_name, controllogix_path, data_type, enabled, description (optional)
func LoadTags(path string) ([]types.TagDef, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open tags file %s: %w", path, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comment = '#'
	r.TrimLeadingSpace = true

	var tags []types.TagDef
	first := true

	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Skip malformed lines
			continue
		}

		// Skip header row
		if first {
			first = false
			if len(record) > 0 && strings.ToLower(strings.TrimSpace(record[0])) == "tag_name" {
				continue
			}
		}

		// Require at least 4 columns: tag_name, controllogix_path, data_type, enabled
		if len(record) < 4 {
			continue
		}

		// Check if tag is enabled
		enabled := strings.ToLower(strings.TrimSpace(record[3])) == "true"

		description := ""
		if len(record) > 4 {
			description = strings.TrimSpace(record[4])
		}

		tags = append(tags, types.TagDef{
			Name:        strings.TrimSpace(record[0]),
			NodeID:      strings.TrimSpace(record[1]), // ControlLogix path (not OPC node ID)
			DataType:    strings.TrimSpace(record[2]),
			Enabled:     enabled,
			Description: description,
		})
	}

	return tags, nil
}
