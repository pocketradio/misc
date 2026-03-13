package main

import (
	"bufio"
	"fmt"
	"note/note"
	"os"
	"strings"
)

func main() {
	title, content := getNoteData()

	userNote, err := note.New(title, content)

	if err != nil {
		fmt.Println(err)
	}

	userNote.Display()
	err = userNote.Save()

	if err != nil {
		fmt.Println("\n\nsAVING the note failed")
		return
	}

	fmt.Println("\n\nSaving the note succeeded.")
}

func getNoteData() (string, string) {
	title := getUserInput("Note title:")

	content := getUserInput("Note content: ")

	return title, content
}

func getUserInput(prompt string) string {
	fmt.Print(prompt)

	reader := bufio.NewReader(os.Stdin) // os.stdin is the cmd line. ur telling it where the input is going to come from.

	text, err := reader.ReadString('\n') // reads until first occurence of the value in the ()

	if err != nil {
		return ""
	}

	// now, no error. but the text will still contain the linebreak \n
	// remove it with strings pkg

	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r") // since in windows a linebreak is created with \r\n and not just \n

	return text
}
