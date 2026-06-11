package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"proyecto_awii/internal/models"
	"proyecto_awii/internal/storage"

	"github.com/go-chi/chi/v5"
)

func CreateServicio(w http.ResponseWriter, r *http.Request) {

	var servicio models.Servicio

	err := json.NewDecoder(r.Body).Decode(&servicio)
	if err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	servicio.ID = uint(len(storage.Servicios) + 1)

	storage.Servicios = append(storage.Servicios, servicio)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(servicio)
}

func GetServicios(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(storage.Servicios)
}

func GetServicio(w http.ResponseWriter, r *http.Request) {

	idParam := chi.URLParam(r, "id")

	id, _ := strconv.Atoi(idParam)

	for _, servicio := range storage.Servicios {

		if int(servicio.ID) == id {

			json.NewEncoder(w).Encode(servicio)
			return
		}
	}

	http.Error(w, "Servicio no encontrado", http.StatusNotFound)
}

func UpdateServicio(w http.ResponseWriter, r *http.Request) {

	idParam := chi.URLParam(r, "id")

	id, _ := strconv.Atoi(idParam)

	var servicioActualizado models.Servicio

	err := json.NewDecoder(r.Body).Decode(&servicioActualizado)

	if err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	for i, servicio := range storage.Servicios {

		if int(servicio.ID) == id {

			servicioActualizado.ID = servicio.ID

			storage.Servicios[i] = servicioActualizado

			json.NewEncoder(w).Encode(servicioActualizado)
			return
		}
	}

	http.Error(w, "Servicio no encontrado", http.StatusNotFound)
}

func DeleteServicio(w http.ResponseWriter, r *http.Request) {

	idParam := chi.URLParam(r, "id")

	id, _ := strconv.Atoi(idParam)

	for i, servicio := range storage.Servicios {

		if int(servicio.ID) == id {

			storage.Servicios = append(
				storage.Servicios[:i],
				storage.Servicios[i+1:]...,
			)

			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(
				map[string]string{
					"mensaje": "Servicio eliminado",
				},
			)

			return
		}
	}

	http.Error(w, "Servicio no encontrado", http.StatusNotFound)
}
