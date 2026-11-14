package main

import (
	"fmt"
)

type Miembro struct {
	ID          int
	Nombre      string
	Edad        int
	Membresia   string
	Vencimiento string
}

func RegistrarMiembro(miembros []Miembro, nuevo Miembro) []Miembro {
	return append(miembros, nuevo)
}

func BuscarMiembro(miembros []Miembro, id int) (*Miembro, bool) {
	for i := range miembros {
		if miembros[i].ID == id {
			return &miembros[i], true
		}
	}
	return nil, false
}

func MostrarTodos(miembros []Miembro) {
	fmt.Println("\n=== LISTA DE MIEMBROS ===")
	for _, m := range miembros {
		fmt.Printf("ID: %d | Nombre: %s | Edad: %d | Membresía: %s | Vence: %s\n",
			m.ID, m.Nombre, m.Edad, m.Membresia, m.Vencimiento)
	}
}

func main() {
	var miembros []Miembro

	miembros = RegistrarMiembro(miembros, Miembro{
		ID:          1,
		Nombre:      "Carlos Pérez",
		Edad:        25,
		Membresia:   "Mensual",
		Vencimiento: "30/11/2026",
	})

	miembros = RegistrarMiembro(miembros, Miembro{
		ID:          2,
		Nombre:      "María Gómez",
		Edad:        30,
		Membresia:   "Anual",
		Vencimiento: "14/11/2027",
	})

	MostrarTodos(miembros)

	buscarID := 1
	encontrado, ok := BuscarMiembro(miembros, buscarID)
	if ok {
		fmt.Printf("\n✅ Miembro encontrado: %s\n", encontrado.Nombre)
	} else {
		fmt.Println("\n❌ Miembro no encontrado")
	}
}
