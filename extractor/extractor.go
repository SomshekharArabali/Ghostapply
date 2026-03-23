package extractor

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"ghostapply/portals"
)

// FromRaw normalises TinyFish resultJson into a slice of Job structs.
// TinyFish may return a JSON array directly, or an object with a jobs/results key.
func FromRaw(raw json.RawMessage, sourceID string) ([]portals.Job, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty result")
	}

	// Try direct array first
	var arr []map[string]interface{}
	if err := json.Unmarshal(raw, &arr); err == nil {
		return normalize(arr, sourceID), nil
	}

	// Try object with jobs/results/data key
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, fmt.Errorf("cannot parse resultJson: %w", err)
	}
	for _, key := range []string{"jobs", "results", "data", "listings"} {
		if v, ok := obj[key]; ok {
			if err := json.Unmarshal(v, &arr); err == nil {
				return normalize(arr, sourceID), nil
			}
		}
	}

	return nil, fmt.Errorf("could not find job array in resultJson")
}

func normalize(raw []map[string]interface{}, sourceID string) []portals.Job {
	jobs := make([]portals.Job, 0, len(raw))
	for _, m := range raw {
		j := portals.Job{
			SourceID:    sourceID,
			Title:       str(m, "title"),
			Company:     str(m, "company"),
			Location:    str(m, "location"),
			JobURL:      str(m, "job_url", "url", "link"),
			Description: str(m, "description", "description_snippet", "snippet"),
			PostedAt:    str(m, "posted_at", "date", "posted"),
			Salary:      str(m, "salary", "compensation", "pay"),
			Status:      "new",
			Version:     1,
			LastUpdated: time.Now().UTC(),
		}

		if j.Title == "" || j.JobURL == "" {
			continue // skip malformed
		}

		// Stable ID: sourceID + hash of URL
		urlHash := fmt.Sprintf("%x", sha256.Sum256([]byte(j.JobURL)))[:12]
		j.ID = sourceID + ":" + urlHash

		// Content hash for dedup
		content := strings.Join([]string{j.Title, j.Company, j.Location, j.Salary}, "|")
		h := sha256.Sum256([]byte(content))
		j.ContentHash = fmt.Sprintf("%x", h)

		jobs = append(jobs, j)
	}
	return jobs
}

// str tries multiple keys and returns the first non-empty string value
func str(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}
