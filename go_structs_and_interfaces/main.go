package main

import (
	"bufio"
	"fmt"
	"note/note"
	"note/todo"
	"os"
	"strings"
)

type Saver interface {
	Save() error
}

// type displayer interface {
// 	Display()
// }

// One way is to combine these two :
// type outputtable interface{
// 	Save()
// 	Display()
// }

// But , better still : keep save as is through Saver and add display alone.
type outputtable interface {
	Saver
	Display() // you could also have displayer instead.
}

func main() {
	title, content := getNoteData()

	todoText := getUserInput("Todo text: ")
	todo, err := todo.New(todoText)

	if err != nil {
		fmt.Println(err)
		return
	}

	err = saveData(todo)

	if err != nil {
		fmt.Println("saving the todo failed")
		return
	}

	userNote, err := note.New(title, content)
	if err != nil {
		fmt.Println(err)
	}

	outputData(userNote) // no need of err = ...since prog will end after this anyway
}

func printSomething(value any) { // can alternately be written as value interface{} . both work.

	// special kind of swtich to handle "any" type for conditionals:

	switch value.(type) {
	case int:
		fmt.Println("integer", value)
	case string:
		fmt.Println("String", value)
	default:
		// ....
	}

	// if there's no default and u call it on some undefined type, then nothing will hpn

}

// extracting type info from values

func extractType(value any) {
	typedVal, ok := value.(int) // this returns the value and ok ( boolean )
	if ok {
		typedVal = typedVal + 1
	}
}

func outputData(data outputtable) error {
	data.Display()
	return saveData(data)
}

// basically we guarantee whatever data will be, it will be of some type that adheres to the saver interface contract
// u can pass whatever the fuck u want here except that a "valid" value must have a save method which takes no argument and returns an error.
// and todo and note both have a save method defined on the struct
// so both have the Save() method , and hence correctly impl this interface.

func saveData(data Saver) error {

	// so now we can safely call the Save method on data
	err := data.Save()

	if err != nil {
		fmt.Println("\n\nsAVING the note failed")
		return err
	}

	fmt.Println("\n\nSaving the note succeeded.")
	return nil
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

// GENERICS

func add[T int | float64 | string](a, b T) T {
	return a + b
}

/*

What a generic does is it tells Go that the type of a and b will be defined at compiletime.
ie. when the add function is called.

So, if add( 1, 2 ) is called, then Go infers the type of a and b from that.
ie -> a and b are both integers.

the T in the bracket says that it can accept types int , float64 or string here.
because addition can only be performed on those.

But the exact types are inferred by go at compile time.

Also a,b T and T return type because it's saying -> use the same concrete type (T)
hence , type consistency and safety.


PS.

func add(a int|string|float64, b int|string|float64)
this is invalid. Go is statically tyed. every var must have ONE concrete type at compiletime. that is why generics help.

Also,

func add(a, b interface{}) interface{}
this is useless. if u did a+b it'd fuck up because u cant add 2 structs ( since interface {} = "any")

Again calls for generics here.

*/
