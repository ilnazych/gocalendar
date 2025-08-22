package reminder

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Reminder struct {
	Message string
	At      time.Time
	Sent    bool
	timer   *time.Timer
	f       func(string)
}

var ErrEmptyMessage = errors.New("сообщение пустое")

func NewReminder(m string, at time.Time, f func(string)) (*Reminder, error) {
	if len(strings.TrimSpace(m)) == 0 {
		return nil, fmt.Errorf("не удается создать напоминание: %w", ErrEmptyMessage)
	} else {
		return &Reminder{
			Message: m,
			At:      at,
			Sent:    false,
			f:       f,
		}, nil
	}
}

func (r *Reminder) Start() error {
	now := time.Now()
	duration := r.At.Sub(now)
	if duration <= 0 {
		return errors.New("время напоминания уже прошло")
	}
	timer := time.AfterFunc(duration, r.Send)
	r.timer = timer
	return nil
}

func (r *Reminder) Send() {
	if r.Sent {
		return
	}
	m := "Напоминание:" + r.Message
	r.f(m)
	r.Sent = true
}

func (r *Reminder) Stop() {
	r.timer.Stop()
	r.Sent = false
}
