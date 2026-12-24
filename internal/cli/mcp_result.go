package cli

import (
	"time"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

type taskResult struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type doneTaskResult struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	CompletedAt string `json:"completed_at"`
}

type openResult struct {
	Focus      []taskResult `json:"focus"`
	Backlog    []taskResult `json:"backlog"`
	FocusLimit int          `json:"focus_limit" jsonschema:"most tasks FOCUS can hold, 0 for no limit"`
}

type doneResult struct {
	Done []doneTaskResult `json:"done"`
}

type tasksResult struct {
	Tasks []taskResult `json:"tasks"`
}

// The results are never nil, because a nil slice reaches the client as null.

func focusResults(focus []model.Focus) []taskResult {
	results := make([]taskResult, len(focus))

	for i, f := range focus {
		results[i] = taskResult{ID: f.ID, Title: f.Title}
	}

	return results
}

func backlogResults(backlog []model.Backlog) []taskResult {
	results := make([]taskResult, len(backlog))

	for i, b := range backlog {
		results[i] = taskResult{ID: b.ID, Title: b.Title}
	}

	return results
}

func completedResults(done []model.Done) []taskResult {
	results := make([]taskResult, len(done))

	for i, d := range done {
		results[i] = taskResult{ID: d.ID, Title: d.Title}
	}

	return results
}

func doneResults(done []model.Done, loc *time.Location) []doneTaskResult {
	results := make([]doneTaskResult, len(done))

	for i, d := range done {
		results[i] = doneTaskResult{ID: d.ID, Title: d.Title, CompletedAt: d.CompletedAt.In(loc).Format(time.RFC3339)}
	}

	return results
}
