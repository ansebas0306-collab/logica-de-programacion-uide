// Sistema de gestión de gimnasio: registrar, listar, buscar y administrar socios,
// membresías y pagos. Cada módulo vive en su propio paquete.
package main

import (
	"fmt"
	"encoding/json"
	"net/http"
	"gimnasio/membresias"
	"gimnasio/socios"
)

type SocioJSON struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Edad   int    `json:"edad"`
}

func obtenerSocioEjemplo(w http.ResponseWriter, r *http.Request) {
	socio := SocioJSON{
		ID:     1,
		Nombre: "Carlos Pérez",
		Edad:   25,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(socio)
}

func main() {

	var repo socios.Repositorio = socios.NuevoRepositorioMemoria()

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
		if err := repo.Registrar(s); err == nil {
			fmt.Printf("Registrado correctamente\n")
		}
	}

	fmt.Println("\n✅ SERVIDOR INICIADO EN http://localhost:8080")
	http.HandleFunc("/api/socioejemplo", obtenerSocioEjemplo)
	errServidor := http.ListenAndServe(":8080", nil)
	if errServidor != nil {
		fmt.Println("❌ Error servidor: ", errServidor)
	}
}
