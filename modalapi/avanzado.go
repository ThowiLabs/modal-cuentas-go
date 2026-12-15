// Funciones avanzadas del cliente de la API de Modal: historial de gasto
// por dia, volumenes con tamano, metricas y registros de apps.
//
// Todo es solo lectura, salvo lo que el llamador decida hacer con el
// resultado. Los RPCs que el SDK de Go no cubre se hacen por gRPC directo
// con el codigo generado del proto que incluye el propio SDK, igual que
// en modalapi.go.
package modalapi

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	modal "github.com/modal-labs/modal-client/go"
	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ResumenCreditoDesde es ResumenCredito para un ciclo que empieza en
// `inicio` (dia 1 del mes en UTC para el ciclo en curso). ResumenCredito
// delega aqui.
func (c *Cliente) ResumenCreditoDesde(ctx context.Context, inicio time.Time) (*Resumen, error) {
	resp, err := c.Stub.WorkspaceBillingSummary(ctx, pb.WorkspaceBillingSummaryRequest_builder{
		StartTimestamp: timestamppb.New(inicio),
	}.Build())
	if err != nil {
		return nil, fmt.Errorf("WorkspaceBillingSummary: %w", err)
	}
	gastado, err := strconv.ParseFloat(resp.GetMeteredCost(), 64)
	if err != nil {
		return nil, fmt.Errorf("el servidor devolvio un gasto no numerico %q: %w", resp.GetMeteredCost(), err)
	}
	cobro, err := strconv.ParseFloat(resp.GetBilledCost(), 64)
	if err != nil {
		return nil, fmt.Errorf("el servidor devolvio un cobro no numerico %q: %w", resp.GetBilledCost(), err)
	}
	res := &Resumen{
		Inicio:    resp.GetStartTimestamp().AsTime(),
		Fin:       resp.GetEndTimestamp().AsTime(),
		Gastado:   gastado,
		CobroReal: cobro,
		Desglose:  map[string]float64{},
		Ajustes:   map[string]float64{},
	}
	for k, v := range resp.GetMeteredCostBreakdown() {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			res.Desglose[k] = f
		}
	}
	for k, v := range resp.GetAdjustments() {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			res.Ajustes[k] = f
		}
		if strings.EqualFold(k, "credits") {
			if f, err := strconv.ParseFloat(v, 64); err == nil && f < 0 {
				res.CreditosAplicados = -f
			}
		}
	}
	return res, nil
}

// GastoDia es el gasto total de una cuenta en un dia.
type GastoDia struct {
	Fecha time.Time // dia en UTC, a las 00:00
	Costo float64
}

// InformeGasto devuelve el gasto por dia entre inicio y fin con el RPC
// WorkspaceBillingReport (stream, resolucion por dia). El informe del
// servidor agrupa por objeto; aqui se suma por dia. Si el servidor no
// acepta la resolucion por dia, devuelve el error tal cual en vez de
// inventar un historial.
func (c *Cliente) InformeGasto(ctx context.Context, inicio, fin time.Time) ([]GastoDia, error) {
	stream, err := c.Stub.WorkspaceBillingReport(ctx, pb.WorkspaceBillingReportRequest_builder{
		StartTimestamp: timestamppb.New(inicio),
		EndTimestamp:   timestamppb.New(fin),
		Resolution:     "d",
	}.Build())
	if err != nil {
		return nil, fmt.Errorf("WorkspaceBillingReport: %w", err)
	}
	porDia := map[string]float64{}
	for {
		item, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("WorkspaceBillingReport: %w", err)
		}
		costo, err := strconv.ParseFloat(item.GetCost(), 64)
		if err != nil {
			continue
		}
		dia := item.GetInterval().AsTime().UTC().Truncate(24 * time.Hour)
		porDia[dia.Format("2006-01-02")] += costo
	}
	var salida []GastoDia
	for fecha, costo := range porDia {
		dia, _ := time.Parse("2006-01-02", fecha)
		salida = append(salida, GastoDia{Fecha: dia, Costo: costo})
	}
	sort.Slice(salida, func(i, j int) bool { return salida[i].Fecha.Before(salida[j].Fecha) })
	return salida, nil
}

// Volumen es un volumen de una cuenta.
type Volumen struct {
	ID     string
	Nombre string
	Creado time.Time
}

// ListarVolumenes devuelve todos los volumenes del entorno con el RPC
// VolumeList, el mismo que usa `modal volume list` en el cliente de
// Python. La API no devuelve el tamano: para eso esta TamanoVolumen.
func (c *Cliente) ListarVolumenes(ctx context.Context) ([]Volumen, error) {
	resp, err := c.Stub.VolumeList(ctx, pb.VolumeListRequest_builder{
		EnvironmentName: c.Entorno,
	}.Build())
	if err != nil {
		return nil, fmt.Errorf("VolumeList: %w", err)
	}
	vols := make([]Volumen, 0, len(resp.GetItems()))
	for _, item := range resp.GetItems() {
		vols = append(vols, Volumen{
			ID:     item.GetVolumeId(),
			Nombre: item.GetLabel(),
			Creado: time.Unix(int64(item.GetCreatedAt()), 0).UTC(),
		})
	}
	sort.Slice(vols, func(i, j int) bool { return vols[i].Nombre < vols[j].Nombre })
	return vols, nil
}

// TamanoVolumen calcula cuanto ocupa un volumen sumando sus archivos con
// el RPC VolumeListFiles (stream, recursivo), el mismo que usa el cliente
// de Python. La API no expone el tamano como campo, asi que no hay forma
// mas directa. Devuelve tambien si el tamano es parcial (se supero el
// limite de entradas).
//
// deuda-tecnica: limite de 100000 entradas; un volumen con mas archivos
// devuelve el tamano parcial con parcial=true, en vez de recorrer sin fin.
func (c *Cliente) TamanoVolumen(ctx context.Context, id string) (uint64, int, bool, error) {
	stream, err := c.Stub.VolumeListFiles(ctx, pb.VolumeListFilesRequest_builder{
		VolumeId:  id,
		Path:      "/",
		Recursive: true,
	}.Build())
	if err != nil {
		return 0, 0, false, fmt.Errorf("VolumeListFiles: %w", err)
	}
	var total uint64
	var archivos int
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return total, archivos, true, fmt.Errorf("VolumeListFiles: %w", err)
		}
		for _, entrada := range resp.GetEntries() {
			archivos++
			if archivos > 100000 {
				return total, archivos, true, nil
			}
			if entrada.GetType() == pb.FileEntry_FILE {
				total += entrada.GetSize()
			}
		}
	}
	return total, archivos, false, nil
}

// EstadisticasApp devuelve las estadisticas de una app en la ventana
// [desde, ahora) con el SDK oficial (App.Stats).
func (c *Cliente) EstadisticasApp(ctx context.Context, idONombre string, desde time.Time) (App, *modal.AppStats, error) {
	app, err := c.BuscarApp(ctx, idONombre)
	if err != nil {
		return App{}, nil, err
	}
	handle, err := c.SDK.Apps.FromName(ctx, app.Nombre, &modal.AppFromNameParams{
		Environment: c.Entorno,
	})
	if err != nil {
		return App{}, nil, fmt.Errorf("no se pudo abrir la app %q: %w", app.Nombre, err)
	}
	stats, err := handle.Stats(ctx, &modal.AppStatsParams{Since: &desde})
	if err != nil {
		return App{}, nil, fmt.Errorf("no se pudieron leer las metricas de la app %q: %w", app.Nombre, err)
	}
	return app, stats, nil
}

// elegirFuncion elige de que funcion leer los registros cuando el
// usuario no indica una: prefiere el servidor web "serve" (el habitual
// en las apps web), si no el primer nombre ordenado, para que la eleccion
// no dependa del orden aleatorio del mapa de metadata.
func elegirFuncion(app App) string {
	candidatos := append(append([]string{}, app.Funciones...), app.Servidores...)
	if len(candidatos) == 0 {
		return ""
	}
	sort.Strings(candidatos)
	for _, nombre := range candidatos {
		if nombre == "serve" {
			return nombre
		}
	}
	return candidatos[0]
}

// Registro es una linea de registro de una funcion.
type Registro struct {
	Fecha   time.Time
	Fuente  string
	Mensaje string
}

// RegistrosApp devuelve los registros de una funcion de la app desde
// `desde`, hasta `limite` lineas (los mas recientes al final). Si
// funcion es "", usa la primera funcion de la app, o su primer servidor
// web si no tiene funciones.
func (c *Cliente) RegistrosApp(ctx context.Context, idONombre, funcion string, desde time.Time, limite int) (App, string, []Registro, error) {
	app, err := c.BuscarApp(ctx, idONombre)
	if err != nil {
		return App{}, "", nil, err
	}
	if funcion == "" {
		funcion = elegirFuncion(app)
		if funcion == "" {
			return App{}, "", nil, fmt.Errorf("la app %q no tiene funciones ni servidores con registros", app.Nombre)
		}
	}
	fn, err := c.SDK.Functions.FromName(ctx, app.Nombre, funcion, &modal.FunctionFromNameParams{
		Environment: c.Entorno,
	})
	if err != nil {
		return App{}, "", nil, fmt.Errorf("no se pudo abrir la funcion %q de la app %q: %w", funcion, app.Nombre, err)
	}
	seq, err := fn.Logs.Fetch(ctx, desde, &modal.FunctionLogFetchParams{})
	if err != nil {
		return App{}, "", nil, fmt.Errorf("no se pudieron leer los registros de %q: %w", funcion, err)
	}
	var salida []Registro
	for entrada, err := range seq {
		if err != nil {
			return App{}, "", nil, fmt.Errorf("leyendo registros de %q: %w", funcion, err)
		}
		salida = append(salida, Registro{Fecha: entrada.Timestamp, Fuente: string(entrada.Source), Mensaje: entrada.Message})
	}
	// Los mas recientes al final; recortar a los ultimos `limite`.
	if limite > 0 && len(salida) > limite {
		salida = salida[len(salida)-limite:]
	}
	return app, funcion, salida, nil
}
