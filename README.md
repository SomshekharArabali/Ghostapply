# GhostApply

**Apply to jobs while you sleep.**

GhostApply is an autonomous job application agent. It watches LinkedIn, Naukri, Wellfound, Internshala, and any company career page for new openings, scores them against your profile using Gemini AI, and submits applications — including a tailored cover letter — without you touching a single form.

Built for the [TinyFish $2M Pre-Accelerator Hackathon 2026](https://tinyfish.ai).

---

## The Problem

Job hunting is repetitive, humiliating busywork. You visit the same five job boards every day. You fill in the same name, email, and work history on a different broken Workday portal every time. You write a slightly different version of the same cover letter for every company.

The data exists. The forms exist. The only thing missing was an agent that could navigate the real, hostile, anti-bot, JavaScript-rendered web and actually do this work for you.

TinyFish is what makes GhostApply possible.

---

## What it does

1. **Monitors** job boards and company career pages on a configurable schedule
2. **Extracts** job listings using TinyFish's goal-based web agent — no CSS selectors, no brittle scrapers
3. **Scores** each job 0–100 against your profile using Gemini 2.5 Flash
4. **Filters** below your relevance threshold so you only see real matches
5. **Analyzes** jobs on demand: reads the full job description, checks eligibility, flags skill gaps, benchmarks salary, writes a draft cover letter
6. **Applies** by navigating to the application form and submitting it with your details and AI-generated cover letter

GhostApply never auto-submits without your explicit action. The Apply button is always yours to press.

---

## Architecture

```
User profile (role, location, resume, bio)
        ↓
Scheduler (cron per source)
        ↓
TinyFish web agent (SSE stream)
        ↓  goal-based navigation — no selectors
Extractor (raw JSON → Job structs)
        ↓  shape-agnostic
Gemini 2.5 Flash (relevance scoring)
        ↓  single call per batch
BBolt (two-key deduplication)
        ↓  primary: sourceID:urlHash
        ↓  version: SHA256 of title+company+location+salary
SSE broadcast → React dashboard
        ↓  on demand
TinyFish (fetch full job description)
        ↓
Gemini 2.5 Flash (deep analysis + cover letter)
        ↓
TinyFish (navigate apply form + submit)
```

Each stage has one job. The scheduler doesn't know about HTTP. The extractor doesn't know about storage. The notifier doesn't know about portals.

---

## Stack

| Layer | Choice | Why |
|---|---|---|
| Backend | Go 1.22 | Single binary, fast, easy cross-compile |
| Web agent | TinyFish API | Only way to navigate real anti-bot job portals |
| AI | Gemini 2.5 Flash | Fast, cheap, excellent at structured output |
| Storage | BBolt | No server, no migrations, single file |
| Router | Chi | Minimal, idiomatic |
| Frontend | React + Vite | Fast dev, no framework overhead |
| Fonts | Syne + DM Sans | Distinctive, not Inter |

---

## Quick start

### Prerequisites

- Go 1.22+
- Node.js 18+
- [TinyFish API key](https://tinyfish.ai) — sign up and get credits
- [Gemini API key](https://aistudio.google.com) — free tier is fine

### 1. Clone and configure

```bash
git clone https://github.com/yourname/ghostapply
cd ghostapply
cp .env.example .env
# Edit .env — set TINYFISH_API_KEY and GEMINI_API_KEY
```

### 2. Run backend

```bash
go mod tidy
go build -o ghostapply ./cmd/main.go
export $(cat .env | xargs) && ./ghostapply
# Backend running at http://localhost:8080
```

### 3. Run frontend

```bash
cd ghostapply-frontend
npm install
npm run dev
# Dashboard at http://localhost:5173
```

### 4. Set up your profile

Open `http://localhost:5173/profile` and fill in:
- Your name and email (used in application forms)
- Target role and location
- Skills (comma separated)
- A 2–3 sentence bio (used as the cover letter seed)
- Paste your resume text

### 5. Add a job board

Go to **Job Boards** and quick-add LinkedIn, Naukri, or Wellfound. GhostApply fires an immediate crawl and starts the schedule.

---

## Development with mock mode

Set `USE_MOCK=true` in `.env` to run without spending TinyFish credits. The mock agent returns fake job listings and simulates apply actions.

```bash
USE_MOCK=true ./ghostapply
```

---

## Cross-compile

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o ghostapply ./cmd/main.go

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o ghostapply ./cmd/main.go

# Windows
GOOS=windows GOARCH=amd64 go build -o ghostapply.exe ./cmd/main.go
```

---

## Environment variables

| Variable | Required | Default | Notes |
|---|---|---|---|
| `TINYFISH_API_KEY` | Yes* | — | TinyFish web agent API key |
| `GEMINI_API_KEY` | No | — | Gemini 2.5 Flash API key. If unset, all jobs pass scoring. |
| `DB_PATH` | No | `ghostapply.db` | BBolt database file path |
| `ADDR` | No | `:8080` | HTTP listen address |
| `USE_MOCK` | No | `false` | `true` = bypass TinyFish, use mock agent |

*Not required when `USE_MOCK=true`

---

## API reference

All endpoints return JSON. All POST bodies are JSON.

### Profile

```
GET  /profile          Get current profile
POST /profile          Save profile
```

### Sources (job boards)

```
GET    /sources                List all sources
POST   /sources                Add a source (fires immediate crawl)
DELETE /sources/{id}           Remove a source
POST   /sources/{id}/crawl     Trigger a manual crawl
```

**Add a source:**
```bash
curl -X POST http://localhost:8080/sources \
  -H "Content-Type: application/json" \
  -d '{
    "id": "linkedin",
    "name": "LinkedIn Jobs",
    "url": "https://www.linkedin.com/jobs/search/",
    "goal": "Search for \"{role}\" in \"{location}\". Extract all job cards as JSON: [{title, company, location, job_url, salary, posted_at}].",
    "interval_min": 60,
    "relevance_threshold": 65
  }'
```

### Jobs

```
GET  /jobs                             All jobs across all sources
GET  /jobs/{sourceID}                  Jobs for a specific source
POST /jobs/{jobID}/analyze             Trigger deep analysis (async)
GET  /jobs/{jobID}/analysis            Get analysis result (404 if not ready)
POST /jobs/{jobID}/apply               Trigger application (async)
GET  /jobs/{jobID}/application         Get application result
```

### Applications

```
GET /applications     All submitted applications
```

### Live events (SSE)

```
GET /events
```

Events:
```json
{"type": "new_job",        "data": {…job object…}}
{"type": "updated_job",    "data": {…job object…}}
{"type": "crawl_progress", "data": {"source_id": "…", "step": "…", "status": "running"}}
{"type": "crawl_done",     "data": {"source_id": "…", "new": 3, "updated": 1}}
{"type": "applied",        "data": {…application object…}}
{"type": "analysis_ready", "data": {…analysis object…}}
```

---

## Data objects

### Job object

```json
{
  "id": "linkedin:a3f9c12d8b4e",
  "source_id": "linkedin",
  "title": "Senior Backend Engineer",
  "company": "Stripe",
  "location": "Remote",
  "job_url": "https://stripe.com/jobs/senior-backend-1234",
  "description": "We are looking for...",
  "salary": "$160k–$220k",
  "posted_at": "2 days ago",
  "relevance_score": 87,
  "status": "new",
  "version": 1,
  "last_updated": "2026-03-23T08:00:00Z"
}
```

`status` values: `new` | `updated` | `applying` | `applied` | `apply_failed` | `skipped`

### Analysis object

```json
{
  "job_id": "linkedin:a3f9c12d8b4e",
  "summary": "Senior backend role at Stripe focused on payments infrastructure...",
  "match_score": 87,
  "match_reasons": ["Go experience matches primary stack", "Remote location fits preference"],
  "gap_reasons": ["May require Payments domain knowledge"],
  "required_skills": ["Go", "gRPC", "PostgreSQL", "Kubernetes"],
  "missing_skills": ["Kubernetes"],
  "eligibility_notes": "Strong overall match. Candidate's distributed systems experience is directly relevant.",
  "draft_cover_letter": "Dear Stripe Hiring Team,\n\n...",
  "interview_tips": ["Prepare system design for high-throughput payment flows", "..."],
  "salary_benchmark": "Market rate for this role: $150k–$220k",
  "should_apply": true,
  "analyzed_at": "2026-03-23T08:15:00Z"
}
```

---

## Project structure

```
ghostapply/
├── cmd/
│   └── main.go              Binary entrypoint, wiring, graceful shutdown
├── agent/
│   └── tinyfish.go          TinyFish SSE client + mock agent
├── analyzer/
│   ├── analyzer.go          Gemini deep analysis + cover letter generation
│   └── applier.go           TinyFish application submitter
├── api/
│   └── router.go            Chi router + all REST handlers + SSE endpoint
├── extractor/
│   └── extractor.go         Raw TinyFish JSON → Job structs (shape-agnostic)
├── matcher/
│   └── scorer.go            Gemini relevance scoring (batch)
├── notifier/
│   └── broadcast.go         SSE fan-out broadcaster
├── portals/
│   └── types.go             Job, UserProfile, Application, Analysis types + default sources
├── scheduler/
│   └── scheduler.go         Cron engine, immediate-fire on registration, crawl pipeline
├── store/
│   └── store.go             BBolt, two-key deduplication, version tracking
├── ghostapply-frontend/
│   ├── src/
│   │   ├── App.jsx           Root component, routing, SSE wiring, toasts
│   │   ├── components/
│   │   │   ├── Layout.jsx    Sidebar navigation
│   │   │   ├── JobCard.jsx   Job card with inline analysis panel
│   │   │   └── AnalysisPanel.jsx  AI analysis display + cover letter
│   │   ├── pages/
│   │   │   ├── Dashboard.jsx  Stats overview + recent activity
│   │   │   ├── Jobs.jsx       Full job feed with search + filters
│   │   │   ├── Applications.jsx  Application tracker
│   │   │   ├── Sources.jsx    Job board management
│   │   │   └── Profile.jsx    User profile + resume upload
│   │   ├── hooks/
│   │   │   ├── useSSE.js      SSE subscription hook
│   │   │   └── useJobs.js     Jobs state management
│   │   └── lib/
│   │       ├── api.js         API client (all endpoints)
│   │       └── defaults.js    Default job board configs
│   └── package.json
├── .env.example
└── go.mod
```

---

## What makes this different from existing tools

Every job search tool today — LinkedIn Easy Apply, Naukri, Instahyre — requires you to be on their platform. They don't talk to each other. Company career pages are invisible to them.

GhostApply is not a job board aggregator. It's a browser agent. It navigates the actual web — Workday portals, Greenhouse forms, Lever, custom PHP career pages — the same ones that defeat every other scraper. The moment a company posts a role anywhere on the internet, GhostApply finds it and applies.

TinyFish is the only thing that makes this possible. Goal-based web navigation with no selectors means no maintenance when a portal redesigns its UI, and no manual work when adding a new source.

---

## Tradeoffs

**BBolt over Postgres.** No server, no migrations, single file. The query patterns here don't need SQL — we're doing key lookups and full scans of at most a few thousand records.

**Single binary.** No separate scheduler, no message queue, no worker pool. One `./ghostapply` starts everything. One SIGTERM stops it cleanly.

**SSE over WebSockets.** Unidirectional, HTTP/1.1 compatible, trivially reconnectable. The dashboard never needs to send data over the event channel.

**Goal-based extraction over CSS selectors.** When LinkedIn redesigns its job cards (it does, every few months), nothing in GhostApply breaks.

**On-demand analysis over automatic.** Not every job warrants deep analysis. You decide which jobs are worth the 2–5 minute deep read and cover letter generation.

**Human-in-the-loop apply.** The Apply button always requires a click. GhostApply does the work; you make the decision.

---

## What this is good at

- Job boards with anti-bot measures (LinkedIn, Naukri)
- Sites requiring multi-step navigation to reach listings
- Paginated results across an unknown number of pages
- Writing tailored cover letters at scale
- Tracking application history across every source in one place

## What this is not good at

- Sub-30-second latency — TinyFish sessions take 1–3 minutes per portal
- Portals requiring MFA-authenticated sessions
- Uploading PDF resumes (form-fill text fields only in current version)
- High-volume automated applications (this is a tool, not a spam machine)

---

## Built for

[TinyFish $2M Pre-Accelerator Hackathon 2026](https://tinyfish.ai)

> "Most tools just find opportunities. GhostApply wins them."
