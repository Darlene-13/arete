package router

import (
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/config"
	"github.com/Darlene-13/arete/internal/handlers"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/postgres"
)

func New(cfg config.Config, log *slog.Logger, store *postgres.Store, public fs.FS) http.Handler {
	h := handlers.New(cfg, log, store)

	gin.SetMode(gin.ReleaseMode)
	app := gin.New()
	app.HandleMethodNotAllowed = true
	app.Use(middleware.Observe(log, h.PanicHandler), middleware.SecurityHeaders(cfg.Development))
	app.NoRoute(h.PublicHandler(public))
	app.NoMethod(h.MethodNotAllowedHandler)
	app.GET("/healthz", h.PingHandler)

	Begin(app.Group("/", middleware.LoadOwner(h.Owner, h.Fail)), h)

	return middleware.SameOrigin(middleware.LimitBody(app))
}

func Begin(r *gin.RouterGroup, h *handlers.Handlers) {
	r.GET("/", h.Handle(h.LandingHandler))
	r.GET("/command-centre", h.Handle(h.HomeHandler))

	journal := r.Group("/journal")
	{
		journal.GET("", h.Handle(h.JournalListHandler))
		journal.GET("/new", h.Handle(h.JournalNewHandler))
		journal.GET("/export", h.Handle(h.JournalExportHandler))
		journal.GET("/:id", h.Handle(h.JournalReadHandler))
		journal.GET("/:id/edit", h.Handle(h.JournalEditHandler))
		journal.POST("/:id", h.Handle(h.JournalSaveHandler))
		journal.GET("/:id/markdown", h.Handle(h.JournalMarkdownHandler))
		journal.GET("/:id/history", h.Handle(h.JournalHistoryHandler))
		journal.GET("/:id/history/:revision", h.Handle(h.JournalRevisionHandler))
		journal.POST("/:id/history/:revision", h.Handle(h.JournalRestoreHandler))
	}

	stoic := r.Group("/stoic")
	{
		stoic.GET("", h.Handle(h.StoicHandler))
		stoic.GET("/day/:day", h.Handle(h.StoicDayHandler))
	}

	thinking := r.Group("/thinking")
	{
		thinking.GET("", h.Handle(h.NoteListHandler))
		thinking.GET("/new", h.Handle(h.NoteNewHandler))
		thinking.POST("", h.Handle(h.NoteCreateHandler))
		thinking.GET("/:id", h.Handle(h.NoteReadHandler))
		thinking.GET("/:id/edit", h.Handle(h.NoteEditHandler))
		thinking.POST("/:id", h.Handle(h.NoteUpdateHandler))
	}

	vision := r.Group("/vision")
	{
		vision.GET("", h.Handle(h.VisionHandler))
		vision.POST("", h.Handle(h.VisionAddHandler))
		vision.GET("/pictures", h.Handle(h.VisionPicturesHandler))
		vision.GET("/:id/image", h.Handle(h.VisionImageHandler))
		vision.POST("/pins", h.Handle(h.VisionPinHandler))
		vision.POST("/ready", h.Handle(h.VisionReadyHandler))
		vision.POST("/lettering", h.Handle(h.VisionLetteringHandler))
		vision.GET("/month", h.Handle(h.VisionMonthHandler))
		vision.POST("/month", h.Handle(h.VisionMonthSaveHandler))
		vision.POST("/:id", h.Handle(h.VisionWriteHandler))
		vision.POST("/:id/move", h.Handle(h.VisionMoveHandler))
		vision.POST("/:id/delete", h.Handle(h.VisionDeleteHandler))
	}

	r.POST("/capture", h.Handle(h.CaptureHandler))

	goals := r.Group("/goals")
	{
		goals.GET("", h.Handle(h.GoalListHandler))
		goals.GET("/new", h.Handle(h.GoalNewHandler))
		goals.POST("", h.Handle(h.GoalCreateHandler))
		goals.GET("/:id", h.Handle(h.GoalReadHandler))
		goals.GET("/:id/edit", h.Handle(h.GoalEditHandler))
		goals.POST("/:id", h.Handle(h.GoalUpdateHandler))
		goals.POST("/:id/milestones", h.Handle(h.MilestoneAddHandler))
	}

	milestones := r.Group("/milestones")
	{
		milestones.POST("/:id/toggle", h.Handle(h.MilestoneToggleHandler))
		milestones.POST("/:id/delete", h.Handle(h.MilestoneDeleteHandler))
	}

	tasks := r.Group("/tasks")
	{
		tasks.GET("", h.Handle(h.TaskListHandler))
		tasks.POST("", h.Handle(h.TaskAddHandler))
		tasks.POST("/overdue", h.Handle(h.TaskOverdueHandler))
		tasks.GET("/categories", h.Handle(h.TaskCategoriesHandler))
		tasks.POST("/categories", h.Handle(h.TaskCategoryAddHandler))
		tasks.POST("/categories/:id", h.Handle(h.TaskCategoryUpdateHandler))
		tasks.POST("/categories/:id/delete", h.Handle(h.TaskCategoryDeleteHandler))
		tasks.GET("/:id/edit", h.Handle(h.TaskEditHandler))
		tasks.POST("/:id", h.Handle(h.TaskUpdateHandler))
		tasks.POST("/:id/done", h.Handle(h.TaskDoneHandler))
		tasks.POST("/:id/today", h.Handle(h.TaskTodayHandler))
		tasks.POST("/:id/tomorrow", h.Handle(h.TaskTomorrowHandler))
		tasks.POST("/:id/star", h.Handle(h.TaskStarHandler))
		tasks.POST("/:id/delete", h.Handle(h.TaskDeleteHandler))
	}

	focus := r.Group("/focus")
	{
		focus.GET("", h.Handle(h.FocusHandler))
		focus.GET("/tasks", h.Handle(h.FocusTasksHandler))
		focus.GET("/record", h.Handle(h.FocusRecordHandler))
		focus.POST("/sessions", h.Handle(h.FocusSaveHandler))
		focus.POST("/sessions/:id/delete", h.Handle(h.FocusDeleteHandler))
	}

	work := r.Group("/work")
	{
		work.GET("", h.Handle(h.WorkHandler))
		work.POST("", h.Handle(h.WorkAddHandler))
		work.GET("/week", h.Handle(h.WorkWeekHandler))
		work.GET("/search", h.Handle(h.WorkSearchHandler))
		work.GET("/:id/edit", h.Handle(h.WorkEditHandler))
		work.POST("/:id", h.Handle(h.WorkUpdateHandler))
		work.POST("/:id/done", h.Handle(h.WorkDoneHandler))
		work.POST("/:id/delete", h.Handle(h.WorkDeleteHandler))
	}

	gym := r.Group("/gym")
	{
		gym.GET("", h.Handle(h.GymHandler))
		gym.GET("/history", h.Handle(h.GymHistoryHandler))
		gym.POST("/workouts", h.Handle(h.WorkoutStartHandler))
		gym.GET("/workouts/:id", h.Handle(h.WorkoutHandler))
		gym.POST("/workouts/:id", h.Handle(h.WorkoutUpdateHandler))
		gym.POST("/workouts/:id/finish", h.Handle(h.WorkoutFinishHandler))
		gym.POST("/workouts/:id/delete", h.Handle(h.WorkoutDeleteHandler))
		gym.POST("/workouts/:id/exercises", h.Handle(h.WorkoutExerciseAddHandler))
		gym.POST("/workout-exercises/:id/sets", h.Handle(h.SetAddHandler))
		gym.POST("/workout-exercises/:id/delete", h.Handle(h.WorkoutExerciseDeleteHandler))
		gym.POST("/sets/:id/delete", h.Handle(h.SetDeleteHandler))
		gym.GET("/routines", h.Handle(h.RoutineListHandler))
		gym.POST("/routines", h.Handle(h.RoutineAddHandler))
		gym.GET("/routines/:id", h.Handle(h.RoutineHandler))
		gym.POST("/routines/:id", h.Handle(h.RoutineRenameHandler))
		gym.POST("/routines/:id/delete", h.Handle(h.RoutineDeleteHandler))
		gym.POST("/routines/:id/exercises", h.Handle(h.RoutineExerciseAddHandler))
		gym.POST("/routine-exercises/:id", h.Handle(h.RoutineExerciseUpdateHandler))
		gym.POST("/routine-exercises/:id/up", h.Handle(h.RoutineExerciseUpHandler))
		gym.POST("/routine-exercises/:id/delete", h.Handle(h.RoutineExerciseDeleteHandler))
		gym.GET("/exercises", h.Handle(h.ExerciseListHandler))
		gym.GET("/exercises/new", h.Handle(h.ExerciseNewHandler))
		gym.POST("/exercises", h.Handle(h.ExerciseCreateHandler))
		gym.GET("/exercises/:id", h.Handle(h.ExerciseHandler))
		gym.GET("/exercises/:id/edit", h.Handle(h.ExerciseEditHandler))
		gym.POST("/exercises/:id", h.Handle(h.ExerciseUpdateHandler))
		gym.POST("/exercises/:id/archive", h.Handle(h.ExerciseArchiveHandler))
		gym.GET("/weight", h.Handle(h.BodyWeightHandler))
		gym.POST("/weight", h.Handle(h.BodyWeightSaveHandler))
		gym.POST("/weight/:day/delete", h.Handle(h.BodyWeightDeleteHandler))
	}

	habits := r.Group("/habits")
	{
		habits.GET("", h.Handle(h.HabitListHandler))
		habits.POST("", h.Handle(h.HabitAddHandler))
		habits.POST("/:id", h.Handle(h.HabitRenameHandler))
		habits.POST("/:id/mark", h.Handle(h.HabitMarkHandler))
		habits.POST("/:id/archive", h.Handle(h.HabitArchiveHandler))
		habits.POST("/:id/delete", h.Handle(h.HabitDeleteHandler))
	}

	chronicle := r.Group("/chronicle")
	{
		chronicle.GET("", h.Handle(h.ChronicleMonthHandler))
		chronicle.GET("/year/:year", h.Handle(h.ChronicleYearHandler))
		chronicle.GET("/day/:day", h.Handle(h.ChronicleDayHandler))
		chronicle.POST("/day/:day/ratings", h.Handle(h.ChronicleRateHandler))
		chronicle.GET("/events/new", h.Handle(h.EventNewHandler))
		chronicle.POST("/events", h.Handle(h.EventCreateHandler))
		chronicle.GET("/events/:id", h.Handle(h.EventEditHandler))
		chronicle.POST("/events/:id", h.Handle(h.EventUpdateHandler))
	}

	library := r.Group("/library")
	{
		library.GET("", h.Handle(h.BookListHandler))
		library.GET("/new", h.Handle(h.BookNewHandler))
		library.POST("", h.Handle(h.BookCreateHandler))
		library.GET("/:id", h.Handle(h.BookReadHandler))
		library.GET("/:id/edit", h.Handle(h.BookEditHandler))
		library.POST("/:id", h.Handle(h.BookUpdateHandler))
		library.POST("/:id/sessions", h.Handle(h.BookSessionHandler))
	}

	global := r.Group("/global")
	{
		global.GET("", h.Handle(h.GlobalHandler))
		global.GET("/profile", h.Handle(h.GlobalProfileHandler))
		global.POST("/profile", h.Handle(h.GlobalProfileSaveHandler))
		global.GET("/import", h.Handle(h.GlobalImportFormHandler))
		global.POST("/import", h.Handle(h.GlobalImportHandler))
		global.GET("/:section", h.Handle(h.RecordListHandler))
		global.POST("/:section", h.Handle(h.RecordCreateHandler))
		global.GET("/:section/new", h.Handle(h.RecordNewHandler))
		global.GET("/:section/compare", h.Handle(h.RecordCompareHandler))
		global.GET("/:section/:id", h.Handle(h.RecordReadHandler))
		global.POST("/:section/:id", h.Handle(h.RecordUpdateHandler))
		global.GET("/:section/:id/edit", h.Handle(h.RecordEditHandler))
		global.POST("/:section/:id/status", h.Handle(h.FundingMoveHandler))
	}

	r.POST("/reading-sessions/:id/delete", h.Handle(h.BookSessionDeleteHandler))

	engineering := r.Group("/engineering")
	{
		engineering.GET("", h.Handle(h.EngineeringHandler))
		engineering.GET("/:area", h.Handle(h.EngineeringAreaHandler))
	}

	learning := r.Group("/learning")
	{
		learning.GET("", h.Handle(h.PathListHandler))
		learning.GET("/new", h.Handle(h.PathNewHandler))
		learning.POST("", h.Handle(h.PathCreateHandler))
		learning.GET("/:id", h.Handle(h.PathReadHandler))
		learning.GET("/:id/edit", h.Handle(h.PathEditHandler))
		learning.POST("/:id", h.Handle(h.PathUpdateHandler))
		learning.POST("/:id/topics", h.Handle(h.TopicAddHandler))
		learning.POST("/:id/resources", h.Handle(h.ResourceAddHandler))
	}

	resources := r.Group("/resources")
	{
		resources.POST("/:id/toggle", h.Handle(h.ResourceToggleHandler))
		resources.POST("/:id/delete", h.Handle(h.ResourceDeleteHandler))
	}

	topics := r.Group("/topics")
	{
		topics.GET("/:id", h.Handle(h.TopicReadHandler))
		topics.POST("/:id", h.Handle(h.TopicRenameHandler))
		topics.POST("/:id/levels", h.Handle(h.TopicLevelHandler))
		topics.POST("/:id/sessions", h.Handle(h.TopicStudyHandler))
		topics.POST("/:id/review", h.Handle(h.TopicReviewHandler))
	}

	r.POST("/topic-levels/:id/delete", h.Handle(h.TopicLevelDeleteHandler))
	r.POST("/study-sessions/:id/delete", h.Handle(h.StudyDeleteHandler))

	entities := r.Group("/entities")
	{
		entities.GET("/:id/links", h.Handle(h.LinkSearchHandler))
		entities.POST("/:id/links", h.Handle(h.LinkAddHandler))
		entities.POST("/:id/links/:other/delete", h.Handle(h.LinkDeleteHandler))
		entities.POST("/:id/trash", h.Handle(h.TrashHandler))
		entities.POST("/:id/restore", h.Handle(h.RestoreHandler))
		entities.POST("/:id/destroy", h.Handle(h.DestroyHandler))
	}

	r.GET("/trash", h.Handle(h.TrashListHandler))
	r.GET("/search", h.Handle(h.SearchHandler))

	settings := r.Group("/settings")
	{
		settings.GET("", h.Handle(h.SettingsHandler))
		settings.POST("/profile", h.Handle(h.SettingsProfileHandler))
		settings.GET("/export", h.Handle(h.SettingsExportHandler))
	}
}
