package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"proyecto_awii/internal/models"
	"proyecto_awii/internal/storage"

	"github.com/go-chi/chi/v5"
)

func CreateTurno(w http.ResponseWriter, r *http.Request) {

	var turno models.Turno

	err := json.NewDecoder(r.Body).Decode(&turno)
	if err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	turno.ID = uint(len(storage.Turnos) + 1)

	storage.Turnos = append(storage.Turnos, turno)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(turno)
}

func GetTurnos(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(storage.Turnos)
}

func GetTurno(w http.ResponseWriter, r *http.Request) {

	idParam := chi.URLParam(r, "id")

	id, _ := strconv.Atoi(idParam)

	for _, turno := range storage.Turnos {

		if int(turno.ID) == id {

			json.NewEncoder(w).Encode(turno)
			return
		}
	}

	http.Error(w, "Turno no encontrado", http.StatusNotFound)
}

func UpdateTurno(w http.ResponseWriter, r *http.Request) {

	idParam := chi.URLParam(r, "id")

	id, _ := strconv.Atoi(idParam)

	var turnoActualizado models.Turno

	err := json.NewDecoder(r.Body).Decode(&turnoActualizado)

	if err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	for i, turno := range storage.Turnos {

		if int(turno.ID) == id {

			turnoActualizado.ID = turno.ID

			storage.Turnos[i] = turnoActualizado

			json.NewEncoder(w).Encode(turnoActualizado)
			return
		}
	}

	http.Error(w, "Turno no encontrado", http.StatusNotFound)
}

func DeleteTurno(w http.ResponseWriter, r *http.Request) {

	idParam := chi.URLParam(r, "id")

	id, _ := strconv.Atoi(idParam)

	for i, turno := range storage.Turnos {

		if int(turno.ID) == id {

			storage.Turnos = append(
				storage.Turnos[:i],
				storage.Turnos[i+1:]...,
			)

			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(
				map[string]string{
					"mensaje": "Turno eliminado",
				},
			)

			return
		}
	}

	http.Error(w, "Turno no encontrado", http.StatusNotFound)
}
