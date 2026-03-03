package main

import (
	"time"
)

type item struct {
	title         string
	completed     bool
	dateCompleted time.Time
}

func (i item) Title() string            { return i.title }
func (i item) Description() string      { return "" }
func (i item) Completed() bool          { return i.completed }
func (i item) DateCompleted() time.Time { return i.dateCompleted }
func (i item) FilterValue() string      { return i.title }
