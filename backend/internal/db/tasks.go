package db

import (
	"time"
)

// TaskTemplate defines a task to be auto-generated for an event.
type TaskTemplate struct {
	Title        string
	AssignedRole string
	DaysOffset   int
	HoursBefore  int
}

// GenerateEventTasks returns a list of task templates based on event type with
// due dates calculated relative to the event date.
func GenerateEventTasks(eventType string, eventDate time.Time, avRequired, cateringRequired bool) []TaskTemplate {
	tasks := make([]TaskTemplate, 0)

	// Base tasks (all events)
	baseTasks := []TaskTemplate{
		{Title: "Arrange client welcome signage", AssignedRole: "manager@pyramid.al", DaysOffset: -2, HoursBefore: 0},
		{Title: "Final headcount confirmation", AssignedRole: "manager@pyramid.al", DaysOffset: -2, HoursBefore: 0},
		{Title: "Staff briefing", AssignedRole: "manager@pyramid.al", DaysOffset: 0, HoursBefore: -6},
		{Title: "Venue walkthrough", AssignedRole: "manager@pyramid.al", DaysOffset: 0, HoursBefore: -2},
		{Title: "Event kickoff check", AssignedRole: "manager@pyramid.al", DaysOffset: 0, HoursBefore: 0},
		{Title: "Teardown and asset return", AssignedRole: "staff@pyramid.al", DaysOffset: 1, HoursBefore: 0},
		{Title: "Post-event debrief", AssignedRole: "manager@pyramid.al", DaysOffset: 2, HoursBefore: 0},
		{Title: "Send thank you to client", AssignedRole: "manager@pyramid.al", DaysOffset: 2, HoursBefore: 0},
	}
	tasks = append(tasks, baseTasks...)

	// Conditional base tasks
	if cateringRequired {
		tasks = append(tasks, TaskTemplate{
			Title: "Setup catering area", AssignedRole: "staff@pyramid.al", DaysOffset: -1, HoursBefore: 0,
		})
	}
	tasks = append(tasks, TaskTemplate{
		Title: "Setup chairs and tables", AssignedRole: "staff@pyramid.al", DaysOffset: -1, HoursBefore: 0,
	})
	if avRequired {
		tasks = append(tasks, TaskTemplate{
			Title: "Test AV equipment", AssignedRole: "staff@pyramid.al", DaysOffset: -1, HoursBefore: 0,
		})
	}

	// Event-type specific extras
	switch eventType {
	case "conference":
		tasks = append(tasks,
			TaskTemplate{Title: "Registration desk setup", AssignedRole: "manager@pyramid.al", DaysOffset: -1, HoursBefore: 0},
			TaskTemplate{Title: "Speaker materials prep", AssignedRole: "manager@pyramid.al", DaysOffset: -2, HoursBefore: 0},
			TaskTemplate{Title: "Projection system test", AssignedRole: "staff@pyramid.al", DaysOffset: -1, HoursBefore: 0},
		)
	case "workshop":
		tasks = append(tasks,
			TaskTemplate{Title: "Workshop materials prep", AssignedRole: "manager@pyramid.al", DaysOffset: -2, HoursBefore: 0},
			TaskTemplate{Title: "Breakout area setup", AssignedRole: "staff@pyramid.al", DaysOffset: -1, HoursBefore: 0},
		)
	case "exhibition":
		tasks = append(tasks,
			TaskTemplate{Title: "Exhibition stand setup", AssignedRole: "staff@pyramid.al", DaysOffset: -2, HoursBefore: 0},
			TaskTemplate{Title: "Lighting check", AssignedRole: "staff@pyramid.al", DaysOffset: -1, HoursBefore: 0},
		)
	case "performance":
		tasks = append(tasks,
			TaskTemplate{Title: "Stage setup", AssignedRole: "staff@pyramid.al", DaysOffset: -2, HoursBefore: 0},
			TaskTemplate{Title: "Sound check", AssignedRole: "staff@pyramid.al", DaysOffset: -1, HoursBefore: 0},
			TaskTemplate{Title: "Lighting rehearsal", AssignedRole: "staff@pyramid.al", DaysOffset: -1, HoursBefore: 0},
		)
	case "private":
		tasks = append(tasks,
			TaskTemplate{Title: "Personalized decoration", AssignedRole: "manager@pyramid.al", DaysOffset: -1, HoursBefore: 0},
			TaskTemplate{Title: "VIP preparation", AssignedRole: "manager@pyramid.al", DaysOffset: -1, HoursBefore: 0},
		)
	}

	// Calculate due dates
	for i := range tasks {
		due := eventDate.AddDate(0, 0, tasks[i].DaysOffset)
		if tasks[i].HoursBefore != 0 {
			due = due.Add(time.Duration(tasks[i].HoursBefore) * time.Hour)
			// For "Event kickoff check" (30 min before), handle separately
			if tasks[i].Title == "Event kickoff check" {
				due = eventDate.Add(-30 * time.Minute)
			}
		}
		// Store the calculated due date by adjusting DaysOffset to reflect actual date
		// We'll use the original template but calculate due date at insert time
		_ = due
	}

	return tasks
}

// CalculateTaskDueDate computes the actual due date from a task template and event date.
func CalculateTaskDueDate(eventDate time.Time, daysOffset int, hoursBefore int) time.Time {
	if daysOffset == 0 && hoursBefore == 0 {
		// "Event kickoff check" — 30 minutes before
		return eventDate.Add(-30 * time.Minute)
	}
	due := time.Date(eventDate.Year(), eventDate.Month(), eventDate.Day(), 0, 0, 0, 0, eventDate.Location())
	due = due.AddDate(0, 0, daysOffset)
	if hoursBefore != 0 {
		due = due.Add(time.Duration(hoursBefore) * time.Hour)
	}
	return due
}
