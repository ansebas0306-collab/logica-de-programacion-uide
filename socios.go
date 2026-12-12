package socios

import (
	"errors"
	"fmt"
)

type Socio struct {
	id     int
	nombre string
	edad   int
	activo bool
}

func (s *Socio) ID() int        { return s.id }
func (s *Socio) Nombre() string { return s.nombre }
func (s *Socio) Edad() int      { return s.edad }
func (s *Socio) Activo() bool   { return s.activo }
func (s *Socio) Desactivar()   { s.activo = false }
func (s *Socio) Activar()      { s.activo = true }

type Repositorio interface {
	Registrar(s *Socio) error
	Buscar(id int) (*Socio, error)
}

type RepositorioMemoria struct {
	socios map[int]*Socio
}

func NuevoRepositorioMemoria() *RepositorioMemoria {
	return &RepositorioMemoria{
		socios: make(map[int]*Socio),
	}
}

func (r *RepositorioMemoria) Registrar(s *Socio) error {
	if s.nombre == "" {
		return errors.New("el nombre no puede estar vacío")
	}
	if _, existe := r.socios[s.id]; existe {
		return errors.New("el ID ya está registrado")
	}
	r.socios[s.id] = s
	return nil
}

func (r *RepositorioMemoria) Buscar(id int) (*Socio, error) {
	s, existe := r.socios[id]
	if !existe {
		return nil, fmt.Errorf("socio con ID %d no encontrado", id)
	}
	return s, nil
}

func NuevoSocio(id int, nombre string, edad int) (*Socio, error) {
	if nombre == "" {
		return nil, errors.New("el nombre es obligatorio")
	}
	if edad <= 0 {
		return nil, errors.New("la edad debe ser mayor a 0")
	}
	return &Socio{
		id:     id,
		nombre: nombre,
		edad:   edad,
		activo: true,
	}, nil
}