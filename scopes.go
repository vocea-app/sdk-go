package vocea

// Ámbitos de una clave de API de organización. Son solo una ayuda: las claves
// se crean en la web de la cuenta (Organización > Claves de API) y el SDK no
// comprueba los ámbitos antes de llamar, lo hace cada API.
const (
	ScopeAccountWalletRead    = "account:wallet.read"
	ScopeAccountBillingWrite  = "account:billing.write"
	ScopeSpeechRead           = "speech:read"
	ScopeSpeechGenerate       = "speech:generate"
	ScopeSpeechTranscribe     = "speech:transcribe"
	ScopeSpeechVoicesWrite    = "speech:voices.write"
	ScopeCallsRead            = "calls:read"
	ScopeCallsWrite           = "calls:write"
	ScopeCallsRecordingsRead  = "calls:recordings.read"
	ScopeCallsTranscriptsRead = "calls:transcripts.read"
)
