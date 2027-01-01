package cli

import (
	"context"
	"io"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

const mcpInstructions = `surukoto is the user's todo list. A new task starts in BACKLOG. FOCUS holds the tasks the user chose to work on now, and may have a limit. Only a task in FOCUS can be completed, so promote it first.
Every task has an ID that never changes. Get it from list and use it to say which task you mean.`

type noInput struct{}

type countInput struct {
	Count *int `json:"count,omitempty" jsonschema:"number of tasks to return, 20 if left out"`
}

type titlesInput struct {
	Titles []string `json:"titles" jsonschema:"titles of the new tasks, one line each"`
}

type idsInput struct {
	IDs []string `json:"ids" jsonschema:"IDs of the tasks, from list"`
}

type promoteInput struct {
	IDs []string `json:"ids" jsonschema:"IDs of the tasks, from list"`
	Top bool     `json:"top,omitempty" jsonschema:"put them first in FOCUS instead of last"`
}

type editInput struct {
	ID    string `json:"id" jsonschema:"ID of the task, from list"`
	Title string `json:"title" jsonschema:"new title, one line"`
}

func newMCPCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Serve tasks to AI clients over MCP",
		Long:  "Serve tasks to AI clients over MCP on stdin and stdout.\nThe client starts this command; there is no need to run it by hand.",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return newMCPServer(env).Run(context.Background(), &mcp.IOTransport{
				Reader: io.NopCloser(env.Stdin),
				Writer: nopWriteCloser{env.Stdout},
			})
		},
	}
}

func newMCPServer(env Env) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "surukoto", Version: env.Version}, &mcp.ServerOptions{Instructions: mcpInstructions})

	addTool(server, env, "list", "Show the tasks in FOCUS and BACKLOG", readOnly, func(db *gorm.DB, _ noInput) (openResult, error) {
		return listOpen(db)
	})

	addTool(server, env, "list_done", "Show done tasks, newest first", readOnly, func(db *gorm.DB, in countInput) (doneResult, error) {
		return listDone(db, in.Count)
	})

	addTool(server, env, "add", "Add tasks to BACKLOG", additive, func(db *gorm.DB, in titlesInput) (tasksResult, error) {
		if len(in.Titles) == 0 {
			return tasksResult{}, errNoTasks
		}

		added, err := insertTasks(env, db, in.Titles)
		return tasksResult{backlogResults(added)}, err
	})

	addTool(server, env, "promote", "Move tasks from BACKLOG to FOCUS", additive, func(db *gorm.DB, in promoteInput) (tasksResult, error) {
		focus, err := promoteTasks(env, db, in.Top, func(open Open) ([]model.Backlog, error) { return open.findBacklog(in.IDs) })
		return tasksResult{focusResults(focus)}, err
	})

	addTool(server, env, "demote", "Move tasks from FOCUS back to BACKLOG", additive, func(db *gorm.DB, in idsInput) (tasksResult, error) {
		backlog, err := demoteTasks(db, func(open Open) ([]model.Focus, error) { return open.findFocus(in.IDs) })
		return tasksResult{backlogResults(backlog)}, err
	})

	addTool(server, env, "complete", "Complete tasks in FOCUS. This cannot be undone", destructive, func(db *gorm.DB, in idsInput) (tasksResult, error) {
		done, err := completeTasks(env, db, func(open Open) ([]model.Focus, error) { return open.findFocus(in.IDs) })
		return tasksResult{completedResults(done)}, err
	})

	addTool(server, env, "edit", "Change a task's title", destructive, func(db *gorm.DB, in editInput) (tasksResult, error) {
		renamed, err := renameTask(db, in.Title, func(open Open) (Open, error) { return open.find([]string{in.ID}) })
		return tasksResult{append(focusResults(renamed.Focus), backlogResults(renamed.Backlog)...)}, err
	})

	return server
}

func listOpen(db *gorm.DB) (openResult, error) {
	open, err := openTasks(db)

	if err != nil {
		return openResult{}, err
	}

	limit, err := focusLimit(db)
	return openResult{Focus: focusResults(open.Focus), Backlog: backlogResults(open.Backlog), FocusLimit: limit}, err
}

func listDone(db *gorm.DB, count *int) (doneResult, error) {
	limit := defaultDoneCount

	if count != nil {
		limit = *count
	}

	done, err := doneTasks(db, limit)
	return doneResult{doneResults(done, time.Local)}, err
}

type hint int

const (
	readOnly hint = iota
	additive
	destructive
)

func (h hint) annotations() *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		ReadOnlyHint:    h == readOnly,
		DestructiveHint: new(h == destructive),
		OpenWorldHint:   new(false),
	}
}

// addTool registers a tool that opens the DB for each call, as a command does.
func addTool[In, Out any](server *mcp.Server, env Env, name, description string, h hint, run func(db *gorm.DB, in In) (Out, error)) {
	tool := &mcp.Tool{Name: name, Description: description, Annotations: h.annotations()}

	mcp.AddTool(server, tool, func(_ context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		var out Out

		err := withDB(env, func(db *gorm.DB) error {
			result, err := run(db, in)
			out = result
			return err
		})

		return nil, out, err
	})
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }
