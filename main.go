package main

import (
	"fmt"
	"log"
	"net/http"
	"proyecto-notas/handlers"
)

func main() {
	// Rutas principales
	http.HandleFunc("/notes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetNotesHandler(w, r)
		case http.MethodPost:
			handlers.CreateNoteHandler(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	})

	// Rutas con ID
	http.HandleFunc("/notes/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetNoteByIDHandler(w, r)
		case http.MethodDelete:
			handlers.DeleteNoteHandler(w, r)
		case http.MethodPut:
			handlers.UpdateNoteHandler(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	})

	// Arrancar servidor
	fmt.Println("Servidor escuchando en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
