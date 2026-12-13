package main

import (
	"encoding/json"
	"fmt"
	"net/http"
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
	http.HandleFunc("/api/socioejemplo", obtenerSocioEjemplo)
	fmt.Println("✅ Servidor corriendo en http://localhost:8080/api/socioejemplo")
	http.ListenAndServe(":8080", nil)
}