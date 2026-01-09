package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type handlers struct {
	config  *config
	manager *manager
}

func (h *handlers) index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.tmpl", gin.H{
		"jobs": h.manager.getJobs(),
	})
}

func (h *handlers) download(c *gin.Context) {
	request := &JobRequest{
		URL:        c.PostForm("url"),
		Dirname:    c.PostForm("dirname"),
		IsPlaylist: c.PostForm("playlist") == "ok",
	}
	request.IsColletionsDir = request.IsPlaylist
	request.clean()
	if request.validate() {
		go h.manager.runJob(request)
	}
	c.Redirect(http.StatusFound, "/")
}

func newHandlers(config *config, manager *manager) *handlers {
	return &handlers{config: config, manager: manager}
}
