package printer_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/util/printer"
)

func TestTaskListLayout(t *testing.T) {
	var out bytes.Buffer
	title := strings.Repeat("long title ", 6) + "end"
	err := printer.New(&out).PrintTaskList([]entity.Task{
		{ID: 1, Title: title, Notes: []string{"first", "second"}},
		{ID: 2, Title: "next"},
	})
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	require.Len(t, lines, 9)
	require.Contains(t, lines[3], "|  1 | "+title)
	require.Contains(t, lines[3], "1) first")
	require.Contains(t, lines[4], "2) second")
	require.Equal(t, lines[0], lines[5])
	require.Contains(t, lines[6], "|  2 | next")
	require.Equal(t, "2 total", lines[8])
}
