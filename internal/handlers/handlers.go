package handlers

import (
	"github.com/opticoder/ctx-log/go/ctx_log"

	"sentinel-archive-api/internal/controllers"
)

var logging = ctx_log.GetLogger(nil)

type Handlers struct {
	controllers *controllers.Controllers
}

func NewHandlers(controllers *controllers.Controllers) *Handlers {
	return &Handlers{
		controllers: controllers,
	}
}
