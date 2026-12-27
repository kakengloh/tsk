package printer

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
	"github.com/xeonx/timeago"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/util"
)

type Printer struct {
	Stdout io.Writer
}

type OutputFormat string

const (
	OutputFormatTable = "table"
	OutputFormatJSON  = "json"
)

func New(out io.Writer) *Printer {
	return &Printer{
		Stdout: out,
	}
}

func (p *Printer) newTable(columns ...tw.Align) *tablewriter.Table {
	return tablewriter.NewTable(p.Stdout,
		tablewriter.WithHeaderAutoFormat(tw.Off),
		tablewriter.WithHeaderAlignment(tw.AlignCenter),
		tablewriter.WithRowAlignmentConfig(tw.CellAlignment{Global: tw.AlignLeft, PerColumn: columns}),
		tablewriter.WithRowAutoWrap(tw.WrapNone),
		tablewriter.WithRendition(tw.Rendition{
			Symbols:  tw.NewSymbols(tw.StyleASCII),
			Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
		}),
	)
}

func (p *Printer) PrintTask(task entity.Task, caption string) error {
	return p.printTasks([]entity.Task{task}, caption)
}

func (p *Printer) PrintTaskList(tasks []entity.Task) error {
	return p.printTasks(tasks, fmt.Sprintf("%d total", len(tasks)))
}

func (p *Printer) printTasks(tasks []entity.Task, caption string) error {
	table := p.newTable(tw.AlignRight)
	headers := []string{"ID", "Title", "Status", "Priority", "Created", "Due", "Notes"}
	for i, h := range headers {
		headers[i] = "\x1b[1m" + h + "\x1b[0m"
	}
	table.Header(headers)
	for _, t := range tasks {
		// Status formatting
		status := ColoredStatus(t.Status)

		// Priority formatting
		priority := ColoredPriority(t.Priority)

		// Notes formatting
		notes := ""
		for i, n := range t.Notes {
			notes += fmt.Sprintf("%d) %s\n", i+1, n)
		}
		notes = strings.TrimSuffix(notes, "\n")

		// Calculate time ago
		// Show relative time by default
		created := timeago.English.Format(t.CreatedAt)
		// If duration is at least a week, show the exact date
		if time.Since(t.CreatedAt).Hours() >= 168 {
			created = t.CreatedAt.Format("2006-01-02")
		}

		// Calculate due
		due := ""
		if !t.Due.IsZero() {
			if time.Now().Before(t.Due) {
				// Before due
				if time.Until(t.Due).Hours() > 24 {
					due = t.Due.Format("2006-01-02 15:04")
				} else {
					due = timeago.English.Format(t.Due)
				}
			} else {
				// Over due
				due = color.HiRedString(timeago.English.Format(t.Due))
			}
		}

		if err := table.Append([]string{strconv.Itoa(t.ID), t.Title, status, priority, created, due, notes}); err != nil {
			return err
		}
	}
	return p.render(table, caption)
}

func (p *Printer) render(table *tablewriter.Table, caption string) error {
	if _, err := fmt.Fprintln(p.Stdout); err != nil {
		return err
	}
	if err := table.Render(); err != nil {
		return err
	}
	if caption != "" {
		if _, err := fmt.Fprintln(p.Stdout, caption); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(p.Stdout)
	return err
}

func (p *Printer) PrintTaskListJSON(tasks []entity.Task) {
	results := make([]map[string]interface{}, len(tasks))

	for i, t := range tasks {
		// Format due
		due := ""
		if !t.Due.IsZero() {
			due = t.Due.Format("2006-01-02 15:04")
		}

		results[i] = map[string]interface{}{
			"id":       t.ID,
			"title":    t.Title,
			"priority": t.Priority.String(),
			"status":   t.Status.String(),
			"due":      due,
			"notes":    t.Notes,
			"created":  t.CreatedAt.Format("2006-01-02 15:04"),
		}
	}

	b, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		fmt.Println("JSON marshal error")
		return
	}
	_, _ = fmt.Fprintln(p.Stdout, string(b))
}

func (p *Printer) PrintTaskBoard(todo, doing, done entity.TaskList) error {
	table := p.newTable()
	table.Header(
		"\x1b[1;94m"+util.CapitalizeString(entity.TaskStatusTodo.String())+"\x1b[0m",
		"\x1b[1;93m"+util.CapitalizeString(entity.TaskStatusDoing.String())+"\x1b[0m",
		"\x1b[1;92m"+util.CapitalizeString(entity.TaskStatusDone.String())+"\x1b[0m",
	)
	lists := []entity.TaskList{todo, doing, done}
	row := make([]string, len(lists))

	for i, tasks := range lists {
		content := ""
		for _, t := range tasks {
			content += fmt.Sprintf("%d) %s\n", t.ID, t.Title)
		}
		row[i] = strings.TrimSuffix(content, "\n")
	}

	if err := table.Append(row); err != nil {
		return err
	}

	// Print summary
	summary := ""
	summary += color.HiBlueString(fmt.Sprintf("%d todo / ", len(todo)))
	summary += color.HiYellowString(fmt.Sprintf("%d doing / ", len(doing)))
	summary += color.HiGreenString(fmt.Sprintf("%d done", len(done)))
	return p.render(table, summary)
}

func (p *Printer) PrintStatusUpdate(title string, from, to entity.TaskStatus, padding int) {
	_, _ = fmt.Fprintf(p.Stdout, "\n%-*s: %s -> %s\n\n", padding, title, ColoredStatus(from), ColoredStatus(to))
}

func ColoredStatus(status entity.TaskStatus) string {
	s := util.CapitalizeString(status.String())

	switch status {
	case entity.TaskStatusTodo:
		s = color.HiBlueString(s)
	case entity.TaskStatusDoing:
		s = color.HiYellowString(s)
	case entity.TaskStatusDone:
		s = color.HiGreenString(s)
	}

	return s
}

func ColoredPriority(status entity.TaskPriority) string {
	s := util.CapitalizeString(status.String())

	switch status {
	case entity.TaskPriorityLow:
		s = color.HiBlueString(s)
	case entity.TaskPriorityMedium:
		s = color.HiYellowString(s)
	case entity.TaskPriorityHigh:
		s = color.HiRedString(s)
	}

	return s
}
