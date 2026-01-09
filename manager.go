package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"time"
)

type manager struct {
	repo   *repo
	config *config
}

func (m *manager) getJobs() []*Job {
	return m.repo.getJobs()
}

func (m *manager) _getOutputPath(request *JobRequest) string {
	output := m.config.outputPath
	if request.IsColletionsDir {
		output = filepath.Join(output, m.config.collectionsPath)
	}
	output = filepath.Join(output, request.Dirname)

	return output
}

func (m *manager) _generatePlaylist(request *JobRequest, workingDir string) {
	if !request.IsPlaylist {
		return
	}
	cmd := exec.Command( //nolint:noctx,gosec // internal tool
		"sh", "-c", fmt.Sprintf(
			`find . -type f -iname "*.mp3" -printf "%%P\n" > "%s.m3u"`, request.Dirname,
		),
	)
	cmd.Dir = workingDir
	cmd.Run() //nolint:errcheck,gosec // internal tool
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
	output := m._getOutputPath(request)
	args := []string{request.URL, "--output", output}

	cmd := exec.Command( //nolint:gosec,noctx // internal tool // internal tool
		m.config.spotdlPath, args...,
	)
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
	m._generatePlaylist(request, output)

	return job
}

func newManager(repo *repo, config *config) *manager {
	return &manager{repo: repo, config: config}
}
