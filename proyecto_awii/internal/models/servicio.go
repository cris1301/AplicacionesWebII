package models

type Servicio struct {
	ID           uint    `json:"id"`
	TipoServicio string  `json:"tipo_servicio"`
	Descripcion  string  `json:"descripcion"`
	Costo        float64 `json:"costo"`
	TurnoID      uint    `json:"turno_id"`
}
