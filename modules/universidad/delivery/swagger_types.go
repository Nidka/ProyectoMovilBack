package delivery

// UniversidadCreateRequest es el cuerpo para crear una universidad.
type UniversidadCreateRequest struct {
	Nombre  string  `json:"nombre"  binding:"required" example:"Universidad Nacional"`
	Slug    string  `json:"slug"    binding:"required" example:"uni-nacional"`
	LogoURL *string `json:"logo_url,omitempty"         example:"https://cdn.example.com/logo.png"`
}

// UniversidadOutput es la respuesta de un recurso universidad.
type UniversidadOutput struct {
	ID      string  `json:"id"      example:"550e8400-e29b-41d4-a716-446655440000"`
	Nombre  string  `json:"nombre"  example:"Universidad Nacional"`
	Slug    string  `json:"slug"    example:"uni-nacional"`
	Activa  bool    `json:"activa"  example:"true"`
	LogoURL *string `json:"logo_url,omitempty"`
}
