package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Todo struct {
	Text string `json:"text"`
}

func (todo Todo) Display() {
	// fmt.Printf("Your note tiled %v has the following content: \n\n%v", note.Title, note.Content)
	fmt.Println(todo.Text)
}

func (todo Todo) Save() error {

	fileName := "todo.json"

	json, err := json.Marshal(todo)

	if err != nil {
		return err
	}

	return os.WriteFile(fileName, json, 0644)
	// WF ret an error. so it'll be nil if no error. and otherwise it'll != nil.

}

func New(content string) (Todo, error) {

	if content == "" {
		return Todo{}, errors.New("invalid input")
	}
	return Todo{
		Text: content,
	}, nil
}
