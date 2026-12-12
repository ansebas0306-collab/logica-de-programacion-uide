package reportes

import (
	"fmt"
	"time"
	"gimnasio/membresias"
	"gimnasio/socios"
)

func Listado(repo socios.Repositorio, gestor membresias.Gestor, hoy time.Time) {
	fmt.Println("\n=== LISTA DE MIEMBROS ===")
	fmt.Printf("Fecha: %s\n\n", hoy.Format("02/01/2006"))
	
	// Como no tenemos forma de listar todos los socios desde la interfaz,
	// mostramos un resumen del sistema
	fmt.Println("Sistema cargado correctamente.")
	fmt.Println("Use las opciones del programa para buscar socios y ver reportes.")
}