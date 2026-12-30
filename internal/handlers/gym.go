package handlers

import (
	"context"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) GymHandler(c *gin.Context) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.GymData{Today: u.Today()}
	err := all(
		func() (err error) { d.Open, err = h.gym.OpenWorkout(ctx, u.ID); return err },
		func() (err error) { d.Routines, err = h.gym.Routines(ctx, u.ID); return err },
		func() (err error) { d.Summary, err = h.gym.Summary(ctx, u, 12); return err },
		func() (err error) { d.Recent, _, err = h.gym.Workouts(ctx, u.ID, 0); return err },
	)
	if err != nil {
		return err
	}
	return h.show(c, "Gym", "gym", templates.Gym(d))
}

func (h *Handlers) GymHistoryHandler(c *gin.Context) error {
	page := pageNumber(c)
	list, more, err := h.gym.Workouts(c.Request.Context(), middleware.Owner(c).ID, page)
	if err != nil {
		return err
	}
	return h.show(c, "Workouts", "gym", templates.GymHistory(list, page, more))
}

func workoutPath(c *gin.Context, id uuid.UUID) string {
	path := "/gym/workouts/" + id.String()
	if c.PostForm("edit") == "1" {
		path += "?edit=1"
	}
	return path
}

func (h *Handlers) WorkoutStartHandler(c *gin.Context) error {
	f := newForm(c)
	routine := f.id("routine_id")
	if err := f.bad.Err(); err != nil {
		return err
	}
	id, err := h.gym.StartWorkout(c.Request.Context(), middleware.Owner(c), routine)
	if err != nil {
		return err
	}
	return h.goTo(c, "/gym/workouts/"+id.String(), "")
}

func (h *Handlers) WorkoutHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.WorkoutData{Today: u.Today(), User: u}
	err = all(
		func() (err error) { d.Workout, err = h.gym.Workout(ctx, u.ID, id); return err },
		func() (err error) { d.Exercises, err = h.gym.Exercises(ctx, u.ID); return err },
	)
	if err != nil {
		return err
	}
	d.Edit = d.Workout.FinishedAt == nil || c.Query("edit") == "1"
	return h.show(c, d.Workout.Name, "gym", templates.WorkoutPage(d))
}

func (h *Handlers) WorkoutUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := models.WorkoutInput{Name: f.text("name"), Notes: f.text("notes"), Day: f.mustDay("day"), Minutes: f.number("minutes")}
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := h.gym.UpdateWorkout(c.Request.Context(), middleware.Owner(c), id, in); err != nil {
		return err
	}
	return h.goTo(c, "/gym/workouts/"+id.String(), "Workout saved.")
}

func (h *Handlers) WorkoutFinishHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.gym.FinishWorkout(c.Request.Context(), middleware.Owner(c).ID, id); err != nil {
		return err
	}
	return h.goTo(c, "/gym/workouts/"+id.String(), "Workout finished.")
}

func (h *Handlers) WorkoutDeleteHandler(c *gin.Context) error {
	return h.gymAct(c, "/gym", "Workout deleted.", h.gym.DeleteWorkout)
}

func (h *Handlers) gymAct(c *gin.Context, to, notice string, fn func(ctx context.Context, userID, id uuid.UUID) error) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := fn(c.Request.Context(), middleware.Owner(c).ID, id); err != nil {
		return err
	}
	return h.goTo(c, to, notice)
}

func (h *Handlers) picked(c *gin.Context) (uuid.UUID, error) {
	f := newForm(c)
	id := f.id("exercise_id")
	if id == nil {
		f.bad.Add(true, "exercise_id", "Choose an exercise.")
		return uuid.UUID{}, f.bad
	}
	return *id, nil
}

func (h *Handlers) WorkoutExerciseAddHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	exercise, err := h.picked(c)
	if err != nil {
		return err
	}
	if err := h.gym.AddToWorkout(c.Request.Context(), middleware.Owner(c).ID, id, exercise); err != nil {
		return err
	}
	return h.goTo(c, workoutPath(c, id)+"#add", "")
}

func (h *Handlers) SetAddHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := models.SetInput{Kind: f.text("kind"), Grams: f.scaled("weight", 1000), Reps: f.number("reps"), Metres: f.scaled("distance", 1000)}
	minutes, seconds := f.number("minutes"), f.number("seconds")
	if minutes != nil || seconds != nil {
		total := int64(0)
		if minutes != nil {
			total += int64(*minutes) * 60
		}
		if seconds != nil {
			total += int64(*seconds)
		}
		f.bad.Add((minutes != nil && *minutes < 0) || (seconds != nil && *seconds < 0) || total > 86400, "time", "Enter a time under 24 hours.")
		if t := int32(min(max(total, 0), 86401)); t > 0 {
			in.Seconds = &t
		}
	}
	if err := f.bad.Err(); err != nil {
		return err
	}
	workout, err := h.gym.AddSet(c.Request.Context(), middleware.Owner(c).ID, id, in)
	if err != nil {
		return err
	}
	return h.goTo(c, workoutPath(c, workout)+"#x-"+id.String(), "")
}

func (h *Handlers) SetDeleteHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	workout, err := h.gym.DeleteSet(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	to := workoutPath(c, workout)
	if x, err := uuid.Parse(c.PostForm("at")); err == nil {
		to += "#x-" + x.String()
	}
	return h.goTo(c, to, "")
}

func (h *Handlers) WorkoutExerciseDeleteHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	workout, err := h.gym.RemoveFromWorkout(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	return h.goTo(c, workoutPath(c, workout), "")
}

func (h *Handlers) RoutineListHandler(c *gin.Context) error {
	list, err := h.gym.Routines(c.Request.Context(), middleware.Owner(c).ID)
	if err != nil {
		return err
	}
	return h.show(c, "Routines", "gym", templates.RoutineList(list))
}

func (h *Handlers) RoutineAddHandler(c *gin.Context) error {
	id, err := h.gym.AddRoutine(c.Request.Context(), middleware.Owner(c).ID, c.PostForm("name"))
	if err != nil {
		return err
	}
	return h.goTo(c, "/gym/routines/"+id.String(), "")
}

func (h *Handlers) RoutineHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	r, err := h.gym.Routine(ctx, u.ID, id)
	if err != nil {
		return err
	}
	exercises, err := h.gym.Exercises(ctx, u.ID)
	if err != nil {
		return err
	}
	return h.show(c, r.Name, "gym", templates.RoutinePage(r, exercises))
}

func (h *Handlers) RoutineRenameHandler(c *gin.Context) error {
	return h.gymAct(c, "/gym/routines/"+c.Param("id"), "Routine renamed.", func(ctx context.Context, userID, id uuid.UUID) error {
		return h.gym.RenameRoutine(ctx, userID, id, c.PostForm("name"))
	})
}

func (h *Handlers) RoutineDeleteHandler(c *gin.Context) error {
	return h.gymAct(c, "/gym/routines", "Routine deleted. Workouts you did with it are kept.", h.gym.DeleteRoutine)
}

func (h *Handlers) RoutineExerciseAddHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	exercise, err := h.picked(c)
	if err != nil {
		return err
	}
	f := newForm(c)
	sets := f.integer("sets")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := h.gym.AddToRoutine(c.Request.Context(), middleware.Owner(c).ID, id, exercise, sets, f.text("target")); err != nil {
		return err
	}
	return h.goTo(c, "/gym/routines/"+id.String(), "")
}

func (h *Handlers) RoutineExerciseUpdateHandler(c *gin.Context) error {
	f := newForm(c)
	sets := f.integer("sets")
	if err := f.bad.Err(); err != nil {
		return err
	}
	return h.onOwner(c, "/gym/routines/", func(id uuid.UUID) (uuid.UUID, error) {
		return h.gym.UpdateInRoutine(c.Request.Context(), middleware.Owner(c).ID, id, sets, f.text("target"))
	})
}

func (h *Handlers) RoutineExerciseUpHandler(c *gin.Context) error {
	return h.onOwner(c, "/gym/routines/", func(id uuid.UUID) (uuid.UUID, error) {
		return h.gym.RaiseInRoutine(c.Request.Context(), middleware.Owner(c).ID, id)
	})
}

func (h *Handlers) RoutineExerciseDeleteHandler(c *gin.Context) error {
	return h.onOwner(c, "/gym/routines/", func(id uuid.UUID) (uuid.UUID, error) {
		return h.gym.RemoveFromRoutine(c.Request.Context(), middleware.Owner(c).ID, id)
	})
}

func (h *Handlers) ExerciseListHandler(c *gin.Context) error {
	list, err := h.gym.Exercises(c.Request.Context(), middleware.Owner(c).ID)
	if err != nil {
		return err
	}
	return h.show(c, "Exercises", "gym", templates.ExerciseList(list, middleware.Owner(c).Today()))
}

func (h *Handlers) ExerciseNewHandler(c *gin.Context) error {
	return h.show(c, "New exercise", "gym", templates.ExerciseEditor(templates.ExerciseForm{Action: "/gym/exercises", Cancel: "/gym/exercises",
		In: models.ExerciseInput{Measure: models.MeasureWeightReps, Muscle: "chest"}}))
}

func exerciseInput(f *form) models.ExerciseInput {
	return models.ExerciseInput{Name: f.text("name"), Measure: f.text("measure"), Muscle: f.text("muscle"), Equipment: f.text("equipment"), Notes: f.text("notes")}
}

func (h *Handlers) exerciseRetry(c *gin.Context, err error, title string, d templates.ExerciseForm) error {
	var version int32
	status, alert, invalid := h.retry(c, err, uuid.UUID{}, &version)
	if status == 0 {
		return err
	}
	d.Alert, d.Errors = alert, invalid
	return h.showStatus(c, status, title, "gym", templates.ExerciseEditor(d))
}

func (h *Handlers) ExerciseCreateHandler(c *gin.Context) error {
	in := exerciseInput(newForm(c))
	id, err := h.gym.AddExercise(c.Request.Context(), middleware.Owner(c).ID, in)
	if err != nil {
		return h.exerciseRetry(c, err, "New exercise", templates.ExerciseForm{Action: "/gym/exercises", Cancel: "/gym/exercises", In: in})
	}
	return h.goTo(c, "/gym/exercises/"+id.String(), "Exercise added.")
}

func (h *Handlers) ExerciseHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	x, err := h.gym.Exercise(ctx, u.ID, id)
	if err != nil {
		return err
	}
	p, err := h.gym.Progress(ctx, u.ID, id)
	if err != nil {
		return err
	}
	return h.show(c, x.Name, "gym", templates.ExercisePage(x, p))
}

func (h *Handlers) ExerciseEditHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	x, err := h.gym.Exercise(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	path := "/gym/exercises/" + id.String()
	return h.show(c, "Edit exercise", "gym", templates.ExerciseEditor(templates.ExerciseForm{Action: path, Cancel: path,
		In: models.ExerciseInput{Name: x.Name, Measure: x.Measure, Muscle: x.Muscle, Equipment: x.Equipment, Notes: x.Notes}}))
}

func (h *Handlers) ExerciseUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	in, path := exerciseInput(newForm(c)), "/gym/exercises/"+id.String()
	if err := h.gym.UpdateExercise(c.Request.Context(), middleware.Owner(c).ID, id, in); err != nil {
		return h.exerciseRetry(c, err, "Edit exercise", templates.ExerciseForm{Action: path, Cancel: path, In: in})
	}
	return h.goTo(c, path, "Exercise saved.")
}

func (h *Handlers) ExerciseArchiveHandler(c *gin.Context) error {
	return h.gymAct(c, "/gym/exercises/"+c.Param("id"), "", func(ctx context.Context, userID, id uuid.UUID) error {
		return h.gym.ArchiveExercise(ctx, userID, id, c.PostForm("archived") == "1")
	})
}

func (h *Handlers) BodyWeightHandler(c *gin.Context) error {
	u := middleware.Owner(c)
	list, err := h.gym.BodyWeights(c.Request.Context(), u.ID)
	if err != nil {
		return err
	}
	return h.show(c, "Body weight", "gym", templates.BodyWeights(list, u.Today()))
}

func (h *Handlers) BodyWeightSaveHandler(c *gin.Context) error {
	f := newForm(c)
	day, grams := f.mustDay("day"), f.scaled("weight", 1000)
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := h.gym.SaveBodyWeight(c.Request.Context(), middleware.Owner(c), day, grams); err != nil {
		return err
	}
	return h.goTo(c, "/gym/weight", "")
}

func (h *Handlers) BodyWeightDeleteHandler(c *gin.Context) error {
	day, err := civil.Parse(c.Param("day"))
	if err != nil {
		return fault.ErrNotFound
	}
	if err := h.gym.DeleteBodyWeight(c.Request.Context(), middleware.Owner(c).ID, day); err != nil {
		return err
	}
	return h.goTo(c, "/gym/weight", "")
}
