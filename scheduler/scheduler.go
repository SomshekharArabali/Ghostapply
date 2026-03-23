package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"ghostapply/agent"
	"ghostapply/extractor"
	"ghostapply/matcher"
	"ghostapply/notifier"
	"ghostapply/portals"
	"ghostapply/store"
)

type Scheduler struct {
	db        *store.DB
	broadcast *notifier.Broadcaster
	timers    map[string]*time.Timer
	mu        sync.Mutex
	ctx       context.Context
	cancel    context.CancelFunc
}

func New(db *store.DB, broadcast *notifier.Broadcaster) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Scheduler{
		db:        db,
		broadcast: broadcast,
		timers:    make(map[string]*time.Timer),
		ctx:       ctx,
		cancel:    cancel,
	}
	// Resume any sources already in DB
	sources, _ := db.ListSources()
	for _, src := range sources {
		s.Schedule(src)
	}
	return s
}

func (s *Scheduler) Stop() {
	s.cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.timers {
		t.Stop()
	}
}

// Schedule registers a source and fires an immediate crawl, then repeats on interval.
func (s *Scheduler) Schedule(src portals.Source) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if t, ok := s.timers[src.ID]; ok {
		t.Stop()
	}

	// Fire immediately in background
	go s.crawl(src)

	// Then on schedule
	interval := time.Duration(src.IntervalMin) * time.Minute
	s.timers[src.ID] = time.AfterFunc(interval, func() {
		s.Schedule(src)
	})
}

func (s *Scheduler) Unschedule(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.timers[id]; ok {
		t.Stop()
		delete(s.timers, id)
	}
}

func (s *Scheduler) crawl(src portals.Source) {
	log.Printf("scheduler: crawling %s (%s)", src.Name, src.ID)

	s.broadcast.Send(notifier.Message{
		Type: "crawl_progress",
		Data: map[string]string{"source_id": src.ID, "source_name": src.Name, "status": "started"},
	})

	profile, err := s.db.GetProfile()
	if err != nil {
		log.Printf("scheduler: no profile set, skipping %s", src.ID)
		return
	}

	// Interpolate role/location into goal
	goal := strings.ReplaceAll(src.Goal, "{role}", profile.TargetRole)
	goal = strings.ReplaceAll(goal, "{location}", profile.TargetLocation)

	req := agent.RunRequest{
		URL:            src.URL,
		Goal:           goal,
		BrowserProfile: "stealth",
	}

	resultJSON, _, err := agent.Run(req, func(ev agent.Event) {
		if ev.Purpose != "" {
			s.broadcast.Send(notifier.Message{
				Type: "crawl_progress",
				Data: map[string]string{
					"source_id":  src.ID,
					"source_name": src.Name,
					"step":       ev.Purpose,
					"status":     "running",
				},
			})
		}
	})

	if err != nil {
		log.Printf("scheduler: crawl error for %s: %v", src.ID, err)
		s.broadcast.Send(notifier.Message{
			Type: "crawl_done",
			Data: map[string]interface{}{
				"source_id": src.ID, "source_name": src.Name,
				"status": "error", "error": err.Error(),
			},
		})
		return
	}

	jobs, err := extractor.FromRaw(resultJSON, src.ID)
	if err != nil {
		log.Printf("scheduler: extract error for %s: %v — raw: %s", src.ID, err, string(resultJSON))
		return
	}

	log.Printf("scheduler: extracted %d jobs from %s", len(jobs), src.ID)

	// Score against profile if threshold set
	var scores map[string]int
	if src.RelevanceThreshold > 0 && len(jobs) > 0 {
		results, err := matcher.ScoreBatch(s.ctx, jobs, profile)
		if err != nil {
			log.Printf("matcher: score error: %v", err)
		} else {
			scores = make(map[string]int)
			for _, r := range results {
				scores[r.JobID] = r.Score
			}
		}
	}

	newCount, updatedCount := 0, 0
	for _, j := range jobs {
		// Apply relevance filter
		if scores != nil {
			score := scores[j.ID]
			j.RelevanceScore = score
			if score < src.RelevanceThreshold {
				continue
			}
		}

		result, err := s.db.UpsertJob(j)
		if err != nil {
			log.Printf("store upsert: %v", err)
			continue
		}

		switch result {
		case store.UpsertNew:
			newCount++
			s.broadcast.Send(notifier.Message{Type: "new_job", Data: j})
		case store.UpsertUpdated:
			updatedCount++
			s.broadcast.Send(notifier.Message{Type: "updated_job", Data: j})
		}
	}

	s.broadcast.Send(notifier.Message{
		Type: "crawl_done",
		Data: map[string]interface{}{
			"source_id":   src.ID,
			"source_name": src.Name,
			"status":      "done",
			"new":         newCount,
			"updated":     updatedCount,
			"total":       len(jobs),
		},
	})
	log.Printf("scheduler: %s done — %d new, %d updated", src.ID, newCount, updatedCount)
}

// TriggerCrawl manually fires a crawl for a source ID
func (s *Scheduler) TriggerCrawl(sourceID string) error {
	src, err := s.db.GetSource(sourceID)
	if err != nil {
		return fmt.Errorf("source %s not found", sourceID)
	}
	go s.crawl(src)
	return nil
}

// BuildGoalForSource fills role/location into a source goal template
func BuildGoalForSource(src portals.Source, profile portals.UserProfile) string {
	goal := strings.ReplaceAll(src.Goal, "{role}", profile.TargetRole)
	goal = strings.ReplaceAll(goal, "{location}", profile.TargetLocation)
	return goal
}

// ParseResultJSON is exposed for testing
func ParseResultJSON(raw json.RawMessage, sourceID string) ([]portals.Job, error) {
	return extractor.FromRaw(raw, sourceID)
}
