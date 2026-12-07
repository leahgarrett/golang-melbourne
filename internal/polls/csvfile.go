package polls

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

// ReadCSV reads a survey export, keeping only the columns named in headers:
// one map per response, from header to trimmed answer. Every other column
// (names, contact details, free text) is left out of what it returns.
// It is an error if a header is missing, which catches typos in questions.yaml,
// or if a requested header appears twice, because we could not tell which
// column was meant.
func ReadCSV(path string, headers []string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // Google Forms rows can be short
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%s: empty file", path)
	}

	index := map[string]int{}
	seen := map[string]int{}
	for i, h := range records[0] {
		h = strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")) // Excel-style byte order mark
		index[h] = i
		seen[h]++
	}
	cols := make(map[string]int, len(headers))
	for _, h := range headers {
		if seen[h] > 1 {
			return nil, fmt.Errorf("%s: column %q appears more than once", path, h)
		}
		i, ok := index[h]
		if !ok {
			return nil, fmt.Errorf("%s: no column %q", path, h)
		}
		cols[h] = i
	}

	rows := make([]map[string]string, 0, len(records)-1)
	for _, rec := range records[1:] {
		row := make(map[string]string, len(cols))
		for h, i := range cols {
			if i < len(rec) {
				row[h] = strings.TrimSpace(rec[i])
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}
