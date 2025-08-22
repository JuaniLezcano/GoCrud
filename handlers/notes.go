package handlers

import (
	"encoding/json"
	"net/http"
	"proyecto-notas/models"
	"proyecto-notas/storage"
	"strconv"
	"strings"
)

// GET /notes
func GetNotesHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(storage.GetNotes())
}

// POST /notes
func CreateNoteHandler(w http.ResponseWriter, r *http.Request) {
	var note models.Note

	dec := json.NewDecoder(r.Body) // 1. creo el decoder
	err := dec.Decode(&note)       // 2. intento decodificar el JSON en 'note'

	if err != nil { // 3. verifico si hubo error
		http.Error(w, "Error en el body JSON", http.StatusBadRequest)
		return
	}

	// El ID lo asigna storage.AddNote()
	note = storage.AddNote(note)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(note)
}

// GET /notes/{id}
func GetNoteByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/notes/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	note := storage.GetNoteByID(id)
	if note == nil {
		http.Error(w, "Nota no encontrada", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(note)
}

// DELETE /notes/{id}
func DeleteNoteHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/notes/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	if !storage.DeleteNoteByID(id) {
		http.Error(w, "Nota no encontrada", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Eliminado correctamente",
	})

}

// PUT /notes/{id}
func UpdateNoteHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/notes/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var updated models.Note
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		http.Error(w, "Error en el body JSON", http.StatusBadRequest)
		return
	}
	updated.ID = id // mantenemos el mismo ID

	if !storage.PutNoteByID(id, updated) {
		http.Error(w, "Nota no encontrada", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}
