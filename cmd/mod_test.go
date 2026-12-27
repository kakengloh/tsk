package cmd_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/kakengloh/tsk/cmd"
	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/mock"
)

func Test_ModCommand(t *testing.T) {
	due := time.Date(time.Now().Year()+1, time.January, 3, 12, 0, 0, 0, time.Local)
	dueText := due.Format("2006-01-02 15:04")

	task := entity.Task{
		ID:       1,
		Title:    "make coffee",
		Priority: entity.TaskPriorityMedium,
		Status:   entity.TaskStatusDoing,
		Notes:    []string{"long black"},
		Due:      due,
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tr := mock.NewMockTaskRepository(ctrl)
	tr.EXPECT().UpdateTask(task.ID, gomock.Any()).Return(task, nil)

	buf := new(bytes.Buffer)

	modCmd := cmd.NewModCommand(tr)
	modCmd.SetOut(buf)
	modCmd.SetErr(buf)
	modCmd.SetArgs([]string{
		"1",
		"-p=medium",
		"-s=doing",
		"-d=" + dueText,
	})

	err := modCmd.Execute()
	assert.NoError(t, err)

	assert.Contains(t, buf.String(), "1")
	assert.Contains(t, buf.String(), "make coffee")
	assert.Contains(t, buf.String(), "Medium")
	assert.Contains(t, buf.String(), "Doing")
	assert.Contains(t, buf.String(), dueText)
}
