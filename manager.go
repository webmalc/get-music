package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type manager struct {
	repo   *repo
	config *config
}

func (m *manager) runJob(request *JobRequest) *Job {
	m.repo.deleteCompletedJobs()

	runningJob := m.repo.getJob(request.URL)
	if runningJob != nil {
		return runningJob
	}

	job := &Job{
		URL:       request.URL,
		Status:    "pending",
		StartedAt: time.Now(),
	}

	m.repo.addJob(job)
	output := filepath.Join(m.config.outputPath, request.Dirname)
	args := []string{request.URL, "--output", output}
	playlistName := fmt.Sprintf("%s.m3u", request.Dirname)

	if request.IsPlaylist {
		output = filepath.Join(m.config.outputPath, m.config.collectionsPath)
		args = append(args, "--m3u", playlistName)
	}

	cmd := exec.Command( //nolint:gosec,noctx // internal tool // internal tool
		m.config.spotdlPath, args...,
	)
	cmd.Dir = m.config.outputPath
	out, err := cmd.Output()
	job.Output = string(out)
	job.FinishedAt = time.Now()

	if err != nil {
		job.Error = err.Error()
		job.Status = "failed"
		m.repo.updateJob(job)
		return job
	}

	job.Status = "finished"
	m.repo.updateJob(job)

	if request.IsPlaylist {
		os.Rename( //nolint:errcheck,gosec // not needed
			filepath.Join(cmd.Dir, playlistName), filepath.Join(output, playlistName),
		)
	}
	return job
}

func newManager(repo *repo, config *config) *manager {
	return &manager{repo: repo, config: config}
}
