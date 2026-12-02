package scheduler

import (
	"errors"
	"fmt"
	"maps"
	"smart-fridge-backend/internal/domain"
	"time"
)

type job struct {
	settings domain.NotificationSchedule
	location *time.Location
	next     time.Time
}

type Scheduler struct {
	jobs map[domain.UserID]job
}

func New() *Scheduler {
	return &Scheduler{jobs: make(map[domain.UserID]job)}
}

func (s *Scheduler) Sync(schedules []domain.NotificationSchedule, now time.Time) error {
	var errs []error

	active := make(map[domain.UserID]struct{}, len(schedules))

	for _, settings := range schedules {
		active[settings.UserID] = struct{}{}

		if existing, ok := s.jobs[settings.UserID]; ok && existing.settings == settings {
			continue
		}

		location, err := time.LoadLocation(settings.Timezone)
		if err != nil {
			delete(s.jobs, settings.UserID)
			errs = append(errs, fmt.Errorf("user %v: load timezone %q: %w", settings.UserID, settings.Timezone, err))

			continue
		}

		s.jobs[settings.UserID] = job{
			settings: settings,
			location: location,
			next:     nextRun(now, location, settings.NotificationTime),
		}
	}

	maps.DeleteFunc(s.jobs, func(id domain.UserID, _ job) bool {
		_, ok := active[id]

		return !ok
	})

	return errors.Join(errs...)
}

func (s *Scheduler) NextWait(now time.Time, limit time.Duration) time.Duration {
	wait := limit
	for _, j := range s.jobs {
		wait = min(wait, max(0, j.next.Sub(now)))
	}

	return wait
}

func (s *Scheduler) PopDue(now time.Time) []domain.NotificationSchedule {
	var due []domain.NotificationSchedule

	for id, j := range s.jobs {
		if j.next.After(now) {
			continue
		}

		j.next = nextRun(now, j.location, j.settings.NotificationTime)
		s.jobs[id] = j

		due = append(due, j.settings)
	}

	return due
}

func nextRun(after time.Time, loc *time.Location, at time.Duration) time.Time {
	hh := int(at / time.Hour)
	mm := int(at % time.Hour / time.Minute)
	ss := int(at % time.Minute / time.Second)
	ns := int(at % time.Second)

	year, month, day := after.In(loc).Date()

	next := time.Date(year, month, day, hh, mm, ss, ns, loc)
	if !next.After(after) {
		next = time.Date(year, month, day+1, hh, mm, ss, ns, loc)
	}

	return next
}
