package cmd

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
	"github.com/ilnazych/gocalendar/calendar"
	"github.com/ilnazych/gocalendar/logger"
	"github.com/ilnazych/gocalendar/priority"
)

var mu sync.Mutex

type Log struct {
	action string
	date   time.Time
}

type Cmd struct {
	calendar *calendar.Calendar
	log      []Log
	logger   *logger.Logger
}

func getSuggestions() []prompt.Suggest {
	return []prompt.Suggest{
		{Text: "add", Description: "Добавить событие"},
		{Text: "add_reminder", Description: "Добавить напоминание"},
		{Text: "cancel_reminder", Description: "Отменить напоминание"},
		{Text: "list", Description: "Показать все события"},
		{Text: "remove", Description: "Удалить событие"},
		{Text: "help", Description: "Показать справку"},
		{Text: "exit", Description: "Выйти из программы"},
		{Text: "load", Description: "Загрузка данных из файла"},
		{Text: "log", Description: "Отобразить лог"},
	}
}

func NewCmd(c *calendar.Calendar) *Cmd {
	logger, err := logger.NewLogger("app.log")
	if err != nil {
		fmt.Println(err)
		logger.Error(err.Error())
	}
	return &Cmd{
		calendar: c,
		logger:   logger,
	}
}

func (c *Cmd) Show(s string) {
	mu.Lock()
	c.log = append(c.log, *NewLog(s))
	mu.Unlock()
	fmt.Println(s)
}

func NewLog(a string) *Log {
	return &Log{
		action: a,
		date:   time.Now(),
	}
}

func (c *Cmd) AddLog(a string) {
	c.log = append(c.log, *NewLog(a))
}

func (c *Cmd) ShowLog() {
	if len(c.log) > 0 {
		for _, l := range c.log {
			date := l.date.Format("2006-01-02")
			c.Show(l.action + "-" + date)
		}
	} else {
		c.logger.Error("Список логов пустой")
		c.Show("Список логов пустой")
	}
}

func (c *Cmd) Run() {
	p := prompt.New(
		c.executor,
		c.completer,
		prompt.OptionPrefix("> "),
	)
	go func() {
		for msg := range c.calendar.Notification {
			c.AddLog(msg)
			c.Show(msg)
			c.logger.Info(msg)
		}
	}()

	p.Run()
}

func (c *Cmd) executor(input string) {
	parts, err := shlex.Split(input)
	if err != nil {
		str := "Ошибка вызова программы:" + err.Error()
		c.Show(str)
		c.logger.Error(str)
	}
	cmd := strings.ToLower(parts[0])
	c.AddLog(cmd)
	switch cmd {
	case "add":
		if len(parts) < 4 {
			c.Show("Формат: add \"название события\" \"дата и время\" \"приоритет\"")
			return
		}

		title := parts[1]
		date := parts[2]
		priority := priority.Priority(parts[3])

		e, err := c.calendar.AddEvent(title, date, priority)
		if err != nil {
			str := "Ошибка добавления:" + err.Error()
			c.Show(str)
			c.logger.Error(str)
		} else {
			str := "Событие:" + " " + e.Title + e.Id + " " + "добавлено"
			c.Show(str)
			c.logger.Info(str)
		}
	case "add_reminder":
		if len(parts) < 3 {
			c.Show("Формат: add_reminder \"id события\" \"сообщение\" \"время напоминания\"")
			return
		}

		id := parts[1]
		message := parts[2]
		at := parts[3]

		err := c.calendar.SetEventReminder(id, message, at)
		if err != nil {
			str := "Ошибка добавления:" + " " + err.Error()
			c.Show(str)
			c.logger.Error(str)
		} else {
			str := "Напоминание:" + " " + message + " " + "добавлено"
			c.Show(str)
			c.logger.Info(str)
		}
	case "cancel_reminder":
		if len(parts) < 2 {
			c.Show("Формат: add_reminder \"id события\"")
			return
		}

		id := parts[1]

		err := c.calendar.CancelEventReminder(id)
		if err != nil {
			str := "Ошибка закрытия напоминания:" + err.Error()
			c.logger.Error(str)
			c.Show(str)
		} else {
			str := "Напоминание закрыто"
			c.logger.Info(str)
			c.Show(str)
		}
	case "list":
		c.calendar.ShowEvents()
	case "remove":
		if len(parts) < 1 {
			c.Show("Формат: remove \"id события\"")
			return
		}

		id := parts[1]

		err := c.calendar.DeleteEvent(id)
		if err != nil {
			str := "Ошибка удаления задачи:" + err.Error()
			c.Show(str)
			c.logger.Error(str)
		} else {
			str := "Событие успешно удалено"
			c.Show(str)
			c.logger.Info(str)
		}
	case "update":
		if len(parts) < 4 {
			c.Show("Формат: update \"id события\" \"новое название события\" \"дата и время\" \"приоритет\"")
			return
		}
		id := parts[1]
		title := parts[2]
		date := parts[3]
		priority := priority.Priority(parts[4])

		err := c.calendar.EditEvent(id, title, date, priority)
		if err != nil {
			str := "Ошибка :" + err.Error()
			c.Show(str)
			c.logger.Error(str)
		} else {
			c.Show("Событие:" + id + "исправлено")
		}
	case "exit":
		err := c.calendar.Save()
		if err != nil {
			str := "Ошибка:" + err.Error()
			c.Show(str)
			c.logger.Error(str)
		}
		c.logger.Close()
		os.Exit(0)
	case "help":
		commands := getSuggestions()
		if len(commands) > 0 {
			for _, com := range commands {
				str := com.Text + "-" + com.Description
				c.Show(str)
			}
		} else {
			str := "Список комманд пустой"
			c.Show(str)
			c.logger.Error(str)
		}
	case "load":
		errr := c.calendar.Load()
		if errr != nil {
			str := "Ошибка загрузки данных:" + errr.Error()
			c.Show(str)
			c.logger.Error(str)
			return
		} else {
			str := "Успешная загрузка данных"
			c.Show(str)
			c.logger.Info(str)
		}
	case "log":
		c.ShowLog()
	default:
		c.Show("Неизвестная команда:")
		c.Show("Введите 'help' для списка команд")
	}
}

func (c *Cmd) completer(d prompt.Document) []prompt.Suggest {
	return prompt.FilterHasPrefix(getSuggestions(), d.GetWordBeforeCursor(), true)
}
