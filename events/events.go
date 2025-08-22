package events

import (
	"errors"
	"time"

	"github.com/araddon/dateparse"
	"github.com/google/uuid"
	"github.com/ilnazych/gocalendar/priority"
	"github.com/ilnazych/gocalendar/reminder"
)

type Event struct {
	Id       string            `json:"id"`
	Title    string            `json:"title"`
	StartAt  time.Time         `json:"start_at"`
	Priority priority.Priority `json:"priority"`
	Reminder *reminder.Reminder
}

func getNextID() string {
	return uuid.New().String()
}

func NewEvent(title string, dateStr string, p priority.Priority) (*Event, error) {
	pr := priority.Priority(p)
	v, err := pr.Validate()
	if err != nil {
		return nil, err
	}
	validate := IsValidTitle(title)
	if !validate {
		return nil, errors.New("неверное название события")
	} else {
		t, err := checkDate(dateStr)
		if err != nil {
			return nil, err
		}
		return &Event{
			Id:       getNextID(),
			Title:    title,
			StartAt:  t,
			Priority: v,
			Reminder: nil,
		}, nil
	}
}

func (e *Event) Update(title string, date string, p priority.Priority) error {
	pr := priority.Priority(p)
	v, err := pr.Validate()
	if err != nil {
		return errors.New(err.Error())
	}
	if !IsValidTitle(title) {
		return errors.New("неверное название события")
	}
	t, err := checkDate(date)
	if err != nil {
		return err
	}
	e.Title = title
	e.StartAt = t
	e.Priority = v
	return nil
}

func (e *Event) AddReminder(message string, at string, f func(string)) error {
	t, err := dateparse.ParseLocal(at)
	if err != nil {
		return errors.New("неверный формат даты")
	}
	e.Reminder, err = reminder.NewReminder(message, t, f)
	if err != nil {
		err1 := e.Reminder.Start()
		if err1 != nil {
			return err1
		}
		return nil
	} else {
		return err
	}
}

func (e *Event) RemoveReminder() {
	e.Reminder.Stop()
	e.Reminder = nil
}

func checkDate(at string) (time.Time, error) {
	t, err := dateparse.ParseAny(at)
	if err != nil {
		return time.Time{}, errors.New("неверный формат даты")
	}
	return t, nil
}
