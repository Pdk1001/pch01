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

		// Require at least 4 columns: tag_name, node_id, data_type, enabled
		if len(record) < 4 {
			continue
		}

		// Check if tag is enabled
		enabled := strings.TrimSpace(strings.ToLower(record[3])) == "true"
		if !enabled {
			continue
		}

		tags = append(tags, types.TagDef{
			Name:     strings.TrimSpace(record[0]),
			NodeID:   strings.TrimSpace(record[1]),
			DataType: strings.TrimSpace(record[2]),
			Enabled:  true,
		})
	}

	return tags, nil
}
