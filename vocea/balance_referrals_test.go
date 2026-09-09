package vocea

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// El panel de referidos se sirve en GET /balance/referrals, sin paginar: llega
// la lista entera junto al total ganado y el porcentaje de comisión vigente,
// que el backend lee de configuración y puede cambiar sin avisar al SDK.
func TestBalanceReferralsLlamaALaRutaYDecodificaElPanel(t *testing.T) {
	var metodo, ruta, consulta, autorizacion string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta, consulta = r.Method, r.URL.Path, r.URL.RawQuery
		autorizacion = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"items":[{
				"refereeId":"usr-1","refereeEmail":"ana@example.com","refereeName":"Ana",
				"totalUsd":2.4056875,"latestStatus":"active",
				"latestDate":"2026-03-04T09:00:00.000Z","hasPurchased":true
			}],
			"totalEarned":2.4056875,
			"referralPercentage":10
		}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	panel, err := c.Balance.Referrals(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/balance/referrals" {
		t.Errorf("ruta = %q, se esperaba /balance/referrals", ruta)
	}
	if consulta != "" {
		t.Errorf("query = %q, se esperaba ninguna: el panel no se pagina", consulta)
	}
	if autorizacion != "Bearer vca_test" {
		t.Errorf("Authorization = %q, se esperaba Bearer vca_test", autorizacion)
	}
	if panel.TotalEarned != 2.4056875 {
		t.Errorf("TotalEarned = %v, se esperaba 2.4056875 sin pérdida de precisión", panel.TotalEarned)
	}
	if panel.ReferralPercentage != 10 {
		t.Errorf("ReferralPercentage = %v, se esperaba 10", panel.ReferralPercentage)
	}
	if len(panel.Items) != 1 {
		t.Fatalf("items = %d, se esperaba 1", len(panel.Items))
	}
	ref := panel.Items[0]
	if ref.RefereeID != "usr-1" {
		t.Errorf("RefereeID = %q, se esperaba usr-1", ref.RefereeID)
	}
	if ref.RefereeEmail != "ana@example.com" {
		t.Errorf("RefereeEmail = %q, se esperaba ana@example.com", ref.RefereeEmail)
	}
	if ref.RefereeName != "Ana" {
		t.Errorf("RefereeName = %q, se esperaba Ana", ref.RefereeName)
	}
	if ref.TotalUsd != 2.4056875 {
		t.Errorf("TotalUsd = %v, se esperaba 2.4056875 como número", ref.TotalUsd)
	}
	if ref.LatestStatus == nil || *ref.LatestStatus != "active" {
		t.Errorf("LatestStatus = %v, se esperaba active", ref.LatestStatus)
	}
	if ref.LatestDate != "2026-03-04T09:00:00.000Z" {
		t.Errorf("LatestDate = %q, se esperaba la fecha del backend", ref.LatestDate)
	}
	if !ref.HasPurchased {
		t.Error("HasPurchased = false, se esperaba true")
	}
}

// Un referido recién registrado que aún no ha comprado nada llega con
// latestStatus y latestDate a null. Es el caso más frecuente del panel: el
// campo tiene que ser puntero, porque "" no distingue "sin compras" de un
// estado vacío, y un null no puede tumbar la deserialización de la lista.
func TestBalanceReferralsAceptaLatestStatusNuloEnElReferidoSinCompras(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"items":[
				{"refereeId":"usr-nuevo","refereeEmail":"bea@example.com","refereeName":"Bea",
				 "totalUsd":0,"latestStatus":null,"latestDate":null,"hasPurchased":false},
				{"refereeId":"usr-1","refereeEmail":"ana@example.com","refereeName":"Ana",
				 "totalUsd":2.4056875,"latestStatus":"reversed",
				 "latestDate":"2026-03-04T09:00:00.000Z","hasPurchased":true}
			],
			"totalEarned":0,
			"referralPercentage":10
		}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	panel, err := c.Balance.Referrals(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: un latestStatus nulo no debe romper la respuesta: %v", err)
	}
	if len(panel.Items) != 2 {
		t.Fatalf("items = %d, se esperaban 2", len(panel.Items))
	}
	nuevo := panel.Items[0]
	if nuevo.LatestStatus != nil {
		t.Errorf("LatestStatus = %q, se esperaba nil para un referido sin compras", *nuevo.LatestStatus)
	}
	if nuevo.LatestDate != "" {
		t.Errorf("LatestDate = %q, se esperaba vacía para un referido sin compras", nuevo.LatestDate)
	}
	if nuevo.HasPurchased {
		t.Error("HasPurchased = true, se esperaba false para un referido sin compras")
	}
	if nuevo.TotalUsd != 0 {
		t.Errorf("TotalUsd = %v, se esperaba 0", nuevo.TotalUsd)
	}
	// El referido que sí compró y luego devolvió sigue trayendo su estado.
	if panel.Items[1].LatestStatus == nil || *panel.Items[1].LatestStatus != "reversed" {
		t.Errorf("LatestStatus = %v, se esperaba reversed", panel.Items[1].LatestStatus)
	}
}

// El detalle de un referido cuelga de su ID en la ruta, no de una query: el
// ID viaja en /balance/referrals/{refereeId}. Las comisiones son decimales de
// cuatro o más cifras porque salen de un porcentaje sobre la recarga.
func TestBalanceReferralHistoryUsaElIDEnLaRutaYDecodificaLasComisiones(t *testing.T) {
	var metodo, ruta, consulta string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta, consulta = r.Method, r.URL.Path, r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"refereeId":"usr-1","refereeEmail":"ana@example.com","refereeName":"Ana",
			"transactions":[
				{"id":"com-1","date":"2026-03-04T09:00:00.000Z","commissionUsd":0.5507125,
				 "status":"active","orderId":"ord-99"},
				{"id":"com-2","date":"2026-03-01T09:00:00.000Z","commissionUsd":1.8549750,
				 "status":"reversed","orderId":null}
			]
		}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	historial, err := c.Balance.ReferralHistory(context.Background(), "usr-1")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/balance/referrals/usr-1" {
		t.Errorf("ruta = %q, se esperaba /balance/referrals/usr-1", ruta)
	}
	if consulta != "" {
		t.Errorf("query = %q, se esperaba ninguna: el ID va en la ruta", consulta)
	}
	if historial.RefereeID != "usr-1" {
		t.Errorf("RefereeID = %q, se esperaba usr-1", historial.RefereeID)
	}
	if historial.RefereeEmail != "ana@example.com" {
		t.Errorf("RefereeEmail = %q, se esperaba ana@example.com", historial.RefereeEmail)
	}
	if historial.RefereeName != "Ana" {
		t.Errorf("RefereeName = %q, se esperaba Ana", historial.RefereeName)
	}
	if len(historial.Transactions) != 2 {
		t.Fatalf("transactions = %d, se esperaban 2", len(historial.Transactions))
	}
	com := historial.Transactions[0]
	if com.ID != "com-1" {
		t.Errorf("ID = %q, se esperaba com-1", com.ID)
	}
	if com.Date != "2026-03-04T09:00:00.000Z" {
		t.Errorf("Date = %q, se esperaba la fecha del backend", com.Date)
	}
	if com.CommissionUsd != 0.5507125 {
		t.Errorf("CommissionUsd = %v, se esperaba 0.5507125 sin pérdida de precisión", com.CommissionUsd)
	}
	if com.Status != "active" {
		t.Errorf("Status = %q, se esperaba active", com.Status)
	}
	if com.OrderID == nil || *com.OrderID != "ord-99" {
		t.Errorf("OrderID = %v, se esperaba ord-99", com.OrderID)
	}
	// Una comisión revertida puede haber perdido el pedido asociado: orderId
	// nulo tiene que llegar como puntero nil, no como cadena vacía indistinguible.
	revertida := historial.Transactions[1]
	if revertida.OrderID != nil {
		t.Errorf("OrderID = %q, se esperaba nil cuando el movimiento no tiene pedido", *revertida.OrderID)
	}
	if revertida.CommissionUsd != 1.854975 {
		t.Errorf("CommissionUsd = %v, se esperaba 1.854975", revertida.CommissionUsd)
	}
	if revertida.Status != "reversed" {
		t.Errorf("Status = %q, se esperaba reversed", revertida.Status)
	}
}

// Pedir el historial de alguien que no es referido tuyo devuelve 404, no una
// lista vacía: el backend no confirma la existencia de usuarios ajenos. El SDK
// lo propaga como *APIError para que el llamante distinga ese caso.
func TestBalanceReferralHistoryPropagaEl404DelReferidoAjeno(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "Referido no encontrado"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	_, err := c.Balance.ReferralHistory(context.Background(), "usr-ajeno")
	if err == nil {
		t.Fatal("se esperaba error y no hubo ninguno")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, se esperaba 404", apiErr.StatusCode)
	}
	if apiErr.Body["message"] != "Referido no encontrado" {
		t.Errorf("mensaje = %v, se esperaba el cuerpo íntegro de la API", apiErr.Body["message"])
	}
}
