package vocea

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// El idioma viaja como query param "language", no como campo del formulario.
// El backend lo lee del querystring: si se colara en el multipart, la
// transcripción saldría en el idioma por defecto sin avisar de nada.
func TestSttTranscribeMandaElIdiomaEnLaQueryYNoEnElCuerpo(t *testing.T) {
	var metodo, ruta, idioma, tipoContenido, autorizacion string
	var camposDelFormulario []string
	var nombreArchivo, contenido string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		idioma = r.URL.Query().Get("language")
		tipoContenido = r.Header.Get("Content-Type")
		autorizacion = r.Header.Get("Authorization")
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("el cuerpo no es multipart válido: %v", err)
			return
		}
		for campo := range r.MultipartForm.Value {
			camposDelFormulario = append(camposDelFormulario, campo)
		}
		adjuntos := r.MultipartForm.File["audio"]
		if len(adjuntos) == 1 {
			nombreArchivo = adjuntos[0].Filename
			contenido = leerAdjunto(t, adjuntos[0])
		} else {
			t.Errorf("adjuntos bajo audio = %d, se esperaba 1", len(adjuntos))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"transcript":"hola qué tal","characterCount":12,"balanceConsumed":0.0001875,"durationMs":1450}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	res, err := c.Stt.Transcribe(context.Background(), strings.NewReader("bytes-de-audio"), "entrevista.wav", "es-ES")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/stt/transcribe" {
		t.Errorf("ruta = %q, se esperaba /stt/transcribe", ruta)
	}
	if idioma != "es-ES" {
		t.Errorf("language en la query = %q, se esperaba es-ES", idioma)
	}
	if len(camposDelFormulario) != 0 {
		t.Errorf("campos del multipart = %v, se esperaba ninguno: el idioma va en la query", camposDelFormulario)
	}
	if !strings.HasPrefix(tipoContenido, "multipart/form-data") {
		t.Errorf("Content-Type = %q, se esperaba multipart/form-data", tipoContenido)
	}
	if autorizacion != "Bearer vca_test" {
		t.Errorf("Authorization = %q, se esperaba Bearer vca_test", autorizacion)
	}
	if nombreArchivo != "entrevista.wav" {
		t.Errorf("nombre del archivo = %q, se esperaba entrevista.wav", nombreArchivo)
	}
	if contenido != "bytes-de-audio" {
		t.Errorf("contenido del audio = %q, se esperaba bytes-de-audio", contenido)
	}
	if res.Transcript != "hola qué tal" {
		t.Errorf("Transcript = %q, se esperaba hola qué tal", res.Transcript)
	}
	if res.CharacterCount != 12 {
		t.Errorf("CharacterCount = %d, se esperaba 12", res.CharacterCount)
	}
	if res.DurationMs != 1450 {
		t.Errorf("DurationMs = %d, se esperaba 1450", res.DurationMs)
	}
}

// El campo se llama balanceConsumed desde el renombrado; creditsConsumed es el
// nombre viejo y ya no existe. Se sirven los dos a la vez para comprobar que el
// SDK lee el nuevo, y con un decimal largo porque el saldo se cobra en
// millonésimas de dólar: redondearlo falsearía la factura.
func TestSttTranscribeLeeBalanceConsumedYNoElNombreAntiguo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"transcript":"hola","creditsConsumed":99,"balanceConsumed":0.00018755}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	res, err := c.Stt.Transcribe(context.Background(), strings.NewReader("audio"), "corto.mp3", "es-ES")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if res.BalanceConsumed != 0.00018755 {
		t.Errorf("BalanceConsumed = %v, se esperaba 0.00018755 sin pérdida de precisión", res.BalanceConsumed)
	}
}

// Transcribir sin saldo responde 402 y el llamante tiene que poder distinguirlo
// de un fallo de red: llega como *APIError con el cuerpo de la API intacto.
func TestSttTranscribePropagaElErrorDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "not enough balance"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	_, err := c.Stt.Transcribe(context.Background(), strings.NewReader("audio"), "corto.mp3", "es-ES")
	if err == nil {
		t.Fatal("se esperaba error y no hubo ninguno")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if apiErr.StatusCode != http.StatusPaymentRequired {
		t.Errorf("StatusCode = %d, se esperaba 402", apiErr.StatusCode)
	}
	if apiErr.Body["message"] != "not enough balance" {
		t.Errorf("mensaje = %v, se esperaba el cuerpo íntegro de la API", apiErr.Body["message"])
	}
}

// El listado pagina con page y limit en la query —el backend no acepta esos
// valores en el cuerpo— y devuelve el sobre paginado completo, totalPages
// incluido, que es lo que usa el llamante para saber si quedan páginas.
func TestSttListTranscriptionsPaginaYDevuelveElSobrePaginado(t *testing.T) {
	var metodo, ruta, pagina, limite string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		pagina, limite = r.URL.Query().Get("page"), r.URL.Query().Get("limit")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"id":"tr-1","transcript":"hola","characterCount":4,"durationMs":900,"createdAt":"2026-03-01T10:00:00.000Z"}],"total":31,"page":3,"limit":5,"totalPages":7}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	lista, err := c.Stt.ListTranscriptions(context.Background(), 3, 5)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/stt/transcriptions" {
		t.Errorf("ruta = %q, se esperaba /stt/transcriptions", ruta)
	}
	if pagina != "3" || limite != "5" {
		t.Errorf("page=%q limit=%q, se esperaban 3 y 5", pagina, limite)
	}
	if lista.Total != 31 || lista.Page != 3 || lista.Limit != 5 || lista.TotalPages != 7 {
		t.Errorf("sobre = total:%d page:%d limit:%d totalPages:%d, se esperaban 31, 3, 5 y 7",
			lista.Total, lista.Page, lista.Limit, lista.TotalPages)
	}
	if len(lista.Items) != 1 {
		t.Fatalf("items = %d, se esperaba 1", len(lista.Items))
	}
	tr := lista.Items[0]
	if tr.ID != "tr-1" || tr.Transcript != "hola" {
		t.Errorf("transcripción = %+v, se esperaba tr-1 con el texto hola", tr)
	}
	if tr.CharacterCount != 4 || tr.DurationMs != 900 {
		t.Errorf("characterCount=%d durationMs=%d, se esperaban 4 y 900", tr.CharacterCount, tr.DurationMs)
	}
	if tr.CreatedAt != "2026-03-01T10:00:00.000Z" {
		t.Errorf("CreatedAt = %q, se esperaba la fecha tal cual la sirve la API", tr.CreatedAt)
	}
}

// Borrar es DELETE /stt/transcriptions/{id}: el id va en la ruta y no en el
// cuerpo, y la petición sale sin cuerpo. La API contesta 204 sin JSON, así que
// el SDK no debe intentar deserializar nada.
func TestSttDeleteTranscriptionVaPorDeleteConElIDEnLaRuta(t *testing.T) {
	var metodo, ruta, consulta string
	var longitudCuerpo int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta, consulta = r.Method, r.URL.Path, r.URL.RawQuery
		longitudCuerpo = r.ContentLength
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if err := c.Stt.DeleteTranscription(context.Background(), "tr-1"); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodDelete {
		t.Errorf("método = %q, se esperaba DELETE", metodo)
	}
	if ruta != "/stt/transcriptions/tr-1" {
		t.Errorf("ruta = %q, se esperaba /stt/transcriptions/tr-1", ruta)
	}
	if consulta != "" {
		t.Errorf("query = %q, se esperaba vacía: el id va en la ruta", consulta)
	}
	if longitudCuerpo > 0 {
		t.Errorf("cuerpo de %d bytes, se esperaba una petición sin cuerpo", longitudCuerpo)
	}
}

// Borrar una transcripción que no existe responde 404 y el SDK lo devuelve como
// *APIError: sin él, DeleteTranscription devolvería nil y el llamante daría por
// borrado algo que sigue ahí.
func TestSttDeleteTranscriptionPropagaElErrorDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "transcription not found"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	err := c.Stt.DeleteTranscription(context.Background(), "tr-inexistente")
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
	if apiErr.Body["message"] != "transcription not found" {
		t.Errorf("mensaje = %v, se esperaba el cuerpo íntegro de la API", apiErr.Body["message"])
	}
}

// Sin idioma, el parámetro no debe viajar. Un "language" presente pero vacío no
// es lo mismo que ausente para la API, así que mientras se enviaba siempre no
// había forma de pedir detección automática desde el SDK.
func TestSttTranscribeOmiteElIdiomaCuandoNoSeIndica(t *testing.T) {
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"transcript":"hola"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Stt.Transcribe(context.Background(), strings.NewReader("audio"), "a.mp3", ""); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if query != "" {
		t.Errorf("query = %q, no debía viajar ningún parámetro", query)
	}
}

// Con idioma sí viaja, para que la corrección anterior no se lleve por delante
// el caso normal.
func TestSttTranscribeEnviaElIdiomaCuandoSeIndica(t *testing.T) {
	var idioma string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idioma = r.URL.Query().Get("language")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"transcript":"hola"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Stt.Transcribe(context.Background(), strings.NewReader("audio"), "a.mp3", "es-ES"); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if idioma != "es-ES" {
		t.Errorf("language = %q, se esperaba es-ES", idioma)
	}
}
