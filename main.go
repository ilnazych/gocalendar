package main

import (
	"github.com/ilnazych/calendar/calendar"
	"github.com/ilnazych/calendar/cmd"
	"github.com/ilnazych/calendar/storage"
)

func main() {
	s := storage.NewJsonStorage("calendar")
	cal := calendar.NewCalendar(s)
	cli := cmd.NewCmd(cal)
	cli.Run()
}
