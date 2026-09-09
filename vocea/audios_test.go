package vocea

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// El cuerpo de POST /audios/generate va en snake_case, tal como lo espera la API.
func TestAudiosGenerateEnviaElCuerpoEnSnakeCase(t *testing.T) {
	var metodo, ruta, contentType string
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		contentType = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"audio-1","audioUrl":"https://cdn.test/a.mp3"}`))
	}))
	defer srv.Close()

	modelo := "modelo-1"
	velocidad := 1.25
	c := New("vca_test", WithBaseURL(srv.URL))
	audio, err := c.Audios.Generate(context.Background(), GenerateAudioRequest{
		VoiceID:        "voz-1",
		Text:           "Hola",
		LanguageCode:   "es",
		TtsModelID:     &modelo,
		Speed:          &velocidad,
		AdvancedParams: map[string]any{"expressiveness": 60},
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/audios/generate" {
		t.Errorf("ruta = %q, se esperaba /audios/generate", ruta)
	}
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, se esperaba application/json", contentType)
	}
	esperado := map[string]any{
		"voice_id":        "voz-1",
		"text":            "Hola",
		"language_code":   "es",
		"tts_model_id":    "modelo-1",
		"speed":           1.25,
		"advanced_params": map[string]any{"expressiveness": float64(60)},
	}
	for clave, valor := range esperado {
		if !igual(cuerpo[clave], valor) {
			t.Errorf("cuerpo[%q] = %v, se esperaba %v", clave, cuerpo[clave], valor)
		}
	}
	if _, sobra := cuerpo["voice_setting"]; sobra {
		t.Error("voice_setting no debe viajar cuando no se indica")
	}
	if audio.AudioURL != "https://cdn.test/a.mp3" {
		t.Errorf("AudioURL = %q, se esperaba https://cdn.test/a.mp3", audio.AudioURL)
	}
}

// igual compara valores deserializados de JSON, mapas incluidos.
func igual(a, b any) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return string(ja) == string(jb)
}
