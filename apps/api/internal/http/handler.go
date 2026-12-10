package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tumit/newsstand/apps/api/internal/api"
)

// DBPinger checks whether PostgreSQL is reachable.
type DBPinger interface {
	PingDB(ctx context.Context) (int32, error)
}

// Handler implements the OpenAPI-generated ServerInterface.
type Handler struct {
	db  DBPinger
	now func() time.Time
}

// NewHandler constructs a Handler with its required dependencies.
func NewHandler(db DBPinger) *Handler {
	return &Handler{
		db:  db,
		now: func() time.Time { return time.Now().UTC() },
	}
}

// NewRouter builds the Gin engine and registers OpenAPI routes.
func NewRouter(handler api.ServerInterface) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	api.RegisterHandlers(r, handler)
	return r
}

// GetHealthz returns API and database status (GET /api/v1/healthz).
func (h *Handler) GetHealthz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if h.db == nil {
		c.JSON(http.StatusServiceUnavailable, api.HealthResponse{
			Status:    api.Degraded,
			Service:   "newsstand-api",
			Database:  api.Down,
			Timestamp: h.now(),
		})
		return
	}

	if _, err := h.db.PingDB(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, api.HealthResponse{
			Status:    api.Degraded,
			Service:   "newsstand-api",
			Database:  api.Down,
			Timestamp: h.now(),
		})
		return
	}

	c.JSON(http.StatusOK, api.HealthResponse{
		Status:    api.Ok,
		Service:   "newsstand-api",
		Database:  api.Up,
		Timestamp: h.now(),
	})
}
