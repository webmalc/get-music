package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type manager struct {
	repo   *repo
	config *config
}

func (m *manager) runJob(url string, dirname string, isPlaylist bool) *Job {
	m.repo.deleteCompletedJobs()

	runningJob := m.repo.getJob(url)
	if runningJob != nil {
		return runningJob
	}

	job := &Job{
		URL:       url,
		Status:    "pending",
		StartedAt: time.Now(),
	}

	m.repo.addJob(job)
	dirname = strings.ReplaceAll(dirname, "/", "")
	dirname = strings.ReplaceAll(dirname, ".", "")
	output := filepath.Join(m.config.outputPath, dirname)
	args := []string{url, "--output", output}
	playlistName := fmt.Sprintf("%s.m3u", dirname)
	if isPlaylist {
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

	if isPlaylist {
		os.Rename( //nolint:errcheck,gosec // not needed
			filepath.Join(cmd.Dir, playlistName), filepath.Join(output, playlistName),
		)
	}
	return job
}

func newManager(repo *repo, config *config) *manager {
	return &manager{repo: repo, config: config}
}
