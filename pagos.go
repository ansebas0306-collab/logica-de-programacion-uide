package pagos

import (
	"errors"
	"fmt"
	"time"
)

type Pago struct {
	id          int
	socioID     int
	monto       float64
	descripcion string
	fecha       time.Time
}

type Historial interface {
	Registrar(p *Pago) error
	PorSocio(socioID int) []*Pago
	TotalIngresos() float64
}

type historial struct {
	pagos []*Pago
}

func NuevoHistorial() Historial {
	return &historial{
		pagos: []*Pago{},
	}
}

func (h *historial) Registrar(p *Pago) error {
	if p.monto <= 0 {
		return errors.New("el monto debe ser mayor a 0")
	}
	h.pagos = append(h.pagos, p)
	return nil
}

func (h *historial) PorSocio(socioID int) []*Pago {
	var resultado []*Pago
	for _, p := range h.pagos {
		if p.socioID == socioID {
			resultado = append(resultado, p)
		}
	}
	return resultado
}

func (h *historial) TotalIngresos() float64 {
	var total float64
	for _, p := range h.pagos {
		total += p.monto
	}
	return total
}

func NuevoPago(socioID int, monto float64, fecha time.Time, descripcion string) (*Pago, error) {
	if monto <= 0 {
		return nil, fmt.Errorf("monto inválido: %.2f", monto)
	}
	return &Pago{
		id:          len(historial{}.pagos) + 1,
		socioID:     socioID,
		monto:       monto,
		descripcion: descripcion,
		fecha:       fecha,
	}, nil
}