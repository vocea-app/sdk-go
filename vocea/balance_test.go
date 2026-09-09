package vocea

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
)

// Las claves de saldo que sirve el backend son balance, balanceEarned,
// balanceEarnedTotal y balanceConsumed. Este test fija las etiquetas JSON:
// si alguien reintroduce las viejas, el campo se queda a cero y falla.
func TestLasEtiquetasJSONDeSaldoSonLasNuevas(t *testing.T) {
	t.Run("UsdBalance lee balance", func(t *testing.T) {
		var saldo UsdBalance
		if err := json.Unmarshal([]byte(`{"balance":10.42544375}`), &saldo); err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if saldo.Balance != 10.42544375 {
			t.Errorf("Balance = %v, se esperaba 10.42544375", saldo.Balance)
		}
	})

	t.Run("Voice lee balanceEarnedTotal", func(t *testing.T) {
		var voz Voice
		if err := json.Unmarshal([]byte(`{"id":"v1","balanceEarnedTotal":12.5}`), &voz); err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if voz.BalanceEarnedTotal != 12.5 {
			t.Errorf("BalanceEarnedTotal = %v, se esperaba 12.5", voz.BalanceEarnedTotal)
		}
	})

	t.Run("VoiceEarnings lee balanceEarned y balanceEarnedTotal", func(t *testing.T) {
		var ganancias VoiceEarnings
		payload := `{"earnings":[{"month":"2026-03-01","balanceEarned":3.2}],"balanceEarnedTotal":12.5,"timesUsed":47}`
		if err := json.Unmarshal([]byte(payload), &ganancias); err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(ganancias.Earnings) != 1 || ganancias.Earnings[0].BalanceEarned != 3.2 {
			t.Errorf("Earnings = %+v, se esperaba un mes con 3.2", ganancias.Earnings)
		}
		if ganancias.BalanceEarnedTotal != 12.5 {
			t.Errorf("BalanceEarnedTotal = %v, se esperaba 12.5", ganancias.BalanceEarnedTotal)
		}
	})

	t.Run("TranscribeResult lee balanceConsumed", func(t *testing.T) {
		var res TranscribeResult
		if err := json.Unmarshal([]byte(`{"transcript":"hola","balanceConsumed":0.0001875}`), &res); err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if res.BalanceConsumed != 0.0001875 {
			t.Errorf("BalanceConsumed = %v, se esperaba 0.0001875", res.BalanceConsumed)
		}
	})
}

// La transcripción sube el audio como multipart bajo el campo "audio" y
// devuelve el saldo consumido en balanceConsumed.
func TestSttTranscribeEnviaElAudioYLeeElSaldoConsumido(t *testing.T) {
	var metodo, ruta, idioma, campo, nombreArchivo, contenido string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta, idioma = r.Method, r.URL.Path, r.URL.Query().Get("language")
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("el cuerpo no es multipart válido: %v", err)
			return
		}
		for nombre, archivos := range r.MultipartForm.File {
			campo = nombre
			if len(archivos) > 0 {
				nombreArchivo = archivos[0].Filename
				contenido = leerAdjunto(t, archivos[0])
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"transcript":"hola","characterCount":4,"balanceConsumed":0.0001875,"durationMs":120}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	res, err := c.Stt.Transcribe(context.Background(), strings.NewReader("audio-crudo"), "grabacion.mp3", "en-US")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/stt/transcribe" {
		t.Errorf("ruta = %q, se esperaba /stt/transcribe", ruta)
	}
	if idioma != "en-US" {
		t.Errorf("language = %q, se esperaba en-US", idioma)
	}
	if campo != "audio" {
		t.Errorf("campo del archivo = %q, se esperaba audio", campo)
	}
	if nombreArchivo != "grabacion.mp3" {
		t.Errorf("nombre del archivo = %q, se esperaba grabacion.mp3", nombreArchivo)
	}
	if contenido != "audio-crudo" {
		t.Errorf("contenido = %q, se esperaba audio-crudo", contenido)
	}
	if res.BalanceConsumed != 0.0001875 {
		t.Errorf("BalanceConsumed = %v, se esperaba 0.0001875", res.BalanceConsumed)
	}
}

// leerAdjunto devuelve el contenido de un archivo recibido en un formulario.
func leerAdjunto(t *testing.T, fh *multipart.FileHeader) string {
	t.Helper()
	f, err := fh.Open()
	if err != nil {
		t.Fatalf("no se pudo abrir el adjunto: %v", err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatalf("no se pudo leer el adjunto: %v", err)
	}
	return string(b)
}

// Los paquetes se sirven en GET /balance/packages y llegan como array, no
// paginados. priceUsd viaja como número porque el backend aplica
// decimalTransformer a todas sus columnas DECIMAL.
func TestBalanceListPackagesLlamaALaRutaCorrecta(t *testing.T) {
	var metodo, ruta, consulta string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta, consulta = r.Method, r.URL.Path, r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"id":"paq-1","name":"Starter","priceUsd":5.5,"isActive":true,"lemonsqueezyVariantId":"var-1","createdAt":"2026-03-01T10:00:00.000Z"},
			{"id":"paq-2","name":"Pro","priceUsd":20,"isActive":true,"lemonsqueezyVariantId":null,"createdAt":"2026-03-02T10:00:00.000Z"}
		]`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	paquetes, err := c.Balance.ListPackages(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/balance/packages" {
		t.Errorf("ruta = %q, se esperaba /balance/packages", ruta)
	}
	if consulta != "" {
		t.Errorf("query = %q, se esperaba ninguna", consulta)
	}
	if len(paquetes) != 2 {
		t.Fatalf("paquetes = %d, se esperaban 2", len(paquetes))
	}
	if paquetes[0].ID != "paq-1" || paquetes[0].Name != "Starter" {
		t.Errorf("primer paquete = %+v, se esperaba paq-1/Starter", paquetes[0])
	}
	if paquetes[0].PriceUsd != 5.5 {
		t.Errorf("PriceUsd = %v, se esperaba 5.5 como número", paquetes[0].PriceUsd)
	}
	if !paquetes[0].IsActive {
		t.Error("IsActive = false, se esperaba true")
	}
	if paquetes[0].LemonsqueezyVariantID == nil || *paquetes[0].LemonsqueezyVariantID != "var-1" {
		t.Errorf("LemonsqueezyVariantID = %v, se esperaba var-1", paquetes[0].LemonsqueezyVariantID)
	}
	if paquetes[0].CreatedAt != "2026-03-01T10:00:00.000Z" {
		t.Errorf("CreatedAt = %q, se esperaba la fecha del backend", paquetes[0].CreatedAt)
	}
	if paquetes[1].LemonsqueezyVariantID != nil {
		t.Errorf("LemonsqueezyVariantID = %v, se esperaba nil cuando el paquete no tiene variante", *paquetes[1].LemonsqueezyVariantID)
	}
}

// El checkout es un POST a /balance/checkout con el paquete en el cuerpo JSON
// bajo package_id —el nombre que valida CreateCheckoutDto—, y devuelve
// checkoutUrl. Sin successURL no viaja query alguna.
func TestBalanceCheckoutEnviaElPaqueteEnElCuerpo(t *testing.T) {
	var metodo, ruta, consulta, tipoContenido string
	var cuerpo map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta, consulta = r.Method, r.URL.Path, r.URL.RawQuery
		tipoContenido = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"checkoutUrl":"https://pago.example/c/abc123"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	checkout, err := c.Balance.Checkout(context.Background(), "paq-1", "")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/balance/checkout" {
		t.Errorf("ruta = %q, se esperaba /balance/checkout", ruta)
	}
	if consulta != "" {
		t.Errorf("query = %q, se esperaba ninguna sin successURL", consulta)
	}
	if tipoContenido != "application/json" {
		t.Errorf("Content-Type = %q, se esperaba application/json", tipoContenido)
	}
	if cuerpo["package_id"] != "paq-1" {
		t.Errorf("cuerpo = %v, se esperaba package_id=paq-1", cuerpo)
	}
	if checkout.CheckoutURL != "https://pago.example/c/abc123" {
		t.Errorf("CheckoutURL = %q, se esperaba la URL de pago", checkout.CheckoutURL)
	}
}

// successURL viaja como query success_url, que es lo que lee el controlador
// para sobrescribir la página de vuelta tras el pago.
func TestBalanceCheckoutPasaSuccessURLComoQuery(t *testing.T) {
	var successURL string
	var claves []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		successURL = r.URL.Query().Get("success_url")
		for k := range r.URL.Query() {
			claves = append(claves, k)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"checkoutUrl":"https://pago.example/c/abc123"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Balance.Checkout(context.Background(), "paq-1", "https://vocea.app/balance?payment=success"); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if successURL != "https://vocea.app/balance?payment=success" {
		t.Errorf("success_url = %q, se esperaba la URL de vuelta íntegra", successURL)
	}
	if len(claves) != 1 {
		t.Errorf("parámetros = %v, se esperaba solo success_url", claves)
	}
}

// Un paquete inexistente devuelve 404 y el SDK lo propaga como *APIError con
// el cuerpo del backend intacto.
func TestBalanceCheckoutPropagaElErrorDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "Paquete de saldo no encontrado"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	_, err := c.Balance.Checkout(context.Background(), "paq-fantasma", "")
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
	if apiErr.Body["message"] != "Paquete de saldo no encontrado" {
		t.Errorf("mensaje = %v, se esperaba el cuerpo íntegro de la API", apiErr.Body["message"])
	}
}

// Las transacciones son GET /balance/transactions, paginadas con page y limit
// y filtrables por type. El importe llega como número y es negativo cuando el
// movimiento gasta saldo.
func TestBalanceListTransactionsPaginaYFiltraPorTipo(t *testing.T) {
	var metodo, ruta, pagina, limite, tipo string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		q := r.URL.Query()
		pagina, limite, tipo = q.Get("page"), q.Get("limit"), q.Get("type")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"items":[{"id":"tx-1","type":"consumption","amount":-0.0001875,"description":"Generación de audio","createdAt":"2026-03-04T09:00:00.000Z"}],
			"total":31,"page":2,"limit":10,"totalPages":4
		}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	pag, err := c.Balance.ListTransactions(context.Background(), 2, 10, TransactionConsumption)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/balance/transactions" {
		t.Errorf("ruta = %q, se esperaba /balance/transactions", ruta)
	}
	if pagina != "2" || limite != "10" {
		t.Errorf("page=%q limit=%q, se esperaban 2 y 10", pagina, limite)
	}
	if tipo != "consumption" {
		t.Errorf("type = %q, se esperaba consumption", tipo)
	}
	if pag.Total != 31 || pag.Page != 2 || pag.Limit != 10 || pag.TotalPages != 4 {
		t.Errorf("paginación = %+v, se esperaba total=31 page=2 limit=10 totalPages=4", pag)
	}
	if len(pag.Items) != 1 {
		t.Fatalf("items = %d, se esperaba 1", len(pag.Items))
	}
	tx := pag.Items[0]
	if tx.ID != "tx-1" {
		t.Errorf("ID = %q, se esperaba tx-1", tx.ID)
	}
	if tx.Type != TransactionConsumption {
		t.Errorf("Type = %q, se esperaba consumption", tx.Type)
	}
	if tx.Amount != -0.0001875 {
		t.Errorf("Amount = %v, se esperaba -0.0001875 como número con signo", tx.Amount)
	}
	if tx.Description != "Generación de audio" {
		t.Errorf("Description = %q, se esperaba la descripción del backend", tx.Description)
	}
	if tx.CreatedAt != "2026-03-04T09:00:00.000Z" {
		t.Errorf("CreatedAt = %q, se esperaba la fecha del backend", tx.CreatedAt)
	}
}

// El backend declara cinco tipos de movimiento en TransactionType
// (balance-transaction.entity.ts). Faltaban earned_public_voice y
// welcome_bonus, que son movimientos reales: lo que gana una voz pública y el
// bono de bienvenida. Este test fija los cinco valores tal cual viajan.
func TestLosTiposDeTransaccionCubrenElEnumDelBackend(t *testing.T) {
	esperados := map[TransactionType]string{
		TransactionPurchase:          "purchase",
		TransactionConsumption:       "consumption",
		TransactionAdjustment:        "adjustment",
		TransactionEarnedPublicVoice: "earned_public_voice",
		TransactionWelcomeBonus:      "welcome_bonus",
	}
	for tipo, valor := range esperados {
		if string(tipo) != valor {
			t.Errorf("tipo = %q, se esperaba %q", string(tipo), valor)
		}
	}

	// Y se deserializan desde el JSON del historial.
	var pag PaginatedResponse[BalanceTransaction]
	payload := `{"items":[
		{"id":"tx-1","type":"earned_public_voice","amount":0.0000375,"description":"{\"key\":\"public_voice_earning\"}","createdAt":"2026-03-04T09:00:00.000Z"},
		{"id":"tx-2","type":"welcome_bonus","amount":1,"description":"{\"key\":\"welcome_bonus\"}","createdAt":"2026-03-01T09:00:00.000Z"}
	],"total":2,"page":1,"limit":20,"totalPages":1}`
	if err := json.Unmarshal([]byte(payload), &pag); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if pag.Items[0].Type != TransactionEarnedPublicVoice {
		t.Errorf("Type = %q, se esperaba earned_public_voice", pag.Items[0].Type)
	}
	if pag.Items[0].Amount != 0.0000375 {
		t.Errorf("Amount = %v, se esperaba 0.0000375", pag.Items[0].Amount)
	}
	if pag.Items[1].Type != TransactionWelcomeBonus {
		t.Errorf("Type = %q, se esperaba welcome_bonus", pag.Items[1].Type)
	}
}

// Sin filtro no se manda type: el backend lo trata como opcional y mandarlo
// vacío haría fallar la comparación contra el enum.
func TestBalanceListTransactionsOmiteElTipoCuandoNoSeFiltra(t *testing.T) {
	var claves []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for k := range r.URL.Query() {
			claves = append(claves, k)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[],"total":0,"page":1,"limit":20,"totalPages":0}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Balance.ListTransactions(context.Background(), 1, 20, ""); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	sort.Strings(claves)
	if len(claves) != 2 || claves[0] != "limit" || claves[1] != "page" {
		t.Errorf("parámetros = %v, se esperaban solo limit y page", claves)
	}
}

// El contexto cancelado corta la petición antes de que el servidor responda,
// como en el resto de servicios.
func TestBalanceRespetaElContextoCancelado(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("no se esperaba petición alguna con el contexto ya cancelado")
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Balance.ListPackages(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, se esperaba context.Canceled", err)
	}
}
