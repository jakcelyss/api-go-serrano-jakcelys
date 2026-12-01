package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Medicamento struct {
	ID       int     `json:"id"`
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Cantidad int     `json:"cantidad"`
	Precio   float64 `json:"precio"`
}

var medicamentos = []Medicamento{
	{ID: 1, Codigo: "PAR-500", Nombre: "Paracetamol 500mg", Cantidad: 120, Precio: 0.50},
	{ID: 2, Codigo: "IBU-400", Nombre: "Ibuprofeno 400mg", Cantidad: 80, Precio: 0.75},
	{ID: 3, Codigo: "AMO-875", Nombre: "Amoxicilina 875mg", Cantidad: 45, Precio: 1.20},
	{ID: 4, Codigo: "LOR-10", Nombre: "Loratadina 10mg", Cantidad: 60, Precio: 0.35},
}

func recursosHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	
	if err := json.NewEncoder(w).Encode(medicamentos); err != nil {
		http.Error(w, "Error al generar el JSON", http.StatusInternalServerError)
	}
}

func main() {
	
	http.HandleFunc("/recursos", recursosHandler)

	fmt.Println("Servidor corriendo en http://localhost:8080")
	fmt.Println("Endpoint disponible: http://localhost:8080/recursos")

	
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}