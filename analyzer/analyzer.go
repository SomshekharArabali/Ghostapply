package analyzer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"ghostapply/portals"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// Analyze does a deep read of a job posting and generates a cover letter draft.
// It uses TinyFish to fetch the full job description, then Gemini to analyze it.
func Analyze(ctx context.Context, job portals.Job, profile portals.UserProfile, fullDescription string) (*portals.Analysis, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return mockAnalysis(job), nil
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("gemini client: %w", err)
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.5-flash")
	model.ResponseMIMEType = "application/json"

	prompt := fmt.Sprintf(`You are an expert career coach and proposal writer.

Candidate:
- Name: %s
- Email: %s
- Target role: %s
- Experience: %d years
- Skills: %s
- Bio / cover letter seed: %s
- Resume text:
%s

Job posting at %s:
%s

Analyze this job and return ONLY a JSON object with exactly these fields:
{
  "summary": "2-3 sentence plain English summary of the role",
  "match_score": 0-100,
  "match_reasons": ["reason 1", "reason 2"],
  "gap_reasons": ["gap 1"],
  "required_skills": ["skill1", "skill2"],
  "missing_skills": ["missing1"],
  "eligibility_notes": "one paragraph on fit",
  "draft_cover_letter": "full ready-to-send cover letter using candidate's name and bio",
  "interview_tips": ["tip 1", "tip 2", "tip 3"],
  "salary_benchmark": "market range for this role and location",
  "should_apply": true or false
}`,
		profile.Name, profile.Email, profile.TargetRole,
		profile.ExperienceYrs, profile.Skills, profile.Bio,
		truncate(profile.ResumeText, 1200),
		job.JobURL,
		truncate(fullDescription, 3000),
	)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("gemini generate: %w", err)
	}

	if len(resp.Candidates) == 0 {
		return nil, fmt.Errorf("empty gemini response")
	}

	raw := fmt.Sprintf("%s", resp.Candidates[0].Content.Parts[0])
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	var a portals.Analysis
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return nil, fmt.Errorf("parse analysis: %w", err)
	}
	a.JobID = job.ID
	a.AnalyzedAt = time.Now().UTC().Format(time.RFC3339)
	return &a, nil
}

// GenerateCoverLetter generates a tailored cover letter for a specific job.
func GenerateCoverLetter(ctx context.Context, job portals.Job, profile portals.UserProfile) (string, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return mockCoverLetter(profile, job), nil
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return "", err
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.5-flash")

	prompt := fmt.Sprintf(`Write a concise, compelling cover letter for this job application.

Candidate: %s
Skills: %s
Experience: %d years
Bio: %s

Job: %s at %s (%s)

Write 3 short paragraphs. First: why interested. Second: relevant experience and skills. Third: call to action. 
Use a professional but warm tone. Do not use generic phrases like "I am writing to express my interest."
Sign off with the candidate's name.`,
		profile.Name, profile.Skills, profile.ExperienceYrs, profile.Bio,
		job.Title, job.Company, job.Location,
	)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", err
	}
	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("empty response")
	}
	return fmt.Sprintf("%s", resp.Candidates[0].Content.Parts[0]), nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func mockAnalysis(job portals.Job) *portals.Analysis {
	return &portals.Analysis{
		JobID:            job.ID,
		Summary:          "This is a strong engineering role at a well-funded company. The position requires backend expertise and cloud infrastructure knowledge.",
		MatchScore:       82,
		MatchReasons:     []string{"Title matches target role", "Remote-friendly location", "Tech stack aligns with skills"},
		GapReasons:       []string{"May require Kubernetes experience"},
		RequiredSkills:   []string{"Go", "Python", "AWS", "PostgreSQL"},
		MissingSkills:    []string{"Kubernetes"},
		EligibilityNotes: "Strong match overall. The candidate's experience closely aligns with the role requirements.",
		DraftCoverLetter: fmt.Sprintf("Dear Hiring Team at %s,\n\nI'm excited to apply for the %s role. With my background in backend engineering and distributed systems, I'm confident I can make an immediate impact on your team.\n\nMy experience with Go, Python, and cloud infrastructure maps directly to your requirements. I've built scalable services handling millions of requests and have a track record of shipping reliable systems.\n\nI'd love to discuss how my background fits your needs. Thank you for your time.\n\nBest regards,\n[Your Name]", job.Company, job.Title),
		InterviewTips:    []string{"Prepare system design examples from past work", "Research the company's tech stack and recent eng blog posts", "Have 2-3 questions ready about team culture"},
		SalaryBenchmark:  "Market rate for this role: ₹20L–₹40L (India) or $100k–$150k (US Remote)",
		ShouldApply:      true,
		AnalyzedAt:       time.Now().UTC().Format(time.RFC3339),
	}
}

func mockCoverLetter(profile portals.UserProfile, job portals.Job) string {
	return fmt.Sprintf("Dear Hiring Team at %s,\n\nI'm applying for the %s role. My %d years of experience with %s make me a strong fit.\n\n%s\n\nI'd love to connect and discuss further.\n\nBest,\n%s",
		job.Company, job.Title, profile.ExperienceYrs, profile.Skills, profile.Bio, profile.Name)
}
