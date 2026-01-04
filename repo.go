package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type repo struct {
	config *config
	db     *redis.Client
	ctx    context.Context
}

func (r *repo) init() {
	r.db = redis.NewClient(&redis.Options{
		Addr: r.config.redisHost,
		DB:   r.config.redisDB,
	})
}

func (r *repo) addJob(job *Job) {
	val, _ := json.Marshal(job)
	r.db.Set(r.ctx, job.URL, val, 0)
}

func (r *repo) deleteJob(id string) {
	r.db.Del(r.ctx, id)
}

func (r *repo) deleteCompletedJobs() {
	for _, job := range r.getJobs() {
		if job.Status == "finished" || job.Status == "failed" {
			r.deleteJob(job.URL)
		}
		if job.Status == "pending" && job.StartedAt.Add(time.Hour).Before(time.Now()) {
			r.deleteJob(job.URL)
		}
	}
}

func (r *repo) updateJob(job *Job) {
	val, _ := json.Marshal(job)
	r.db.Set(r.ctx, job.URL, val, 0)
}

func (r *repo) getJob(id string) *Job {
	job := &Job{}
	val, _ := r.db.Get(r.ctx, id).Result()
	err := json.Unmarshal([]byte(val), &job)
	if err != nil {
		return nil
	}

	if job.URL == "" {
		return nil
	}
	return job
}

func (r *repo) getJobs() []*Job {
	jobs := make([]*Job, 0)
	vals, _ := r.db.Keys(r.ctx, "*").Result()
	for _, val := range vals {
		job := r.getJob(val)
		if job != nil {
			jobs = append(jobs, job)
		}
	}
	return jobs
}

func newRepo(config *config) *repo {
	r := &repo{config: config, ctx: context.Background()}
	r.init()

	return r
}
