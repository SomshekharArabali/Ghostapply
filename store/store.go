package store

import (
	"encoding/json"
	"fmt"
	"time"

	"ghostapply/portals"

	bolt "go.etcd.io/bbolt"
)

var (
	bucketSources      = []byte("sources")
	bucketJobs         = []byte("jobs")
	bucketApplications = []byte("applications")
	bucketAnalyses     = []byte("analyses")
	bucketProfile      = []byte("profile")
	bucketJobHashes    = []byte("job_hashes") // id -> content_hash for dedup
)

type DB struct {
	bolt *bolt.DB
}

func Open(path string) (*DB, error) {
	b, err := bolt.Open(path, 0600, &bolt.Options{Timeout: 2 * time.Second})
	if err != nil {
		return nil, err
	}
	err = b.Update(func(tx *bolt.Tx) error {
		for _, bucket := range [][]byte{
			bucketSources, bucketJobs, bucketApplications,
			bucketAnalyses, bucketProfile, bucketJobHashes,
		} {
			if _, err := tx.CreateBucketIfNotExists(bucket); err != nil {
				return err
			}
		}
		return nil
	})
	return &DB{bolt: b}, err
}

func (db *DB) Close() error { return db.bolt.Close() }

// ---- Profile ----

func (db *DB) SaveProfile(p portals.UserProfile) error {
	return db.put(bucketProfile, []byte("current"), p)
}

func (db *DB) GetProfile() (portals.UserProfile, error) {
	var p portals.UserProfile
	err := db.get(bucketProfile, []byte("current"), &p)
	return p, err
}

// ---- Sources ----

func (db *DB) SaveSource(s portals.Source) error {
	return db.put(bucketSources, []byte(s.ID), s)
}

func (db *DB) GetSource(id string) (portals.Source, error) {
	var s portals.Source
	err := db.get(bucketSources, []byte(id), &s)
	return s, err
}

func (db *DB) ListSources() ([]portals.Source, error) {
	return list[portals.Source](db, bucketSources)
}

func (db *DB) DeleteSource(id string) error {
	return db.bolt.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bucketSources).Delete([]byte(id))
	})
}

// ---- Jobs (with deduplication) ----

type UpsertResult string

const (
	UpsertNew     UpsertResult = "new"
	UpsertUpdated UpsertResult = "updated"
	UpsertNoOp    UpsertResult = "noop"
)

func (db *DB) UpsertJob(j portals.Job) (UpsertResult, error) {
	var result UpsertResult
	err := db.bolt.Update(func(tx *bolt.Tx) error {
		hashes := tx.Bucket(bucketJobHashes)
		jobs := tx.Bucket(bucketJobs)

		existingHash := hashes.Get([]byte(j.ID))
		if existingHash == nil {
			// Brand new job
			j.Status = "new"
			j.Version = 1
			result = UpsertNew
		} else if string(existingHash) == j.ContentHash {
			// Unchanged
			result = UpsertNoOp
			return nil
		} else {
			// Updated
			var existing portals.Job
			if data := jobs.Get([]byte(j.ID)); data != nil {
				json.Unmarshal(data, &existing)
				j.Version = existing.Version + 1
			}
			j.Status = "updated"
			result = UpsertUpdated
		}

		if err := hashes.Put([]byte(j.ID), []byte(j.ContentHash)); err != nil {
			return err
		}
		data, _ := json.Marshal(j)
		return jobs.Put([]byte(j.ID), data)
	})
	return result, err
}

func (db *DB) GetJob(id string) (portals.Job, error) {
	var j portals.Job
	err := db.get(bucketJobs, []byte(id), &j)
	return j, err
}

func (db *DB) UpdateJobStatus(id, status string) error {
	return db.bolt.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketJobs)
		data := b.Get([]byte(id))
		if data == nil {
			return fmt.Errorf("job %s not found", id)
		}
		var j portals.Job
		json.Unmarshal(data, &j)
		j.Status = status
		j.LastUpdated = time.Now().UTC()
		updated, _ := json.Marshal(j)
		return b.Put([]byte(id), updated)
	})
}

func (db *DB) ListJobs() ([]portals.Job, error) {
	return list[portals.Job](db, bucketJobs)
}

func (db *DB) ListJobsBySource(sourceID string) ([]portals.Job, error) {
	all, err := db.ListJobs()
	if err != nil {
		return nil, err
	}
	var filtered []portals.Job
	for _, j := range all {
		if j.SourceID == sourceID {
			filtered = append(filtered, j)
		}
	}
	return filtered, nil
}

// ---- Applications ----

func (db *DB) SaveApplication(a portals.Application) error {
	return db.put(bucketApplications, []byte(a.JobID), a)
}

func (db *DB) GetApplication(jobID string) (portals.Application, error) {
	var a portals.Application
	err := db.get(bucketApplications, []byte(jobID), &a)
	return a, err
}

func (db *DB) ListApplications() ([]portals.Application, error) {
	return list[portals.Application](db, bucketApplications)
}

// ---- Analyses ----

func (db *DB) SaveAnalysis(a portals.Analysis) error {
	return db.put(bucketAnalyses, []byte(a.JobID), a)
}

func (db *DB) GetAnalysis(jobID string) (portals.Analysis, error) {
	var a portals.Analysis
	err := db.get(bucketAnalyses, []byte(jobID), &a)
	return a, err
}

// ---- helpers ----

func (db *DB) put(bucket, key []byte, v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return db.bolt.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bucket).Put(key, data)
	})
}

func (db *DB) get(bucket, key []byte, v interface{}) error {
	return db.bolt.View(func(tx *bolt.Tx) error {
		data := tx.Bucket(bucket).Get(key)
		if data == nil {
			return fmt.Errorf("not found")
		}
		return json.Unmarshal(data, v)
	})
}

func list[T any](db *DB, bucket []byte) ([]T, error) {
	var results []T
	err := db.bolt.View(func(tx *bolt.Tx) error {
		return tx.Bucket(bucket).ForEach(func(k, v []byte) error {
			var item T
			if err := json.Unmarshal(v, &item); err == nil {
				results = append(results, item)
			}
			return nil
		})
	})
	return results, err
}
