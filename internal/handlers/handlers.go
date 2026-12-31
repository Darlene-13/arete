package handlers

import (
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/config"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/pinterest"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/templates"
)

type Handlers struct {
	secure    bool
	log       *slog.Logger
	Owner     *models.OwnerModel
	entities  *models.EntityModel
	journal   *models.JournalModel
	notes     *models.NoteModel
	goals     *models.GoalModel
	chronicle *models.ChronicleModel
	library   *models.LibraryModel
	learning  *models.LearningModel
	global    *models.GlobalModel
	gym       *models.GymModel
	focus     *models.FocusModel
	work      *models.WorkModel
	vision    *models.VisionModel
	export    *models.ExportModel
}

func New(cfg config.Config, log *slog.Logger, store *postgres.Store) *Handlers {
	return &Handlers{secure: !cfg.Development, log: log,
		Owner: models.NewOwnerModel(store), entities: models.NewEntityModel(store), journal: models.NewJournalModel(store),
		notes: models.NewNoteModel(store), goals: models.NewGoalModel(store), chronicle: models.NewChronicleModel(store),
		library: models.NewLibraryModel(store), learning: models.NewLearningModel(store), global: models.NewGlobalModel(store), gym: models.NewGymModel(store), focus: models.NewFocusModel(store), work: models.NewWorkModel(store), vision: models.NewVisionModel(store, pinterest.New(http.DefaultTransport)), export: models.NewExportModel(store)}
}

func (h *Handlers) PanicHandler(c *gin.Context) {
	h.page(c, http.StatusInternalServerError, templates.Error(500, "Something went wrong on our side. Nothing you had already saved is affected."))
}

func (h *Handlers) MethodNotAllowedHandler(c *gin.Context) {
	h.page(c, http.StatusMethodNotAllowed, templates.Error(405, "That action isn't available here."))
}

func (h *Handlers) PingHandler(c *gin.Context) { c.String(http.StatusOK, "ok") }

func (h *Handlers) PublicHandler(files fs.FS) gin.HandlerFunc {
	server := http.FileServerFS(files)
	return func(c *gin.Context) {
		name := strings.TrimPrefix(c.Request.URL.Path, "/")
		info, err := fs.Stat(files, name)
		if name == "" || !fs.ValidPath(name) || err != nil || info.IsDir() || (c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead) {
			h.page(c, http.StatusNotFound, templates.Error(404, "There's nothing at this address."))
			return
		}
		cache := "no-cache"
		if c.Query("v") != "" || strings.HasPrefix(name, "static/fonts/") {
			cache = "public, max-age=31536000, immutable"
		}
		c.Header("Cache-Control", cache)
		c.Status(http.StatusOK)
		server.ServeHTTP(c.Writer, c.Request)
	}
}
