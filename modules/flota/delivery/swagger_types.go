package delivery

// FlotaCreateRequest es el cuerpo para crear una unidad de transporte.
type FlotaCreateRequest struct {
	Numero    string `json:"numero"    binding:"required" example:"Bus-001"`
	Placa     string `json:"placa"     binding:"required" example:"ABC-123"`
	Capacidad int16  `json:"capacidad" binding:"required,min=1" example:"40"`
}

// FlotaUpdateRequest es el cuerpo para actualizar una unidad de transporte.
type FlotaUpdateRequest struct {
	Numero    string `json:"numero"    binding:"required" example:"Bus-001"`
	Placa     string `json:"placa"     binding:"required" example:"ABC-123"`
	Capacidad int16  `json:"capacidad" binding:"required,min=1" example:"40"`
	Activa    bool   `json:"activa"    example:"true"`
}
