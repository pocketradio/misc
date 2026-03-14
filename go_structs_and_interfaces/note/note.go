package note

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Note struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (note Note) Display() {
	fmt.Printf("Your note tiled %v has the following content: \n\n%v", note.Title, note.Content)

}

func (note Note) Save() error {

	// use the title itself. but clean it first :

	fileName := strings.ReplaceAll(note.Title, " ", "_") // replace space with _

	fileName = strings.ToLower(fileName) + ".json"

	json, err := json.Marshal(note) // converts go struct into JSOn format ie. bytes

	// marshal can only see public ( exported ) struct fields. so capitalize.
	if err != nil {
		return err
	}

	return os.WriteFile(fileName, json, 0644)
	// WF ret an error. so it'll be nil if no error. and otherwise it'll != nil.

}

func New(title, content string) (Note, error) {

	if title == "" || content == "" {
		return Note{}, errors.New("input")
	}
	return Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}, nil
}
