package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"ghostapply/analyzer"
	"ghostapply/notifier"
	"ghostapply/portals"
	"ghostapply/scheduler"
	"ghostapply/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func NewRouter(db *store.DB, sched *scheduler.Scheduler, broadcast *notifier.Broadcaster) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	}))

	h := &handlers{db: db, sched: sched, broadcast: broadcast}

	// Profile
	r.Get("/profile", h.getProfile)
	r.Post("/profile", h.saveProfile)

	// Sources (job boards)
	r.Get("/sources", h.listSources)
	r.Post("/sources", h.createSource)
	r.Delete("/sources/{id}", h.deleteSource)
	r.Post("/sources/{id}/crawl", h.triggerCrawl)

	// Jobs
	r.Get("/jobs", h.listJobs)
	r.Get("/jobs/{sourceID}", h.listJobsBySource)
	r.Post("/jobs/{jobID}/analyze", h.triggerAnalysis)
	r.Get("/jobs/{jobID}/analysis", h.getAnalysis)
	r.Post("/jobs/{jobID}/apply", h.applyToJob)
	r.Get("/jobs/{jobID}/application", h.getApplication)

	// Applications
	r.Get("/applications", h.listApplications)

	// SSE live events
	r.Get("/events", h.events)

	return r
}

type handlers struct {
	db        *store.DB
	sched     *scheduler.Scheduler
	broadcast *notifier.Broadcaster
}

// ---- Profile ----

func (h *handlers) getProfile(w http.ResponseWriter, r *http.Request) {
	p, err := h.db.GetProfile()
	if err != nil {
		jsonResp(w, 404, map[string]string{"error": "no profile set"})
		return
	}
	jsonResp(w, 200, p)
}

func (h *handlers) saveProfile(w http.ResponseWriter, r *http.Request) {
	var p portals.UserProfile
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		jsonResp(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if p.ID == "" {
		p.ID = "user"
	}
	if err := h.db.SaveProfile(p); err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}
	jsonResp(w, 200, p)
}

// ---- Sources ----

func (h *handlers) listSources(w http.ResponseWriter, r *http.Request) {
	sources, err := h.db.ListSources()
	if err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}
	if sources == nil {
		sources = []portals.Source{}
	}
	jsonResp(w, 200, sources)
}

func (h *handlers) createSource(w http.ResponseWriter, r *http.Request) {
	var src portals.Source
	if err := json.NewDecoder(r.Body).Decode(&src); err != nil {
		jsonResp(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if src.ID == "" || src.URL == "" {
		jsonResp(w, 400, map[string]string{"error": "id and url required"})
		return
	}
	if src.IntervalMin == 0 {
		src.IntervalMin = 60
	}
	if src.RelevanceThreshold == 0 {
		src.RelevanceThreshold = 60
	}
	// Default goal if not provided
	if src.Goal == "" {
		src.Goal = fmt.Sprintf(`Navigate to %s. Find all job listings. Extract each as JSON: [{title, company, location, job_url, salary, posted_at}].`, src.URL)
	}
	if err := h.db.SaveSource(src); err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}
	h.sched.Schedule(src)
	jsonResp(w, 201, src)
}

func (h *handlers) deleteSource(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.db.DeleteSource(id)
	h.sched.Unschedule(id)
	w.WriteHeader(204)
}

func (h *handlers) triggerCrawl(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.sched.TriggerCrawl(id); err != nil {
		jsonResp(w, 404, map[string]string{"error": err.Error()})
		return
	}
	jsonResp(w, 202, map[string]string{"message": "crawl started"})
}

// ---- Jobs ----

func (h *handlers) listJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := h.db.ListJobs()
	if err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}
	if jobs == nil {
		jobs = []portals.Job{}
	}
	jsonResp(w, 200, jobs)
}

func (h *handlers) listJobsBySource(w http.ResponseWriter, r *http.Request) {
	sourceID := chi.URLParam(r, "sourceID")
	jobs, err := h.db.ListJobsBySource(sourceID)
	if err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}
	if jobs == nil {
		jobs = []portals.Job{}
	}
	jsonResp(w, 200, jobs)
}

func (h *handlers) triggerAnalysis(w http.ResponseWriter, r *http.Request) {
	jobID := decodeJobID(chi.URLParam(r, "jobID"))
	job, err := h.db.GetJob(jobID)
	if err != nil {
		jsonResp(w, 404, map[string]string{"error": "job not found"})
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		profile, err := h.db.GetProfile()
		if err != nil {
			return
		}
		fullDesc, _ := analyzer.FetchFullDescription(job)
		analysis, err := analyzer.Analyze(ctx, job, profile, fullDesc)
		if err != nil {
			return
		}
		h.db.SaveAnalysis(*analysis)
		h.broadcast.Send(notifier.Message{Type: "analysis_ready", Data: analysis})
	}()

	jsonResp(w, 202, map[string]string{"message": fmt.Sprintf("analysis started — poll GET /jobs/%s/analysis", jobID)})
}

func (h *handlers) getAnalysis(w http.ResponseWriter, r *http.Request) {
	jobID := decodeJobID(chi.URLParam(r, "jobID"))
	a, err := h.db.GetAnalysis(jobID)
	if err != nil {
		jsonResp(w, 404, map[string]string{"error": "analysis not ready"})
		return
	}
	jsonResp(w, 200, a)
}

func (h *handlers) applyToJob(w http.ResponseWriter, r *http.Request) {
	jobID := decodeJobID(chi.URLParam(r, "jobID"))
	job, err := h.db.GetJob(jobID)
	if err != nil {
		jsonResp(w, 404, map[string]string{"error": "job not found"})
		return
	}

	// Optional: user can override cover letter in request body
	var body struct {
		CoverLetter string `json:"cover_letter"`
	}
	io.LimitReader(r.Body, 32*1024)
	json.NewDecoder(r.Body).Decode(&body)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		profile, err := h.db.GetProfile()
		if err != nil {
			return
		}

		coverLetter := body.CoverLetter
		if coverLetter == "" {
			// Try existing analysis
			if a, err := h.db.GetAnalysis(jobID); err == nil {
				coverLetter = a.DraftCoverLetter
			}
		}
		if coverLetter == "" {
			// Generate on the fly
			coverLetter, _ = analyzer.GenerateCoverLetter(ctx, job, profile)
		}

		h.db.UpdateJobStatus(jobID, "applying")
		h.broadcast.Send(notifier.Message{
			Type: "apply_started",
			Data: map[string]string{"job_id": jobID, "title": job.Title, "company": job.Company},
		})

		result, err := analyzer.Apply(ctx, job, profile, coverLetter)
		if err != nil {
			h.db.UpdateJobStatus(jobID, "apply_failed")
			return
		}

		app := portals.Application{
			JobID:       jobID,
			SourceID:    job.SourceID,
			CoverLetter: coverLetter,
			AppliedAt:   time.Now().UTC(),
			StreamURL:   result.StreamURL,
		}
		if result.Success {
			app.Status = "submitted"
			h.db.UpdateJobStatus(jobID, "applied")
		} else {
			app.Status = "failed"
			app.ErrorMsg = result.Message
			h.db.UpdateJobStatus(jobID, "apply_failed")
		}
		h.db.SaveApplication(app)
		h.broadcast.Send(notifier.Message{Type: "applied", Data: app})
	}()

	jsonResp(w, 202, map[string]string{"message": "application started — poll GET /jobs/" + jobID + "/application"})
}

func (h *handlers) getApplication(w http.ResponseWriter, r *http.Request) {
	jobID := decodeJobID(chi.URLParam(r, "jobID"))
	a, err := h.db.GetApplication(jobID)
	if err != nil {
		jsonResp(w, 404, map[string]string{"error": "application not found"})
		return
	}
	jsonResp(w, 200, a)
}

func (h *handlers) listApplications(w http.ResponseWriter, r *http.Request) {
	apps, err := h.db.ListApplications()
	if err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}
	if apps == nil {
		apps = []portals.Application{}
	}
	jsonResp(w, 200, apps)
}

// ---- SSE ----

func (h *handlers) events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", 500)
		return
	}

	ch := h.broadcast.Subscribe()
	defer h.broadcast.Unsubscribe(ch)

	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// ---- helpers ----

func jsonResp(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func decodeJobID(id string) string {
	return strings.ReplaceAll(id, "%3A", ":")
}
