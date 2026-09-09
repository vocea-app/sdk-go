package vocea

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Clone sube todas las muestras bajo el mismo campo audio_sample —la API
// acepta hasta 20— y envía un providerIds por proveedor de destino.
func TestVoicesCloneEnviaVariasMuestrasYLosProveedores(t *testing.T) {
	var metodo, ruta, nombreVoz string
	var adjuntos, contenidos, proveedores []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("el cuerpo no es multipart válido: %v", err)
			return
		}
		for _, fh := range r.MultipartForm.File["audio_sample"] {
			adjuntos = append(adjuntos, fh.Filename)
			contenidos = append(contenidos, leerAdjunto(t, fh))
		}
		proveedores = r.MultipartForm.Value["providerIds"]
		nombreVoz = r.FormValue("name")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"voz-1","name":"Mi voz","status":"active"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	voz, err := c.Voices.Clone(context.Background(), "Mi voz", []NamedReader{
		{Filename: "primera.mp3", R: strings.NewReader("uno")},
		{Filename: "segunda.wav", R: strings.NewReader("dos")},
	}, []string{"prov-a", "prov-b"})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/voices/clone" {
		t.Errorf("ruta = %q, se esperaba /voices/clone", ruta)
	}
	if nombreVoz != "Mi voz" {
		t.Errorf("name = %q, se esperaba Mi voz", nombreVoz)
	}
	if len(adjuntos) != 2 || adjuntos[0] != "primera.mp3" || adjuntos[1] != "segunda.wav" {
		t.Errorf("adjuntos en audio_sample = %v, se esperaban primera.mp3 y segunda.wav", adjuntos)
	}
	if len(contenidos) != 2 || contenidos[0] != "uno" || contenidos[1] != "dos" {
		t.Errorf("contenidos = %v, se esperaban uno y dos", contenidos)
	}
	if len(proveedores) != 2 || proveedores[0] != "prov-a" || proveedores[1] != "prov-b" {
		t.Errorf("providerIds = %v, se esperaban prov-a y prov-b", proveedores)
	}
	if voz.ID != "voz-1" {
		t.Errorf("ID = %q, se esperaba voz-1", voz.ID)
	}
}

// Elegir proveedor es obligatorio. Antes, omitirlo hacía que el backend clonara
// en todos los activos, ocupando plazas del pool que nadie había pedido; ahora
// la API responde PROVIDERS_REQUIRED y el SDK se ahorra el viaje.
func TestVoicesCloneExigeAlMenosUnProveedor(t *testing.T) {
	var huboPeticion bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		huboPeticion = true
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"voz-1"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	for _, proveedores := range [][]string{nil, {}} {
		_, err := c.Voices.Clone(context.Background(), "Mi voz", []NamedReader{
			{Filename: "unica.mp3", R: strings.NewReader("uno")},
		}, proveedores)
		if err == nil {
			t.Fatalf("proveedores=%v: se esperaba error y no lo hubo", proveedores)
		}
		if !strings.Contains(err.Error(), "provider ID") {
			t.Errorf("proveedores=%v: el error no menciona el proveedor: %v", proveedores, err)
		}
	}
	if huboPeticion {
		t.Error("no debe salir ninguna petición: el error se detecta en el cliente")
	}
}

// Clonar sin ninguna muestra es un error del llamante: no se gasta una
// petición contra la API para que responda 400.
func TestVoicesCloneExigeAlMenosUnaMuestra(t *testing.T) {
	var hubollamada bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hubollamada = true
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Voices.Clone(context.Background(), "Mi voz", nil, nil); err == nil {
		t.Fatal("se esperaba error al clonar sin muestras")
	}
	if hubollamada {
		t.Error("no debería haberse llamado a la API sin muestras")
	}
}

func TestVoicesListEnviaPaginacionYDecodificaElSaldoGanado(t *testing.T) {
	var metodo, ruta, pagina, limite string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		pagina, limite = r.URL.Query().Get("page"), r.URL.Query().Get("limit")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"id":"voz-1","balanceEarnedTotal":12.5}],"total":1,"page":2,"limit":10}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	lista, err := c.Voices.List(context.Background(), 2, 10)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/voices" {
		t.Errorf("ruta = %q, se esperaba /voices", ruta)
	}
	if pagina != "2" || limite != "10" {
		t.Errorf("page=%q limit=%q, se esperaban 2 y 10", pagina, limite)
	}
	if len(lista.Items) != 1 || lista.Items[0].BalanceEarnedTotal != 12.5 {
		t.Errorf("items = %+v, se esperaba una voz con BalanceEarnedTotal 12.5", lista.Items)
	}
}

func TestVoicesEarningsLlamaALaRutaYDecodificaElHistorial(t *testing.T) {
	var metodo, ruta string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"earnings":[{"month":"2026-03-01","balanceEarned":3.2}],"balanceEarnedTotal":12.5,"timesUsed":47}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	ganancias, err := c.Voices.Earnings(context.Background(), "voz-1")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/voices/voz-1/earnings" {
		t.Errorf("ruta = %q, se esperaba /voices/voz-1/earnings", ruta)
	}
	if ganancias.BalanceEarnedTotal != 12.5 {
		t.Errorf("BalanceEarnedTotal = %v, se esperaba 12.5", ganancias.BalanceEarnedTotal)
	}
	if len(ganancias.Earnings) != 1 || ganancias.Earnings[0].BalanceEarned != 3.2 {
		t.Errorf("Earnings = %+v, se esperaba un mes con BalanceEarned 3.2", ganancias.Earnings)
	}
}
