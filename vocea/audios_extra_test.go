package vocea

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// PlayURL es una función pura: la URL de reproducción es pública y no requiere
// autenticación, así que se compone a partir del baseURL sin salir a la red.
// Si algún día hiciera una petición, gastaría una llamada por cada <audio>.
func TestAudiosPlayURLNoHacePeticionYRespetaElBaseURL(t *testing.T) {
	var huboPeticion bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		huboPeticion = true
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	enlace := c.Audios.PlayURL("audio-1")
	if esperado := srv.URL + "/audios/audio-1/play.mp3"; enlace != esperado {
		t.Errorf("PlayURL = %q, se esperaba %q", enlace, esperado)
	}
	if huboPeticion {
		t.Error("PlayURL no debe llamar a la API: solo compone la URL")
	}
}

// Una instalación propia se apunta con WithBaseURL, y la barra final que el
// llamante pueda dejar no debe colarse en la ruta: //audios no existe.
func TestAudiosPlayURLUsaElBaseURLPorDefectoYQuitaLaBarraFinal(t *testing.T) {
	if enlace := New("vca_test").Audios.PlayURL("audio-1"); enlace != defaultBaseURL+"/audios/audio-1/play.mp3" {
		t.Errorf("PlayURL = %q, se esperaba %q", enlace, defaultBaseURL+"/audios/audio-1/play.mp3")
	}
	c := New("vca_test", WithBaseURL("https://propia.test/api/v1/"))
	if enlace := c.Audios.PlayURL("audio-1"); enlace != "https://propia.test/api/v1/audios/audio-1/play.mp3" {
		t.Errorf("PlayURL = %q, se esperaba la ruta sin barra duplicada", enlace)
	}
}

// El listado de audios pagina con page y limit en la query y se deserializa en
// PaginatedResponse[Audio]: los items vienen en camelCase, no en snake_case
// como el cuerpo que se envía al generar.
func TestAudiosListPaginaYDeserializaLaRespuesta(t *testing.T) {
	var metodo, ruta, pagina, limite, autorizacion string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta, autorizacion = r.Method, r.URL.Path, r.Header.Get("Authorization")
		pagina, limite = r.URL.Query().Get("page"), r.URL.Query().Get("limit")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"id":"audio-1","voiceId":"voz-1","ttsModelId":"modelo-1","textContent":"Hola","characterCount":4,"languageCode":"es","durationSeconds":1.5,"audioUrl":"https://cdn.test/a.mp3"}],"total":31,"page":3,"limit":10,"totalPages":4}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	lista, err := c.Audios.List(context.Background(), 3, 10)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/audios" {
		t.Errorf("ruta = %q, se esperaba /audios", ruta)
	}
	if autorizacion != "Bearer vca_test" {
		t.Errorf("Authorization = %q, se esperaba Bearer vca_test", autorizacion)
	}
	if pagina != "3" || limite != "10" {
		t.Errorf("page=%q limit=%q, se esperaban 3 y 10", pagina, limite)
	}
	if lista.Total != 31 || lista.Page != 3 || lista.Limit != 10 || lista.TotalPages != 4 {
		t.Errorf("paginación = total:%d page:%d limit:%d totalPages:%d, se esperaba 31/3/10/4",
			lista.Total, lista.Page, lista.Limit, lista.TotalPages)
	}
	if len(lista.Items) != 1 {
		t.Fatalf("items = %d, se esperaba 1", len(lista.Items))
	}
	audio := lista.Items[0]
	if audio.ID != "audio-1" || audio.VoiceID != "voz-1" || audio.TtsModelID != "modelo-1" {
		t.Errorf("item = %+v, se esperaban id/voiceId/ttsModelId de camelCase", audio)
	}
	if audio.CharacterCount != 4 || audio.DurationSeconds != 1.5 {
		t.Errorf("characterCount=%d durationSeconds=%v, se esperaban 4 y 1.5", audio.CharacterCount, audio.DurationSeconds)
	}
}

// El detalle cuelga de /audios/:id, sin cuerpo ni query: el id va en la ruta.
func TestAudiosGetLlamaAlDetalleDelAudio(t *testing.T) {
	var metodo, ruta, query, contentType string
	var cuerpoEnviado []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta, query = r.Method, r.URL.Path, r.URL.RawQuery
		contentType = r.Header.Get("Content-Type")
		cuerpoEnviado, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"audio-1","speakingRate":1.25,"temperature":0.8,"emotion":"happy","createdAt":"2026-03-01T10:00:00.000Z"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	audio, err := c.Audios.Get(context.Background(), "audio-1")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/audios/audio-1" {
		t.Errorf("ruta = %q, se esperaba /audios/audio-1", ruta)
	}
	if query != "" {
		t.Errorf("query = %q, se esperaba vacía", query)
	}
	if len(cuerpoEnviado) != 0 || contentType != "" {
		t.Errorf("cuerpo=%q Content-Type=%q, un GET no envía ninguno", cuerpoEnviado, contentType)
	}
	if audio.SpeakingRate != 1.25 || audio.Temperature != 0.8 || audio.Emotion != "happy" {
		t.Errorf("audio = %+v, se esperaban speakingRate 1.25, temperature 0.8 y emotion happy", audio)
	}
	if audio.CreatedAt != "2026-03-01T10:00:00.000Z" {
		t.Errorf("CreatedAt = %q, se esperaba la fecha tal cual la sirve la API", audio.CreatedAt)
	}
}

// Download entrega el cuerpo de la respuesta sin leerlo en memoria: devuelve el
// io.ReadCloser vivo, que el llamante cierra. Los bytes son los del audio, no
// un JSON con la URL.
func TestAudiosDownloadDevuelveLosBytesDelAudio(t *testing.T) {
	var metodo, ruta, autorizacion string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta, autorizacion = r.Method, r.URL.Path, r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("ID3-bytes-del-mp3"))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	lector, err := c.Audios.Download(context.Background(), "audio-1")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	defer lector.Close()
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/audios/audio-1/download" {
		t.Errorf("ruta = %q, se esperaba /audios/audio-1/download", ruta)
	}
	if autorizacion != "Bearer vca_test" {
		t.Errorf("Authorization = %q, se esperaba Bearer vca_test", autorizacion)
	}
	bytes, err := io.ReadAll(lector)
	if err != nil {
		t.Fatalf("error leyendo el audio: %v", err)
	}
	if string(bytes) != "ID3-bytes-del-mp3" {
		t.Errorf("contenido = %q, se esperaban los bytes íntegros del audio", bytes)
	}
}

// Un error en la descarga no puede llegar como un ReadCloser con el JSON del
// error dentro: se cierra el cuerpo y se devuelve *APIError. Sin `message`, el
// texto legible sale del errorCode.
func TestAudiosDownloadPropagaElErrorDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 404, "errorCode": "AUDIO_NOT_FOUND"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	lector, err := c.Audios.Download(context.Background(), "audio-fantasma")
	if err == nil {
		lector.Close()
		t.Fatal("se esperaba error y no hubo ninguno")
	}
	if lector != nil {
		t.Error("no debe devolverse ningún lector junto al error")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, se esperaba 404", apiErr.StatusCode)
	}
	if apiErr.ErrorCode() != "AUDIO_NOT_FOUND" {
		t.Errorf("ErrorCode() = %q, se esperaba AUDIO_NOT_FOUND", apiErr.ErrorCode())
	}
	if apiErr.Error() != "vocea: API error 404: AUDIO_NOT_FOUND" {
		t.Errorf("Error() = %q, se esperaba que el errorCode fuera el texto legible", apiErr.Error())
	}
}

// Borrar es DELETE /audios/:id y la API contesta 204 sin cuerpo: el SDK no debe
// intentar deserializar nada ni tratar la respuesta vacía como un error.
func TestAudiosDeleteBorraSinCuerpoYAceptaEl204(t *testing.T) {
	var metodo, ruta string
	var cuerpoEnviado []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		cuerpoEnviado, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if err := c.Audios.Delete(context.Background(), "audio-1"); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodDelete {
		t.Errorf("método = %q, se esperaba DELETE", metodo)
	}
	if ruta != "/audios/audio-1" {
		t.Errorf("ruta = %q, se esperaba /audios/audio-1", ruta)
	}
	if len(cuerpoEnviado) != 0 {
		t.Errorf("cuerpo = %q, un DELETE no envía ninguno", cuerpoEnviado)
	}
}

// voice_id y provider_voice_id son excluyentes: uno es una voz clonada del
// usuario y el otro una del catálogo del proveedor. Mandar los dos lo rechaza
// la API, así que el vacío no puede viajar —de ahí el omitempty en ambos.
func TestAudiosGenerateAceptaProviderVoiceIDYNoMandaLaClaveVacia(t *testing.T) {
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo = nil
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"audio-1"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Audios.Generate(context.Background(), GenerateAudioRequest{
		ProviderVoiceID: "prov-voz-9",
		Text:            "Hola",
		LanguageCode:    "es",
	}); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if cuerpo["provider_voice_id"] != "prov-voz-9" {
		t.Errorf("provider_voice_id = %v, se esperaba prov-voz-9", cuerpo["provider_voice_id"])
	}
	if _, sobra := cuerpo["voice_id"]; sobra {
		t.Error("voice_id no debe viajar cuando se genera con provider_voice_id")
	}

	if _, err := c.Audios.Generate(context.Background(), GenerateAudioRequest{
		VoiceID:      "voz-1",
		Text:         "Hola",
		LanguageCode: "es",
	}); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if cuerpo["voice_id"] != "voz-1" {
		t.Errorf("voice_id = %v, se esperaba voz-1", cuerpo["voice_id"])
	}
	if _, sobra := cuerpo["provider_voice_id"]; sobra {
		t.Error("provider_voice_id no debe viajar cuando se genera con una voz clonada")
	}
}

// Cada tier admite solo sus claves: mezclarlas devuelve INVALID_ADVANCED_PARAMS.
// Y pitch viaja tal cual, sin escalar: son semitonos de -12 a 12, no un
// porcentaje 0–100 como el resto. El SDK lo documentaba mal.
func TestLosConstructoresDeAdvancedParamsFijanLasClavesDeCadaTier(t *testing.T) {
	if pitch := PremiumParams(-12, 50, EmotionNeutral)["pitch"]; pitch != -12 {
		t.Errorf("pitch = %v, se esperaba -12 sin escalar: son semitonos", pitch)
	}

	casos := []struct {
		nombre   string
		params   map[string]any
		esperado map[string]any
	}{
		{"standard", StandardParams(40), map[string]any{"expressiveness": float64(40)}},
		{"premium", PremiumParams(-12, 80, EmotionWhisper), map[string]any{"pitch": float64(-12), "volume": float64(80), "emotion": "whisper"}},
		{"studio", StudioParams(50, 75, 0), map[string]any{"stability": float64(50), "clarity": float64(75), "style": float64(0)}},
	}

	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo = nil
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"audio-1"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	for _, caso := range casos {
		_, err := c.Audios.Generate(context.Background(), GenerateAudioRequest{
			VoiceID:        "voz-1",
			Text:           "Hola",
			LanguageCode:   "es",
			AdvancedParams: caso.params,
		})
		if err != nil {
			t.Fatalf("%s: error inesperado: %v", caso.nombre, err)
		}
		if !igual(cuerpo["advanced_params"], caso.esperado) {
			t.Errorf("%s: advanced_params = %v, se esperaba %v", caso.nombre, cuerpo["advanced_params"], caso.esperado)
		}
	}
}
