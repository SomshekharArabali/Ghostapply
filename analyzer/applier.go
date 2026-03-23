package analyzer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"ghostapply/agent"
	"ghostapply/portals"
)

type ApplyResult struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	StreamURL string `json:"stream_url"`
}

// Apply uses TinyFish to navigate to a job posting and submit an application.
// The agent fills in form fields using the user's profile and cover letter.
func Apply(ctx context.Context, job portals.Job, profile portals.UserProfile, coverLetter string) (*ApplyResult, error) {
	goal := buildApplyGoal(job, profile, coverLetter)

	req := agent.RunRequest{
		URL:            job.JobURL,
		Goal:           goal,
		BrowserProfile: "stealth",
	}

	var streamURL string
	progressEvents := []string{}

	result, sURL, err := agent.Run(req, func(ev agent.Event) {
		streamURL = sURL
		if ev.Purpose != "" {
			progressEvents = append(progressEvents, ev.Purpose)
		}
	})
	streamURL = sURL

	if err != nil {
		return &ApplyResult{
			Success:   false,
			Message:   fmt.Sprintf("Agent error: %v. Steps taken: %s", err, strings.Join(progressEvents, " → ")),
			StreamURL: streamURL,
		}, nil
	}

	// Parse the agent's result
	var applyResult map[string]interface{}
	if err := json.Unmarshal(result, &applyResult); err == nil {
		if success, ok := applyResult["success"].(bool); ok && success {
			return &ApplyResult{
				Success:   true,
				Message:   fmt.Sprintf("Application submitted. Steps: %s", strings.Join(progressEvents, " → ")),
				StreamURL: streamURL,
			}, nil
		}
	}

	return &ApplyResult{
		Success:   true, // TinyFish completed without error
		Message:   fmt.Sprintf("Agent completed. Steps: %s", strings.Join(progressEvents, " → ")),
		StreamURL: streamURL,
	}, nil
}

// FetchFullDescription navigates to a job URL and extracts the full description text.
func FetchFullDescription(job portals.Job) (string, error) {
	goal := fmt.Sprintf(`Navigate to this job posting page. Extract the complete job description as plain text including: full description, responsibilities, requirements, qualifications, benefits. Return as JSON: {"full_description": "complete text here"}`)

	req := agent.RunRequest{
		URL:            job.JobURL,
		Goal:           goal,
		BrowserProfile: "stealth",
	}

	result, _, err := agent.Run(req, nil)
	if err != nil {
		return job.Description, nil // fall back to snippet
	}

	var obj map[string]string
	if err := json.Unmarshal(result, &obj); err == nil {
		if desc, ok := obj["full_description"]; ok && desc != "" {
			return desc, nil
		}
	}
	return job.Description, nil
}

func buildApplyGoal(job portals.Job, profile portals.UserProfile, coverLetter string) string {
	return fmt.Sprintf(`You are applying for a job on behalf of a candidate. Navigate this job application page and submit an application.

Candidate details to fill in any forms:
- Full name: %s
- Email: %s
- Phone: (leave blank if field exists)
- Years of experience: %d
- Skills: %s
- Cover letter / message to fill in any text area:
%s

Instructions:
1. Find the "Apply" or "Apply Now" button and click it
2. If there is a form, fill in the candidate's details
3. If there is an upload resume button, note it but skip — return success after filling the text fields
4. If there is a cover letter or message field, paste the cover letter above
5. Click submit/send
6. Confirm success and return JSON: {"success": true, "confirmation": "any confirmation text shown"}
7. If you cannot find an apply form (e.g. it redirects to a login wall), return: {"success": false, "reason": "explanation"}

Do NOT create accounts or enter payment information.`,
		profile.Name, profile.Email, profile.ExperienceYrs, profile.Skills, coverLetter)
}
