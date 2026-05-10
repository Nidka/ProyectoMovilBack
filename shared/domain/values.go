// Package domain contiene value objects compartidos entre todos los módulos.
// Ningún módulo debe tener dependencias circulares; este paquete es la única
// fuente de verdad para tipos primitivos del negocio.
package domain

// RolID identifica el rol de un usuario dentro del sistema.
type RolID int16

const (
	RolEstudiante    RolID = 1
	RolConductor     RolID = 2
	RolAdministrador RolID = 3
)

// Plataforma de dispositivo push.
type Plataforma string

const (
	PlataformaAndroid Plataforma = "android"
	PlataformaIOS     Plataforma = "ios"
)

// EventoAuditoria cataloga los eventos registrables en el log de auditoría.
type EventoAuditoria string

const (
	EventoExcesoVelocidad  EventoAuditoria = "exceso_velocidad"
	EventoDesvioRuta       EventoAuditoria = "desvio_ruta"
	EventoParadaOmitida    EventoAuditoria = "parada_omitida"
	EventoGeofencingAlerta EventoAuditoria = "geofencing_alerta"
	EventoJornadaInicio    EventoAuditoria = "jornada_inicio"
	EventoJornadaFin       EventoAuditoria = "jornada_fin"
)

// TipoRegistro indica si un registro de servicio es llegada o salida.
type TipoRegistro string

const (
	TipoLlegada TipoRegistro = "llegada"
	TipoSalida  TipoRegistro = "salida"
)

// MetodoRegistro indica cómo se detectó el evento de parada.
type MetodoRegistro string

const (
	MetodoGeofence MetodoRegistro = "geofence"
	MetodoManual   MetodoRegistro = "manual"
)
