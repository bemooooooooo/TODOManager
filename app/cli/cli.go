package cli

import (
	"app/storage"
	"errors"
	"os"
	"strconv"
)

func ParseCLIArgs() error {
	args := os.Args
	m := storage.Manager{}
	switch args[1] {
	case "add":
		success, err := m.AddTask(args[2])
		if !success {
			return err
		}
	case "list":
		success, err := m.ListTask()
		if !success {
			return err
		}
	case "complete":
		idx, errorParse := strconv.ParseInt(args[2], 10, 16)
		if errorParse != nil {
			return errorParse
		}
		return m.CompleteTask(idx)
	case "delete":
		idx, errorParse := strconv.ParseInt(args[2], 10, 16)
		if errorParse != nil {
			return errorParse
		}
		return m.DeleteTask(idx)
	default:
		return errors.New("такой команды еще нет")
	}
	return nil
}
