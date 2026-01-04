package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type handlers struct {
	config  *config
	manager *manager
}

func (h *handlers) index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.tmpl", gin.H{
		"jobs": h.manager.repo.getJobs(),
	})
}

func (h *handlers) download(c *gin.Context) {
	url := strings.TrimSpace(c.PostForm("url"))
	dirname := strings.TrimSpace(c.PostForm("dirname"))
	playlist := c.PostForm("playlist")
	if url != "" && dirname != "" {
		go h.manager.runJob(url, dirname, playlist == "ok")
	}
	c.Redirect(http.StatusFound, "/")
}

func newHandlers(config *config, manager *manager) *handlers {
	return &handlers{config: config, manager: manager}
}
