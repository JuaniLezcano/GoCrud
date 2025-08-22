package storage

import "proyecto-notas/models"

var Notes = []models.Note{}
var NoteIDCounter int = 1

func AddNote(note models.Note) models.Note {
	note.ID = NoteIDCounter
	NoteIDCounter++
	Notes = append(Notes, note)
	return note
}

func GetNotes() []models.Note {
	return Notes
}

func GetNoteByID(id int) *models.Note {
	for i := range Notes {
		if Notes[i].ID == id {
			return &Notes[i]
		}
	}
	return nil
}

func DeleteNoteByID(id int) bool {
	for i, n := range Notes {
		if n.ID == id {
			Notes = append(Notes[:i], Notes[i+1:]...)
			return true
		}
	}
	return false
}

func PutNoteByID(id int, updatedNote models.Note) bool {
	for i := range Notes {
		if Notes[i].ID == id {
			Notes[i] = updatedNote
			return true
		}
	}
	return false
}
