package matcher

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"ghostapply/portals"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// ScoreResult holds relevance score and reasoning for a job
type ScoreResult struct {
	JobID  string `json:"job_id"`
	Score  int    `json:"score"`
	Reason string `json:"reason"`
}

// ScoreBatch scores a batch of jobs against the user profile in a single LLM call.
func ScoreBatch(ctx context.Context, jobs []portals.Job, profile portals.UserProfile) ([]ScoreResult, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		// No Gemini key: return max score for everything (pass-through mode)
		log.Println("matcher: GEMINI_API_KEY not set, skipping scoring")
		results := make([]ScoreResult, len(jobs))
		for i, j := range jobs {
			results[i] = ScoreResult{JobID: j.ID, Score: 75, Reason: "scoring disabled"}
		}
		return results, nil
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("gemini client: %w", err)
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.5-flash")
	model.ResponseMIMEType = "application/json"

	// Build a compact job list for the prompt
	type jobSummary struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Company  string `json:"company"`
		Location string `json:"location"`
		Salary   string `json:"salary"`
		Snippet  string `json:"snippet"`
	}
	summaries := make([]jobSummary, len(jobs))
	for i, j := range jobs {
		summaries[i] = jobSummary{j.ID, j.Title, j.Company, j.Location, j.Salary, j.Description}
	}
	jobsJSON, _ := json.Marshal(summaries)

	prompt := fmt.Sprintf(`You are a job relevance engine.

Candidate profile:
- Name: %s
- Target role: %s
- Target location: %s  
- Years of experience: %d
- Skills: %s
- Resume summary: %s

Score each job 0-100 for relevance to this candidate. Consider: title match, location match, required seniority, salary range. Be strict — only score above 70 if it is a genuinely strong match.

Jobs to score:
%s

Return ONLY a JSON array: [{"job_id": "...", "score": 0-100, "reason": "one sentence"}]`,
		profile.Name, profile.TargetRole, profile.TargetLocation,
		profile.ExperienceYrs, profile.Skills,
		truncate(profile.ResumeText, 600),
		string(jobsJSON),
	)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("gemini generate: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty gemini response")
	}

	raw := fmt.Sprintf("%s", resp.Candidates[0].Content.Parts[0])
	// Strip potential markdown fences
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	var results []ScoreResult
	if err := json.Unmarshal([]byte(raw), &results); err != nil {
		return nil, fmt.Errorf("parse scores: %w — raw: %s", err, raw)
	}
	return results, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
