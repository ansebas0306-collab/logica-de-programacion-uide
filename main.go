// Sistema de gestión de gimnasio: registrar, listar, buscar y administrar socios,
// membresías y pagos. Cada módulo vive en su propio paquete.
package main

import (
	"fmt"
	"time"
	"gimnasio/membresias"
	"gimnasio/pagos"
	"gimnasio/reportes"
	"gimnasio/socios"
)

func main() {
	// Prueba de la interfaz
	socio1 := &Socio{Nombre: "Sebastián", Edad: 20, Correo: "sebastian@gmail.com"}
	empleado1 := &Empleado{Nombre: "Carlos", Cargo: "Administrador", Salario: 450.50}

	var persona MostradorDatos
	persona = socio1
	fmt.Println(persona.MostrarDatos())

	persona = empleado1
	fmt.Println(persona.MostrarDatos())

	// Todo tu código original del gimnasio sigue aquí abajo
	hoy := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)

	var repo socios.Repositorio = socios.NuevoRepositorioMemoria()
	var gestor membresias.Gestor = membresias.NuevoGestor()
	historial := pagos.NuevoHistorial()

	datos := []struct {
		id     int
		nombre string
		edad   int
		plan   membresias.Tipo
	}{
		{1, "Carlos Pérez", 25, membresias.Mensual},
		{2, "María Gómez", 30, membresias.Anual},
	}

	for _, d := range datos {
		s, err := socios.NuevoSocio(d.id, d.nombre, d.edad)
		if err != nil {
			fmt.Printf("Error al crear socio: %v\n", err)
			continue
		}
		if err := repo.Registrar(s); err != nil {
			fmt.Printf("Error al registrar: %v\n", err)
			continue
		}
	}

	for _, d := range datos {
		m, _ := gestor.Nueva(d.id, d.plan, hoy)
		gestor.Asignar(m)
		precio, _ := gestor.Precio(d.plan)
		if p, err := pagos.NuevoPago(d.id, precio, hoy, "Membresía "+string(d.plan)); err == nil {
			historial.Registrar(p)
		}
	}

	reportes.Listado(repo, gestor, hoy)

	if s, err := repo.Buscar(1); err == nil {
		fmt.Printf("\n[OK] Miembro encontrado: %s\n", s.Nombre())
	}

	if _, err := repo.Buscar(99); err == nil {
		fmt.Printf("[ERROR] %v\n", err)
	}

	if _, err := socios.NuevoSocio(3, "", 20); err != nil {
		fmt.Printf("[ERROR] %v\n", err)
	}

	if dup, err := socios.NuevoSocio(1, "Repetido", 40); err == nil {
		if err := repo.Registrar(dup); err != nil {
			fmt.Printf("[ERROR] %v\n", err)
		}
	}

	if _, err := pagos.NuevoPago(1, -5, hoy, "x"); err != nil {
		fmt.Printf("[ERROR] %v\n", err)
	}

	fmt.Println("\n=== Próximos a vencer en 45 días ===")
	for _, m := range gestor.PorVencer(hoy, 45) {
		fmt.Printf("Socio ID %d → vence el %s\n", m.SocioID(), m.Vencimiento().Format("02/01/2006"))
	}

	if m, err := gestor.Obtener(1); err == nil {
		m.Renovar(hoy)
		fmt.Printf("\nMembresía renovada. Nuevo vencimiento: %s\n", m.Vencimiento().Format("02/01/2006"))
		precio, _ := gestor.Precio(m.Tipo())
		if p, _ := pagos.NuevoPago(1, precio, hoy, "Renovación"); err == nil {
			historial.Registrar(p)
		}
	}

	if s, err := repo.Buscar(2); err == nil {
		s.Desactivar()
		fmt.Printf("\nSocio desactivado: %s (activo: %t)\n", s.Nombre(), s.Activo())
	}

	fmt.Printf("\nPagos del socio 1: %d\n", len(historial.PorSocio(1)))
	fmt.Printf("Total ingresos: %.2f\n", historial.TotalIngresos())
}
