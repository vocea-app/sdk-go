// Package vocea es el SDK oficial de Vocea para Go: una sola clave de API de
// organización (vca_...) y tres espacios de nombres, Account (billetera y
// pagos), Speech (voz: audio, transcripción, voces) y Calls (llamadas con
// agentes de voz), más una puerta genérica, Client.Do, para llegar a cualquier
// producto que publique el descubrimiento sin esperar una versión nueva.
//
// Solo usa la biblioteca estándar.
//
//	c, err := vocea.New() // lee VOCEA_API_KEY
//	if err != nil { ... }
//	wallet, err := c.Account.Wallet.Get(ctx, vocea.AccountWalletGetParams{})
//	audio, err := c.Speech.Audios.Generate(ctx, vocea.SpeechGenerateAudioRequest{...})
//
// El único host escrito en el SDK es https://account.vocea.app: las bases de la
// API de la cuenta y de cada producto salen de
// {cuenta}/.well-known/vocea.json, que se pide de forma perezosa (construir el
// cliente no hace red), se guarda en memoria y se revalida con ETag.
//
// Todo método de red recibe ctx como primer argumento y acepta RequestOption al
// final (WithRequestTimeout, WithRequestMaxRetries, WithIdempotencyKey).
//
// Errores: una respuesta HTTP no 2xx es un *APIError; los demás fallos son
// *ConnectionError, *DiscoveryError y *ProductUnavailableError, y todos
// responden a los centinelas Err... con errors.Is.
package vocea
