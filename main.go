package main

import (
	"github.com/ilnazych/gocalendar/calendar"
	"github.com/ilnazych/gocalendar/cmd"
	"github.com/ilnazych/gocalendar/storage"
)

func main() {
	s := storage.NewJsonStorage("calendar")
	cal := calendar.NewCalendar(s)
	cli := cmd.NewCmd(cal)
	cli.Run()
}
