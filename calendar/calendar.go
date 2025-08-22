package calendar

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ilnazych/gocalendar/events"
	"github.com/ilnazych/gocalendar/priority"
	"github.com/ilnazych/gocalendar/storage"
)

type Calendar struct {
	eventsMap    map[string]*events.Event
	storage      storage.Store
	Notification chan string
}

func NewCalendar(s storage.Store) *Calendar {
	return &Calendar{
		eventsMap:    make(map[string]*events.Event),
		storage:      s,
		Notification: make(chan string),
	}
}

func (c *Calendar) AddEvent(title string, date string, p priority.Priority) (*events.Event, error) {
	e, err := events.NewEvent(title, date, p)
	if err != nil {
		return nil, err
	}
	c.eventsMap[e.Id] = e
	return e, nil
}

func (c *Calendar) EditEvent(id string, title string, date string, p priority.Priority) error {
	e, exists := c.eventsMap[id]
	if !exists {
		return errors.New("такая задача не найдена")
	}
	err := e.Update(title, date, p)
	return err
}

func (c Calendar) ShowEvents() {
	if len(c.eventsMap) > 0 {
		for _, event := range c.eventsMap {
			date := event.StartAt.Format("2006-01-02")
			fmt.Println(event.Title, "-", date)
		}
	} else {
		fmt.Println("Список задач пустой")
	}
}

func (c *Calendar) DeleteEvent(key string) error {
	event := c.eventsMap[key]
	if event != nil {
		delete(c.eventsMap, key)
		return nil
	} else {
		return errors.New("такая задача не найдена")
	}
}

func (c *Calendar) Save() error {
	data, err := json.Marshal(c.eventsMap)
	if err != nil {
		return err
	}
	err = c.storage.Save(data)
	return err
}

func (c *Calendar) Load() error {
	data, err := c.storage.Load()
	if err != nil {
		return err
	}

	err = json.Unmarshal(data, &c.eventsMap)

	if err != nil {
		return err
	}
	return err
}

func (c Calendar) SetEventReminder(id string, message string, at_time string) error {
	e, err := c.eventsMap[id]
	if !err {
		return errors.New("такая задача не найдена")
	} else {
		e.AddReminder(message, at_time, c.Notify)
		return nil
	}
}

func (c Calendar) CancelEventReminder(id string) error {
	e, err := c.eventsMap[id]
	if !err {
		return errors.New("такая задача не найдена")
	} else {
		e.RemoveReminder()
		return nil
	}
}

func (c *Calendar) Notify(msg string) {
	c.Notification <- msg
}
