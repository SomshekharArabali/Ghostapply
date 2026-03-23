package portals

import "time"

// Source represents a job board or company career page to crawl
type Source struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	URL                string `json:"url"`
	Goal               string `json:"goal"`         // TinyFish natural language goal
	IntervalMin        int    `json:"interval_min"` // crawl frequency
	RelevanceThreshold int    `json:"relevance_threshold"`
}

// UserProfile holds what the user is looking for
type UserProfile struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	ResumeText     string `json:"resume_text"`     // parsed resume content
	ResumeFileName string `json:"resume_filename"`
	TargetRole     string `json:"target_role"`     // e.g. "Senior Backend Engineer"
	TargetLocation string `json:"target_location"` // e.g. "Remote, Pune, Bangalore"
	ExperienceYrs  int    `json:"experience_yrs"`
	Skills         string `json:"skills"`          // comma separated
	SalaryMin      string `json:"salary_min"`
	Bio            string `json:"bio"`             // short cover letter seed
}

// Job is a discovered job posting
type Job struct {
	ID             string    `json:"id"`              // sourceID:jobID
	SourceID       string    `json:"source_id"`
	Title          string    `json:"title"`
	Company        string    `json:"company"`
	Location       string    `json:"location"`
	JobURL         string    `json:"job_url"`
	Description    string    `json:"description"`
	PostedAt       string    `json:"posted_at"`
	Salary         string    `json:"salary"`
	ContentHash    string    `json:"content_hash"`
	Version        int       `json:"version"`
	Status         string    `json:"status"`          // new | updated | applied | skipped
	RelevanceScore int       `json:"relevance_score"` // 0-100 from Gemini
	LastUpdated    time.Time `json:"last_updated"`
}

// Application tracks an apply action
type Application struct {
	JobID       string    `json:"job_id"`
	SourceID    string    `json:"source_id"`
	Status      string    `json:"status"`       // pending | submitted | failed
	CoverLetter string    `json:"cover_letter"`
	AppliedAt   time.Time `json:"applied_at"`
	ErrorMsg    string    `json:"error_msg,omitempty"`
	StreamURL   string    `json:"stream_url,omitempty"` // TinyFish live browser URL
}

// Analysis is the deep analysis of a job posting
type Analysis struct {
	JobID              string   `json:"job_id"`
	Summary            string   `json:"summary"`
	MatchScore         int      `json:"match_score"`
	MatchReasons       []string `json:"match_reasons"`
	GapReasons         []string `json:"gap_reasons"`
	RequiredSkills     []string `json:"required_skills"`
	MissingSkills      []string `json:"missing_skills"`
	EligibilityNotes   string   `json:"eligibility_notes"`
	DraftCoverLetter   string   `json:"draft_cover_letter"`
	InterviewTips      []string `json:"interview_tips"`
	SalaryBenchmark    string   `json:"salary_benchmark"`
	ShouldApply        bool     `json:"should_apply"`
	AnalyzedAt         string   `json:"analyzed_at"`
}

// DefaultSources are the built-in job boards with their TinyFish goals
var DefaultSources = []Source{
	{
		ID:          "linkedin",
		Name:        "LinkedIn Jobs",
		URL:         "https://www.linkedin.com/jobs/search/",
		Goal:        `Navigate to LinkedIn Jobs search. Search for "{role}" in "{location}". Extract all visible job cards as JSON array with fields: title (str), company (str), location (str), job_url (str), posted_at (str), salary (str, empty if not shown). Return up to 25 results.`,
		IntervalMin: 60,
	},
	{
		ID:          "wellfound",
		Name:        "Wellfound (AngelList)",
		URL:         "https://wellfound.com/jobs",
		Goal:        `Go to Wellfound jobs. Search for "{role}". Filter by remote if location is remote. Extract all job listings as JSON array: [{title, company, location, job_url, salary, posted_at}]. Return up to 20 results.`,
		IntervalMin: 90,
	},
	{
		ID:          "naukri",
		Name:        "Naukri",
		URL:         "https://www.naukri.com/",
		Goal:        `Search Naukri for "{role}" jobs in "{location}". Extract job listings from the results page as JSON array: [{title, company, location, job_url, salary, posted_at, description_snippet}]. Return up to 20 results.`,
		IntervalMin: 60,
	},
	{
		ID:          "internshala",
		Name:        "Internshala",
		URL:         "https://internshala.com/jobs/",
		Goal:        `Browse Internshala jobs section. Search for "{role}". Extract all visible job listings as JSON array: [{title, company, location, job_url, salary, posted_at}]. Return up to 20 results.`,
		IntervalMin: 120,
	},
	{
		ID:          "ycombinator",
		Name:        "Y Combinator Jobs",
		URL:         "https://www.ycombinator.com/jobs",
		Goal:        `Go to YC jobs board. Find jobs matching "{role}". Extract listings as JSON array: [{title, company, location, job_url, salary, posted_at}]. Return up to 20 results.`,
		IntervalMin: 120,
	},
}
