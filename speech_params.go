package vocea

// SpeechEmotions son las emociones que acepta la API (calidad premium). Otra
// la rechaza.
var SpeechEmotions = []string{"neutral", "happy", "sad", "angry", "fearful", "surprised", "disgusted", "whisper"}

// SpeechAdvancedParams son los parámetros de la calidad de la voz. Cada calidad
// admite los suyos y mandar uno de otra falla con 400 INVALID_ADVANCED_PARAMS:
// constrúyalos con StandardParams, PremiumParams o StudioParams. Los rangos se
// comprueban antes de enviar.
//
//	standard (Inworld)    Expressiveness 0-100
//	premium  (Minimax)    Pitch -12..12 (semitonos enteros), Volume 0-100, Emotion
//	studio   (ElevenLabs) Stability, Clarity, Style 0-100
type SpeechAdvancedParams struct {
	Expressiveness *int   `json:"expressiveness,omitempty"`
	Pitch          *int   `json:"pitch,omitempty"`
	Volume         *int   `json:"volume,omitempty"`
	Emotion        string `json:"emotion,omitempty"`
	Stability      *int   `json:"stability,omitempty"`
	Clarity        *int   `json:"clarity,omitempty"`
	Style          *int   `json:"style,omitempty"`
}

// StandardParams construye los parámetros de la calidad standard (Inworld).
// expressiveness va de 0 a 100 (50 por omisión del servidor): bajo lee de forma
// estable y repetible; alto, más expresivo pero menos predecible.
func StandardParams(expressiveness int) *SpeechAdvancedParams {
	return &SpeechAdvancedParams{Expressiveness: &expressiveness}
}

// PremiumParams construye los de la calidad premium (Minimax). pitch es el único
// que no es una escala 0-100: son semitonos enteros de -12 a 12 (0 deja la voz
// como está). volume va de 0 a 100. emotion es una de SpeechEmotions.
func PremiumParams(pitch, volume int, emotion string) *SpeechAdvancedParams {
	return &SpeechAdvancedParams{Pitch: &pitch, Volume: &volume, Emotion: emotion}
}

// StudioParams construye los de la calidad studio (ElevenLabs); los tres van de
// 0 a 100. stability alto suena uniforme entre tomas; clarity es cuánto se ciñe
// a la voz clonada; subir style aumenta la latencia.
func StudioParams(stability, clarity, style int) *SpeechAdvancedParams {
	return &SpeechAdvancedParams{Stability: &stability, Clarity: &clarity, Style: &style}
}

func inRange(name string, v *int, lo, hi int) error {
	if v != nil && (*v < lo || *v > hi) {
		return argErr("%s tiene que estar entre %d y %d: %d", name, lo, hi, *v)
	}
	return nil
}

// validate comprueba rangos, emoción y que no se mezclen calidades.
func (p *SpeechAdvancedParams) validate() error {
	if p == nil {
		return nil
	}
	tiers := 0
	if p.Expressiveness != nil {
		tiers++
	}
	if p.Pitch != nil || p.Volume != nil || p.Emotion != "" {
		tiers++
	}
	if p.Stability != nil || p.Clarity != nil || p.Style != nil {
		tiers++
	}
	if tiers > 1 {
		return argErr("advanced_params mezcla parámetros de calidades distintas (standard, premium, studio)")
	}
	for _, c := range []struct {
		name   string
		v      *int
		lo, hi int
	}{
		{"expressiveness", p.Expressiveness, 0, 100},
		{"pitch", p.Pitch, -12, 12},
		{"volume", p.Volume, 0, 100},
		{"stability", p.Stability, 0, 100},
		{"clarity", p.Clarity, 0, 100},
		{"style", p.Style, 0, 100},
	} {
		if err := inRange(c.name, c.v, c.lo, c.hi); err != nil {
			return err
		}
	}
	if p.Emotion != "" {
		ok := false
		for _, e := range SpeechEmotions {
			if e == p.Emotion {
				ok = true
			}
		}
		if !ok {
			return argErr("emotion tiene que ser una de %v: %q", SpeechEmotions, p.Emotion)
		}
	}
	return nil
}

// SpeechVoiceSetting es el ajuste de prosodia de versiones anteriores. Está
// obsoleto: prefiera Speed y AdvancedParams.
type SpeechVoiceSetting struct {
	SpeakingRate *float64 `json:"speakingRate,omitempty"`
	Temperature  *float64 `json:"temperature,omitempty"`
	Emotion      *string  `json:"emotion,omitempty"`
}

// SpeechGenerateAudioRequest es el cuerpo de Audios.Generate (snake_case en el
// cable). Exactamente uno de VoiceID y ProviderVoiceID.
type SpeechGenerateAudioRequest struct {
	Text         string `json:"text"`
	LanguageCode string `json:"language_code"`
	// VoiceID es una voz de la organización (Voices.List).
	VoiceID string `json:"voice_id,omitempty"`
	// ProviderVoiceID es una voz del catálogo: el ID de los elementos de
	// Voices.Explore con Source "provider".
	ProviderVoiceID string `json:"provider_voice_id,omitempty"`
	TTSModelID      string `json:"tts_model_id,omitempty"`
	// Speed va de 0,5 a 1,5; 0 no se envía (1,0 en el servidor).
	Speed          float64               `json:"speed,omitempty"`
	AdvancedParams *SpeechAdvancedParams `json:"advanced_params,omitempty"`
	// VoiceSetting está obsoleto.
	VoiceSetting *SpeechVoiceSetting `json:"voice_setting,omitempty"`
}

func (r SpeechGenerateAudioRequest) validate() error {
	if (r.VoiceID == "") == (r.ProviderVoiceID == "") {
		return argErr("indique exactamente uno de VoiceID y ProviderVoiceID")
	}
	if r.Speed != 0 && (r.Speed < 0.5 || r.Speed > 1.5) {
		return argErr("Speed tiene que estar entre 0.5 y 1.5: %v", r.Speed)
	}
	return r.AdvancedParams.validate()
}
