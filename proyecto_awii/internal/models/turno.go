package models

type Turno struct {
	ID               uint   `json:"id"`
	ClienteNombre    string `json:"cliente_nombre"`
	Vehiculo         string `json:"vehiculo"`
	Fecha            string `json:"fecha"`
	Estado           string `json:"estado"`
	DuracionEstimada int    `json:"duracion_estimada"`
	TallerID         uint   `json:"taller_id"`
}
