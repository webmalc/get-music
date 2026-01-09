package main

import (
	"strings"
	"time"
)

type Job struct {
	URL        string    `json:"url"`
	Status     string    `json:"status"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	Error      string    `json:"error"`
	Output     string    `json:"output"`
}

type JobRequest struct {
	URL             string `json:"url"`
	Dirname         string `json:"dirname"`
	IsPlaylist      bool   `json:"is_playlist"`
	IsColletionsDir bool   `json:"is_collections_dir"`
}

func (r *JobRequest) clean() {
	r.URL = strings.TrimSpace(r.URL)
	r.Dirname = strings.TrimSpace(r.Dirname)
	r.Dirname = strings.ReplaceAll(r.Dirname, "/", "")
	r.Dirname = strings.ReplaceAll(r.Dirname, ".", "")
}

func (r *JobRequest) validate() bool {
	return r.URL != "" && r.Dirname != ""
}
