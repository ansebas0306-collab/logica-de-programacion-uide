package main

import "fmt"

type MostradorDatos interface {
	MostrarDatos() string
}

type Socio struct {
	Nombre string
	Edad   int
	Correo string
}

func (s *Socio) MostrarDatos() string {
	return fmt.Sprintf("👤 SOCIO | Nombre: %s | Edad: %d | Correo: %s", s.Nombre, s.Edad, s.Correo)
}

func (s *Socio) SetNombre(nuevoNombre string) error {
	if nuevoNombre == "" {
		return fmt.Errorf("❌ El nombre no puede estar vacío")
	}
	s.Nombre = nuevoNombre
	return nil
}

func (s *Socio) SetEdad(nuevaEdad int) error {
	if nuevaEdad <= 0 {
		return fmt.Errorf("❌ La edad debe ser mayor a cero")
	}
	s.Edad = nuevaEdad
	return nil
}

type Empleado struct {
	Nombre  string
	Cargo   string
	Salario float64
}

func (e *Empleado) MostrarDatos() string {
	return fmt.Sprintf("🧑‍💼 EMPLEADO | Nombre: %s | Cargo: %s | Salario: %.2f", e.Nombre, e.Cargo, e.Salario)
}
