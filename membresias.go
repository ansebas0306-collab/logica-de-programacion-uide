package membresias

import (
	"errors"
	"time"
)

type Tipo string

const (
	Mensual Tipo = "Mensual"
	Anual   Tipo = "Anual"
)

type Membresia interface {
	SocioID() int
	Tipo() Tipo
	FechaInicio() time.Time
	FechaVencimiento() time.Time
	Renovar(hoy time.Time) error
	Vencimiento() time.Time
}

type membresia struct {
	socioID       int
	tipo          Tipo
	fechaInicio   time.Time
	fechaVencimiento time.Time
}

func (m *membresia) SocioID() int                 { return m.socioID }
func (m *membresia) Tipo() Tipo                   { return m.tipo }
func (m *membresia) FechaInicio() time.Time       { return m.fechaInicio }
func (m *membresia) FechaVencimiento() time.Time  { return m.fechaVencimiento }
func (m *membresia) Vencimiento() time.Time       { return m.fechaVencimiento }

func (m *membresia) Renovar(hoy time.Time) error {
	var duracion time.Duration
	switch m.tipo {
	case Mensual:
		duracion = 30 * 24 * time.Hour
	case Anual:
		duracion = 365 * 24 * time.Hour
	default:
		return errors.New("tipo de membresía inválido")
	}
	m.fechaVencimiento = hoy.Add(duracion)
	return nil
}

type Gestor interface {
	Nueva(socioID int, tipo Tipo, hoy time.Time) (Membresia, error)
	Asignar(m Membresia) error
	Precio(tipo Tipo) (float64, error)
	Obtener(socioID int) (Membresia, error)
	PorVencer(hoy time.Time, dias int) []Membresia
}

type gestor struct {
	membresias map[int]Membresia
}

func NuevoGestor() Gestor {
	return &gestor{
		membresias: make(map[int]Membresia),
	}
}

func (g *gestor) Nueva(socioID int, tipo Tipo, hoy time.Time) (Membresia, error) {
	var duracion time.Duration
	switch tipo {
	case Mensual:
		duracion = 30 * 24 * time.Hour
	case Anual:
		duracion = 365 * 24 * time.Hour
	default:
		return nil, errors.New("tipo de membresía no válido")
	}
	return &membresia{
		socioID:           socioID,
		tipo:              tipo,
		fechaInicio:       hoy,
		fechaVencimiento:  hoy.Add(duracion),
	}, nil
}

func (g *gestor) Asignar(m Membresia) error {
	g.membresias[m.SocioID()] = m
	return nil
}

func (g *gestor) Precio(tipo Tipo) (float64, error) {
	switch tipo {
	case Mensual:
		return 35.50, nil
	case Anual:
		return 300.00, nil
	default:
		return 0, errors.New("tipo de membresía desconocido")
	}
}

func (g *gestor) Obtener(socioID int) (Membresia, error) {
	m, existe := g.membresias[socioID]
	if !existe {
		return nil, errors.New("membresía no encontrada")
	}
	return m, nil
}

func (g *gestor) PorVencer(hoy time.Time, dias int) []Membresia {
	var resultado []Membresia
	limite := hoy.AddDate(0, 0, dias)
	for _, m := range g.membresias {
		if m.Vencimiento().After(hoy) && m.Vencimiento().Before(limite) {
			resultado = append(resultado, m)
		}
	}
	return resultado
}