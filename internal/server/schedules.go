package server

import (
	"net/http"

	"urca/internal/schedule"
)

// maxSchedule leaves room for a long message, which JSON can make longer.
const maxSchedule = 64 << 10

// Schedules is where the owner writes down what runs when.
type Schedules interface {
	List() ([]schedule.Schedule, error)
	Add(schedule.Plan) (schedule.Schedule, error)
	Edit(id string, plan schedule.Plan) error
	Pause(id string, paused bool) error
	Request(id string) error
	Remove(id string) error
}

func (s *server) listSchedules(w http.ResponseWriter, r *http.Request) {
	all, err := s.catalog.Schedules.List()
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, all)
}

func (s *server) addSchedule(w http.ResponseWriter, r *http.Request) {
	var plan schedule.Plan
	if !readJSONUpTo(w, r, &plan, maxSchedule) {
		return
	}
	added, err := s.catalog.Schedules.Add(plan)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, added)
}

func (s *server) editSchedule(w http.ResponseWriter, r *http.Request) {
	var plan schedule.Plan
	if !readJSONUpTo(w, r, &plan, maxSchedule) {
		return
	}
	done(w, r, s.catalog.Schedules.Edit(r.PathValue("id"), plan))
}

func (s *server) removeSchedule(w http.ResponseWriter, r *http.Request) {
	done(w, r, s.catalog.Schedules.Remove(r.PathValue("id")))
}

// changeSchedule runs, pauses or resumes a schedule.
func (s *server) changeSchedule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch r.PathValue("step") {
	case "run":
		done(w, r, s.catalog.Schedules.Request(id))
	case "pause":
		done(w, r, s.catalog.Schedules.Pause(id, true))
	case "resume":
		done(w, r, s.catalog.Schedules.Pause(id, false))
	default:
		http.NotFound(w, r)
	}
}

// done answers a request that has nothing to return.
func done(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
