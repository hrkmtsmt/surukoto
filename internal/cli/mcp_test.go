package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type mcpClient struct {
	*harness
	session *mcp.ClientSession
}

type mcpTask struct {
	ID          string
	Title       string
	CompletedAt string `json:"completed_at"`
}

type mcpResult struct {
	Focus      []mcpTask
	Backlog    []mcpTask
	Done       []mcpTask
	Tasks      []mcpTask
	FocusLimit int `json:"focus_limit"`
}

func connect(t *testing.T, h *harness) *mcpClient {
	t.Helper()
	server, client := mcp.NewInMemoryTransports()

	if _, err := newMCPServer(h.env(nil, io.Discard)).Connect(context.Background(), server, nil); err != nil {
		t.Fatal(err)
	}

	return &mcpClient{h, connectTo(t, client)}
}

func connectTo(t *testing.T, transport mcp.Transport) *mcp.ClientSession {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	session, err := client.Connect(context.Background(), transport, nil)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { session.Close() })
	return session
}

func (c *mcpClient) callRaw(tool string, args map[string]any) *mcp.CallToolResult {
	c.t.Helper()
	result, err := c.session.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})

	if err != nil {
		c.t.Fatalf("%s: protocol error: %v", tool, err)
	}

	return result
}

func (c *mcpClient) call(tool string, args map[string]any) mcpResult {
	c.t.Helper()
	result := c.callRaw(tool, args)

	if result.IsError {
		c.t.Fatalf("%s: unexpected error: %s", tool, text(result))
	}

	var decoded mcpResult

	if err := json.Unmarshal([]byte(text(result)), &decoded); err != nil {
		c.t.Fatal(err)
	}

	return decoded
}

func (c *mcpClient) wantToolErr(want, tool string, args map[string]any) {
	c.t.Helper()
	result := c.callRaw(tool, args)

	if !result.IsError || text(result) != want {
		c.t.Fatalf("%s: got %q (isError %t), want error %q", tool, text(result), result.IsError, want)
	}
}

func text(result *mcp.CallToolResult) string { return result.Content[0].(*mcp.TextContent).Text }

func titlesOf(tasks []mcpTask) []string {
	var titles []string

	for _, task := range tasks {
		titles = append(titles, task.Title)
	}

	return titles
}

func wantTasks(t *testing.T, got []mcpTask, want ...string) {
	t.Helper()

	if !slices.Equal(titlesOf(got), want) {
		t.Fatalf("got %q, want %q", titlesOf(got), want)
	}
}

func TestMCPServerIsNamedSurukoto(t *testing.T) {
	c := connect(t, newHarness(t))

	if name := c.session.InitializeResult().ServerInfo.Name; name != "surukoto" {
		t.Fatalf("got server name %q, want surukoto", name)
	}
}

func TestMCPToolsAndHints(t *testing.T) {
	c := connect(t, newHarness(t))
	listed, err := c.session.ListTools(context.Background(), nil)

	if err != nil {
		t.Fatal(err)
	}

	got := map[string]string{}

	for _, tool := range listed.Tools {
		a := tool.Annotations

		if a.OpenWorldHint == nil || *a.OpenWorldHint {
			t.Errorf("%s: openWorldHint is not false", tool.Name)
		}

		switch {
		case a.ReadOnlyHint:
			got[tool.Name] = "read-only"
		case a.DestructiveHint == nil || *a.DestructiveHint:
			got[tool.Name] = "destructive"
		default:
			got[tool.Name] = "additive"
		}
	}

	want := map[string]string{
		"list": "read-only", "list_done": "read-only",
		"add": "additive", "promote": "additive", "demote": "additive",
		"complete": "destructive", "edit": "destructive",
	}

	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMCPList(t *testing.T) {
	h := newHarness(t)
	h.mustRun("config", "focus.limit", "3")
	h.seed(1, "Task A", "Task B", "Task C")
	got := connect(t, h).call("list", nil)
	wantTasks(t, got.Focus, "Task A")
	wantTasks(t, got.Backlog, "Task B", "Task C")

	if got.FocusLimit != 3 || got.Focus[0].ID != h.id("focus", "Task A") {
		t.Fatalf("got %+v", got)
	}
}

func TestMCPListWithoutTasks(t *testing.T) {
	c := connect(t, newHarness(t))

	if got, want := text(c.callRaw("list", nil)), `{"backlog":[],"focus":[],"focus_limit":3}`; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}

	if got, want := text(c.callRaw("list_done", nil)), `{"done":[]}`; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestMCPListDone(t *testing.T) {
	h := newHarness(t)

	for i := 1; i <= 25; i++ {
		h.seed(1, fmt.Sprintf("Task %d", i))
		h.mustRun("complete", "1")
	}

	c := connect(t, h)

	if got := c.call("list_done", nil).Done; len(got) != 20 || got[0].Title != "Task 25" {
		t.Fatalf("got %q, want the 20 newest", titlesOf(got))
	}

	got := c.call("list_done", map[string]any{"count": 5}).Done
	wantTasks(t, got, "Task 25", "Task 24", "Task 23", "Task 22", "Task 21")

	if at, err := time.Parse(time.RFC3339, got[0].CompletedAt); err != nil || !at.Equal(h.clock) {
		t.Fatalf("completed_at %q, want %v", got[0].CompletedAt, h.clock)
	}

	c.wantToolErr("invalid count: 0", "list_done", map[string]any{"count": 0})
}

func TestMCPAdd(t *testing.T) {
	h := newHarness(t)
	c := connect(t, h)
	added := c.call("add", map[string]any{"titles": []string{"Task A", " Task B "}}).Tasks
	wantTasks(t, added, "Task A", "Task B")
	h.wantList("○ BACKLOG  2\n  1  Task A\n  2  Task B\n")

	if added[1].ID != h.id("backlog", "Task B") {
		t.Fatalf("got %+v", added)
	}

	c.wantToolErr("task already exists: Task A", "add", map[string]any{"titles": []string{"Task C", "Task A"}})
	c.wantToolErr("no tasks given", "add", map[string]any{"titles": []string{}})
	h.wantTitles("backlog", "Task A", "Task B")
}

func TestMCPMovesATaskByID(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	c := connect(t, h)
	id := c.call("list", nil).Backlog[1].ID
	h.mustRun("delete", "-f", "1")
	h.mustRun("add", "Task C")

	args := map[string]any{"ids": []string{id}}
	wantTasks(t, c.call("promote", args).Tasks, "Task B")
	h.wantTitles("focus", "Task B")
	wantTasks(t, c.call("demote", args).Tasks, "Task B")
	h.wantList("○ BACKLOG  2\n  1  Task B\n  2  Task C\n")
	c.call("promote", args)
	h.stdoutIsTTY = true
	done := connect(t, h).call("complete", args).Tasks
	wantTasks(t, done, "Task B")
	h.wantTitles("done", "Task B")

	if done[0].ID != id || h.celebrated != 0 {
		t.Fatalf("got %+v, celebrated %d times", done, h.celebrated)
	}
}

func TestMCPPromoteAtLimitFails(t *testing.T) {
	h := newHarness(t)
	h.mustRun("config", "focus.limit", "3")
	h.stdoutIsTTY = true
	h.seed(3, "Task A", "Task B", "Task C", "Task D")
	args := map[string]any{"ids": []string{h.id("backlog", "Task D")}}
	connect(t, h).wantToolErr("Your hands are full! FOCUS is 3/3.", "promote", args)

	if h.exploded != 0 {
		t.Fatalf("exploded %d times, want 0", h.exploded)
	}
}

func TestMCPPromoteToTheTop(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B")
	c := connect(t, h)
	c.call("promote", map[string]any{"ids": []string{h.id("backlog", "Task B")}, "top": true})
	wantTasks(t, c.call("list", nil).Focus, "Task B", "Task A")
}

func TestMCPEdit(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B")
	c := connect(t, h)

	for table, title := range map[string]string{"focus": "Task A", "backlog": "Task B"} {
		id := h.id(table, title)
		got := c.call("edit", map[string]any{"id": id, "title": title + "2"}).Tasks

		if len(got) != 1 || got[0].ID != id || h.id(table, title+"2") != id {
			t.Fatalf("got %+v, want %s renamed", got, id)
		}
	}

	c.wantToolErr("no such task: x", "edit", map[string]any{"id": "x", "title": "Task C"})
}

func TestMCPErrorsMoveNothing(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B")
	c := connect(t, h)
	focus, backlog := h.id("focus", "Task A"), h.id("backlog", "Task B")
	c.wantToolErr("no such task: x", "promote", map[string]any{"ids": []string{backlog, "x"}})
	c.wantToolErr("not in BACKLOG: Task A", "promote", map[string]any{"ids": []string{focus}})
	c.wantToolErr("not in FOCUS: Task B", "complete", map[string]any{"ids": []string{backlog}})
	c.wantToolErr("not in FOCUS: Task B", "demote", map[string]any{"ids": []string{backlog}})
	c.wantToolErr("no tasks given", "promote", map[string]any{"ids": []string{}})
	c.wantToolErr("no tasks given", "promote", map[string]any{"ids": nil})
	got := c.call("list", nil)
	wantTasks(t, got.Focus, "Task A")
	wantTasks(t, got.Backlog, "Task B")
}

func TestMCPParallelCalls(t *testing.T) {
	h := newHarness(t)
	c := connect(t, h)
	var calls sync.WaitGroup

	for i := range 10 {
		calls.Go(func() {
			args := map[string]any{"titles": []string{fmt.Sprintf("Task %d", i)}}
			result, err := c.session.CallTool(context.Background(), &mcp.CallToolParams{Name: "add", Arguments: args})

			if err != nil || result.IsError {
				t.Errorf("add %d: %+v, %v", i, result, err)
			}
		})
	}

	calls.Wait()

	if got := h.titles("backlog"); len(got) != 10 {
		t.Fatalf("backlog holds %q, want 10 tasks", got)
	}
}

func TestMCPCommandSpeaksOnlyJSONRPC(t *testing.T) {
	h := newHarness(t)
	h.stdoutIsTTY = true
	stdin, toServer := io.Pipe()
	fromServer, stdout := io.Pipe()
	var written bytes.Buffer
	exited := make(chan error, 1)

	go func() {
		err := Run([]string{"mcp"}, h.env(stdin, io.MultiWriter(&written, stdout)))
		stdout.Close()
		exited <- err
	}()

	c := &mcpClient{h, connectTo(t, &mcp.IOTransport{Reader: fromServer, Writer: toServer})}
	id := c.call("add", map[string]any{"titles": []string{"Task A"}}).Tasks[0].ID
	ids := map[string]any{"ids": []string{id}}
	c.call("promote", ids)
	c.call("demote", ids)
	c.call("edit", map[string]any{"id": id, "title": "Task B"})
	c.call("promote", ids)
	c.call("list", nil)
	c.call("complete", ids)
	c.call("list_done", nil)
	toServer.Close()

	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("exit after stdin closed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still running after stdin closed")
	}

	lines := bufio.NewScanner(strings.NewReader(written.String()))
	count := 0

	for lines.Scan() {
		var message struct{ JSONRPC string }

		if err := json.Unmarshal(lines.Bytes(), &message); err != nil || message.JSONRPC != "2.0" {
			t.Fatalf("stdout line is not JSON-RPC: %q", lines.Text())
		}

		count++
	}

	if count < 8 {
		t.Fatalf("got %d messages, want one for each call", count)
	}
}
