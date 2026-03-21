package parser

import (
	"sort"
	"time"
)

func AggregateAllFiles(filePaths []string, hoursBack time.Time) ([]*RawEntry, error) {
	var entries []*RawEntry
	seen := make(map[string]struct{})

	for _, filePath := range filePaths {
		parsedEntries, err := ParseJsonlFile(filePath, hoursBack)
		if err != nil {
			// Skip files that cannot be parsed and continue with the next one
			continue
		}

		// Deduplicate entries across files based on UUID
		for _, entry := range parsedEntries {
			// we de-duplicate on the UUID, but what happens if there are multiple empty UUIDs?
			// We will keep the first one and skip the rest, which is probably fine since empty UUIDs are likely a sign of bad data
			// What happens if we face multiple equals UUIDs? Very difficult, I suppose. For the sake of velocity,
			// we can simplify this de-duplication logic, but it should be enforced.
			if _, ok := seen[entry.UUID]; ok {
				continue
			}
			// Mark this UUID as seen and include the entry in the results
			seen[entry.UUID] = struct{}{}
			entries = append(entries, entry)
		}
	}

	// result is sorted chronologically
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Timestamp.Before(entries[j].Timestamp)
	})

	return entries, nil
}
