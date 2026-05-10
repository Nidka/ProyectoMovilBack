package delivery

// UsuarioCreateRequest es el cuerpo para crear un usuario.
type UsuarioCreateRequest struct {
	RolID     int16   `json:"rol_id"    binding:"required" example:"1" enums:"1,2,3"`
	Nombres   string  `json:"nombres"   binding:"required" example:"Juan"`
	Apellidos string  `json:"apellidos" binding:"required" example:"Pérez"`
	Correo    string  `json:"correo"    binding:"required,email" example:"juan@uni.edu.pe"`
	Password  string  `json:"password"  binding:"required,min=6" example:"secret123"`
	CodigoUPN string  `json:"codigo_upn,omitempty" example:"U20230001"`
	Facultad  *string `json:"facultad,omitempty"   example:"Ingeniería"`
	Licencia  string  `json:"licencia,omitempty"   example:"LIC-001"`
}
