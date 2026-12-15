// Example: usar modal-cuentas-go como libreria desde otro proyecto.
//
// Lee el token de Modal del entorno y muestra el resumen de credito
// de esa cuenta. No toca ningun archivo de cuentas.
//
//	MODAL_TOKEN_ID=ak-... MODAL_TOKEN_SECRET=as-... go run ./examples/credito
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

func main() {
	tokenID := os.Getenv("MODAL_TOKEN_ID")
	tokenSecret := os.Getenv("MODAL_TOKEN_SECRET")
	if tokenID == "" || tokenSecret == "" {
		fmt.Fprintln(os.Stderr, "faltan MODAL_TOKEN_ID y MODAL_TOKEN_SECRET en el entorno")
		os.Exit(2)
	}
	cliente, err := modalapi.NuevoConToken(context.Background(), tokenID, tokenSecret)
	if err != nil {
		fmt.Fprintln(os.Stderr, "no se pudo conectar a Modal:", err)
		os.Exit(1)
	}
	defer cliente.Cerrar()

	resumen, err := cliente.ResumenCredito(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, "no se pudo leer el credito:", err)
		os.Exit(1)
	}
	fmt.Printf("workspace: %s\n", cliente.Espacio)
	fmt.Printf("gastado: $%.2f  cobro real: $%.2f\n", resumen.Gastado, resumen.CobroReal)
	for concepto, monto := range resumen.Desglose {
		fmt.Printf("  %-18s $%.4f\n", concepto, monto)
	}
}
