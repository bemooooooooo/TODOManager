package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

type Manager struct {
	Tasks []Task
}

func (m *Manager) AddTask(title string) (bool, error) {
	success, error := m.loadCache()
	if !success {
		return success, error
	}
	m.Tasks = append(m.Tasks,
		Task{
			Title:     title,
			Completed: false,
			CreatedAt: time.Now()})
	fmt.Println("Задача добавлена: '", title, "'")
	return m.updateCache()
}

func (m *Manager) updateCache() (bool, error) {
	file, errorFile := os.OpenFile("C:\\Users\\PC\\source\\repos\\go_project\\TODOManager\\app\\storage\\cache.json", os.O_WRONLY|os.O_TRUNC, 0644)
	if errorFile != nil {
		return false, errorFile
	}
	defer file.Close()
	json, errorJson := json.Marshal(m.Tasks)
	if errorJson != nil {
		return false, errorJson
	}
	file.Write(json)

	// for _, t := range m.Tasks {
	// 	json, err := t.ToJSON()
	// 	if err != nil {
	// 		return false, err
	// 	}
	// 	file.Write(json)
	// }
	return true, nil
}

func (m *Manager) loadCache() (bool, error) {
	file, errorFile := os.OpenFile("C:\\Users\\PC\\source\\repos\\go_project\\TODOManager\\app\\storage\\cache.json", os.O_RDONLY, 0644)
	if errorFile != nil {
		return false, errorFile
	}
	defer file.Close()
	data, errorRead := io.ReadAll(file)
	if errorRead != nil {
		return false, errorRead
	}
	if len(data) == 0 {
		return true, nil
	}
	var tasks []Task
	errorJson := json.Unmarshal(data, &tasks)
	if errorJson != nil {
		return false, errorJson
	}
	m.Tasks = append(m.Tasks, tasks...)
	return true, nil
}

func (m *Manager) ListTask() (bool, error) {
	success, error := m.loadCache()
	if !success {
		return success, error
	}
	for i, task := range m.Tasks {
		fmt.Println(strconv.Itoa(i) + ". " + task.String())
	}
	return true, nil
}

func (m *Manager) CompleteTask(idx int64) error {
	m.loadCache()
	if int64(len(m.Tasks)) >= idx {
		return errors.New("задачи с таким номером не существует")
	}
	m.Tasks[idx].Completed = true
	m.updateCache()
	fmt.Println("Задача '" + m.Tasks[idx].Title + "' выполнена!")
	return nil
}

func (m *Manager) DeleteTask(idx int64) error {
	m.loadCache()
	if int64(len(m.Tasks)) <= idx {
		return errors.New("задачи с таким номером не существует")
	}
	t := m.Tasks[idx].Title
	m.Tasks = append(m.Tasks[:idx], m.Tasks[idx+1:]...)
	m.updateCache()
	fmt.Println("Задача '" + t + "' удалена.")
	return nil
}
