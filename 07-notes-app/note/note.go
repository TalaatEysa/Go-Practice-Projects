package note

import (
	"errors"
	"fmt"
	"time"
)

type Note struct {
	title   string
	content string
	createdAt time.Time
}

func New(title, content string) (Note, error){
	if title == "" || content == "" {
		return Note{}, errors.New("Title and content are required to create a note")
	}
	return Note{
		title: title,
		content: content,
		createdAt: time.Now(),
	}, nil
}

func (note Note) Display() {
	fmt.Printf("Your note titled %v has the following content: %v\n", note.title, note.content)
}