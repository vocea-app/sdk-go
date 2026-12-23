# vocea-app/sdk-go

SDK oficial de Vocea para Go 1.21 o superior. Solo usa la biblioteca estándar.

Una sola credencial, una **clave de API de organización** (`vca_…`), y tres espacios de nombres sobre un único cliente:

| Espacio | Qué es |
|---|---|
| `c.Account` | Billetera, movimientos, paquetes y pago de la organización |
| `c.Speech` | Voz: generar audio, transcribir, voces propias, públicas y de catálogo |
| `c.Calls` | Llamadas con agentes de voz: agentes, llamadas, campañas, pedidos, importaciones, rellamadas |

Más una puerta genérica, `c.Do`, que llega a cualquier producto nuevo que Vocea publique sin esperar una versión del SDK, y `vocea.VerifyWebhook` para los webhooks de Calls.

## Instalación

```bash
go get github.com/vocea-app/sdk-go
```

```go
import vocea "github.com/vocea-app/sdk-go"
```

El paquete se llama `vocea` y vive en la raíz del módulo.

## Empezar

```go
package main

import (
	"context"
	"fmt"
	"log"

	vocea "github.com/vocea-app/sdk-go"
)

func main() {
	ctx := context.Background()

	c, err := vocea.New() // lee VOCEA_API_KEY
	if err != nil {
		log.Fatal(err)
	}

	wallet, err := c.Account.Wallet.Get(ctx, vocea.AccountWalletGetParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("saldo:", wallet.AvailableUSD) // cadena decimal, como la manda la API

	audio, err := c.Speech.Audios.Generate(ctx, vocea.SpeechGenerateAudioRequest{
		Text:            "Hola, mundo.",
		LanguageCode:    "es",
		ProviderVoiceID: "…", // de c.Speech.Voices.Explore
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(audio.AudioURL, *audio.BalanceConsumed)
}
```

La clave se crea en la web de la cuenta (Organización > Claves de API), con los ámbitos que necesite. Quien la crea tiene que seguir siendo `owner` o `admin` de la organización: si deja de serlo, la clave deja de valer (`401`).

## Configuración

```go
c, err := vocea.New(
	vocea.WithAPIKey(os.Getenv("VOCEA_API_KEY")),         // si no se pasa, se lee VOCEA_API_KEY
	vocea.WithAccountURL("https://account.vocea.app"), // si no: VOCEA_ACCOUNT_URL o este mismo
	vocea.WithTimeout(120*time.Second),                   // por petición, de extremo a extremo (por omisión 120 s)
	vocea.WithMaxRetries(2),                              // por omisión 2 (hasta 3 intentos); 0 los desactiva
	vocea.WithAppInfo("mi-app/1.2.3"),                    // se añade al User-Agent
	vocea.WithHTTPClient(&http.Client{}),                 // transporte propio (pruebas, proxies)
)
```

- La clave tiene que empezar por `vca_`; sin ella, `New` devuelve un error que responde a `errors.Is(err, vocea.ErrConfig)`. Nunca aparece en `%v`, `%+v`, `%#v`, mensajes de error ni registros: se muestra como `vca_xxxxxxxx…`.
- `http://` solo se admite para `localhost`, `127.0.0.1` y `[::1]`.
- `New` no hace red.
- Todo método de red recibe `ctx` como primer argumento y acepta al final opciones por llamada: `vocea.WithRequestTimeout(d)`, `vocea.WithRequestMaxRetries(n)` y `vocea.WithIdempotencyKey(k)` (esta última solo en `Calls.Calls.Create`, `Calls.Orders.Create` y `Do`; en el resto se ignora).
- Los parámetros de los listados son un `struct` por método (`vocea.SpeechAudiosListParams{Page, Limit}`); el valor cero no se envía.

## Descubrimiento

El único host escrito en el SDK es `https://account.vocea.app`. Las bases de la API de la cuenta y de cada producto salen de `GET {cuenta}/.well-known/vocea.json`, que se pide en la primera llamada, se guarda en memoria por el `max-age` de la respuesta (entre 30 s y 1 h; 300 s si no lo trae), se revalida con `ETag` y se pide una sola vez aunque haya cientos de llamadas concurrentes. Si la cuenta no responde y hay una copia que caducó hace menos de 24 h, se sigue con ella.

```go
doc, err := c.Discovery(ctx)        // el documento vigente
err = c.RefreshDiscovery(ctx)       // lo pide ya, saltando la caché
ps, err := c.Products(ctx)          // los productos publicados
```

- Si el documento no publica un producto, `c.Speech.*` o `c.Calls.*` devuelven `*vocea.ProductUnavailableError` (`errors.Is(err, vocea.ErrProductUnavailable)`). No hay host de respaldo: nunca se envía la clave a un host escrito en el código.
- La clave no viaja a una base `http://` que no sea local, ni al documento de descubrimiento (es público).
- Si una petición falla antes de enviarse (DNS, conexión rechazada), el SDK vuelve a leer el descubrimiento una vez y reintenta en la base nueva: mover un host no rompe a nadie.

## Puerta genérica

```go
var out map[string]any
err := c.Do(ctx, "calls", "GET", "/workspaces", nil, &out)
err = c.Do(ctx, "calls", "POST", "/workspaces/"+ws+"/things", map[string]any{"x": 1}, &out,
	vocea.WithQuery(map[string][]string{"dry": {"1"}}),
	vocea.WithIdempotencyKey("mi-clave"))
```

`product` es un `code` del descubrimiento (`"account"` apunta a la API de la cuenta). Aplica autenticación, reintentos y errores igual que los métodos tipados; un `204` no toca `out`. Además de `WithQuery` y `WithIdempotencyKey`, `WithHeader` añade una cabecera y `WithForm` envía un multipart.

## Ámbitos que pide cada método

Una clave solo llega a las rutas que hoy aceptan clave; el resto de la cuenta (claves, perfil, miembros, organizaciones, afiliados) responde `403 api_key_not_allowed` y el SDK no lo ofrece. Los ámbitos de Calls **no se implican entre sí**: `calls:write` no da `calls:read`.

| Ámbito | Constante | Métodos |
|---|---|---|
| (cualquiera) | | `Account.Me`, `Account.OrganizationID`, `Calls.DataDeclaration`, `Account.Billing.ListPackages` (pública), `Speech.Models.Get/Languages/LiteLanguages/Config` (públicas) |
| `account:wallet.read` | `ScopeAccountWalletRead` | `Account.Wallet.Get`, `ListTransactions`, `ListTransactionsAll`, `ListHolds`, `ListWorkspaces` |
| `account:billing.write` | `ScopeAccountBillingWrite` | `Account.Billing.CreateCheckout` (quien creó la clave debe ser `owner`) |
| `speech:read` | `ScopeSpeechRead` | `Speech.Audios.List/ListAll/Get/Download`, `Stt.ListTranscriptions`, `Voices.List/ListPublic/Explore/Get/Sample` (+ las `…All`), `Models.List`, `Providers.List`, `Countries.List/Regions` |
| `speech:generate` | `ScopeSpeechGenerate` | `Speech.Audios.Generate`, `Audios.Delete` |
| `speech:transcribe` | `ScopeSpeechTranscribe` | `Speech.Stt.Transcribe`, `Stt.DeleteTranscription` |
| `speech:voices.write` | `ScopeSpeechVoicesWrite` | `Speech.Voices.Clone/Update/UpdateMetadata/UpdateProviders/ToggleFavorite/Delete` |
| `calls:read` | `ScopeCallsRead` | `Calls.Templates/Countries/Workspaces/Agents/Voices` (lectura), `Metrics.Get`, `CallerIDs.Get`, `Schedule.Get`, `Calls.List/ListAll/Get`, `Campaigns.List/Get/Progress`, `Orders.List/Get`, `Imports.List/Get`, `Callbacks.List/Get/PendingBySchedule` |
| `calls:write` | `ScopeCallsWrite` | `Calls.Agents.Create/Replace/Delete`, `Calls.Calls.Create/Cancel`, `Campaigns.Create/Update/Delete/Start/Pause/Resume/Cancel`, `Orders.Create`, `Imports.Create`, `Callbacks.Create/Reschedule/Cancel` |
| `calls:transcripts.read` | `ScopeCallsTranscriptsRead` | `Calls.Notes.*`; además, con `Calls.Calls.Get`, `Orders.Get` y `Callbacks.*` trae el texto de la conversación y los datos del comprador |

Lo que escribe en Calls actúa como **operador** del espacio y la respuesta pasa por una lista blanca de campos: lo que no está en el modelo no llega a una clave.

### Cosas que gastan o llaman

- `Calls.Calls.Create` **llama a una persona de verdad** y gasta saldo. `Authorized` tiene que ser `true` y lo pone usted: es la confirmación de que la persona autorizó la llamada; el SDK nunca lo pone por usted. Límite de 5 por minuto por persona que creó la clave.
- `Calls.Campaigns.Start` y `Resume` empiezan a llamar y gastan saldo.
- `Calls.Orders.Create` e `Imports.Create` exigen la declaración de datos con la versión vigente de `Calls.DataDeclaration`; el SDK tampoco la acepta por usted (`CallsDataDeclarationAcceptance{Accepted: true, Version: …}`).
- `Account.Billing.CreateCheckout` no cobra: devuelve la URL de pago que abre una persona.
- Las grabaciones solo se escuchan desde la web: una clave de API no da acceso a ellas.

## Errores

```go
audio, err := c.Speech.Audios.Generate(ctx, req)

var apiErr *vocea.APIError
switch {
case errors.Is(err, vocea.ErrInsufficientScope):
	// apiErr.RequiredScope() dice qué ámbito falta
case errors.Is(err, vocea.ErrPaymentRequired):
	// sin saldo, límite del producto o tope del espacio
case errors.Is(err, vocea.ErrRateLimited):
	errors.As(err, &apiErr)
	time.Sleep(apiErr.RetryAfter)
case errors.Is(err, vocea.ErrTimeout), errors.Is(err, vocea.ErrConnection):
	// de red; sigue valiendo errors.Is(err, context.Canceled)
}
```

Una respuesta HTTP no 2xx es un `*vocea.APIError` con `Status`, `Code` (normalizado en minúsculas: `INSUFFICIENT_BALANCE` es `insufficient_balance`), `RawCode`, `Message`, `Field`, `Details`, `Product`, `RequestID` (cabecera `X-Request-Id`), `RetryAfter` y `Body`. Responde a `errors.Is` con su clase y con la de su padre:

```
ErrPermissionDenied (403)
 ├── ErrInsufficientScope      insufficient_scope
 ├── ErrAPIKeyNotAllowed       api_key_not_allowed
 └── ErrProductNotEntitled     product_not_entitled
ErrBadRequest (400, 422)  ErrUnauthenticated (401)  ErrPaymentRequired (402)  ErrNotFound (404)
ErrConflict (409)         ErrRateLimited (429)
ErrServer (5xx)
 └── ErrServiceUnavailable     503
```

Sin respuesta HTTP: `*vocea.ConnectionError` (`ErrConnection`, y `ErrTimeout` si fue un tiempo agotado; `Unwrap` da la causa), `*vocea.DiscoveryError` (`ErrDiscovery`) y `*vocea.ProductUnavailableError` (`ErrProductUnavailable`). Una mala configuración es `ErrConfig`; un argumento inválido detectado sin red (p. ej. `VoiceID` y `ProviderVoiceID` a la vez) es `ErrInvalidArgument`; una firma de webhook inválida, `ErrWebhookVerification`.

Casos que conviene distinguir:

| Caso | Cuenta | Speech | Calls |
|---|---|---|---|
| Clave inválida, revocada, caducada, o su creador dejó de ser owner/admin | `401 unauthenticated` | `401` (sin código) | `401 unauthenticated` |
| La ruta no admite clave | `403 api_key_not_allowed` | `403 API_KEY_NOT_ALLOWED` | `403 api_key_not_allowed` |
| Falta el ámbito | `403 insufficient_scope` | `403 INSUFFICIENT_SCOPE` | `403 insufficient_scope` |
| Organización sin el producto | | `403 PRODUCT_NOT_ENTITLED` | `403 product_not_entitled` |
| Sin saldo / límite / tope del espacio | | `402 INSUFFICIENT_BALANCE` / `SPEND_LIMIT_REACHED` | `402 insufficient_balance` / `spend_limit_reached` / `workspace_limit_reached` |
| Límite de peticiones | `429` + `Retry-After` | `429` | `429` + `Retry-After` |
| Cobro sin confirmar | | `503 SETTLEMENT_PENDING` (no repetir; se resuelve solo) | |

## Reintentos e idempotencia

Intentos = `1 + maxRetries`. Espera: `Retry-After` si viene, y si no `min(8 s, 0,5 s × 2ⁿ) × aleatorio[0,5; 1,0)`. Un `Retry-After` mayor de 60 s no se espera: se devuelve el error con `RetryAfter`.

| Caso | ¿Reintenta? |
|---|---|
| Falla antes de enviarse (DNS, conexión rechazada) | Sí, cualquier método (tras releer el descubrimiento) |
| Timeout o conexión cortada tras enviar | Solo `GET`, `HEAD`, `PUT` y `POST` con `Idempotency-Key` |
| `429` con `Retry-After` | Sí, cualquier método |
| `429` sin `Retry-After` | No |
| `502`, `503`, `504` | Solo los métodos anteriores; nunca `503 SETTLEMENT_PENDING` |
| `409 idempotency_in_progress` | Sí |
| `500` y cualquier otro `4xx`; `DELETE` y `PATCH` tras enviar | No |

Speech no admite `Idempotency-Key`: `Audios.Generate`, `Stt.Transcribe` y `Voices.Clone` **no se repiten** después de enviados, porque podrían cobrar dos veces. Calls sí la admite en `Calls.Calls.Create` y `Calls.Orders.Create`: el SDK genera una UUID v4 si usted no da una, la mantiene igual en todos los reintentos y la devuelve en `IdempotencyKey`, junto a `Replayed` (la respuesta repite una anterior con esa clave).

```go
call, err := c.Calls.Calls.Create(ctx, ws, vocea.CallsCreateCallRequest{AgentID: a, To: "+573001112233", Authorized: true},
	vocea.WithIdempotencyKey("pedido-123-llamada-1"))
fmt.Println(call.IdempotencyKey, call.Replayed)
```

## Paginación

Cada API pagina a su manera y el SDK no lo disfraza: `List` devuelve la página tal como llega. Cada listado paginado tiene además `ListAll`, que devuelve un `*vocea.Iter[T]` y recorre todas las páginas con el límite máximo de la ruta:

```go
it := c.Speech.Audios.ListAll(ctx, vocea.SpeechAudiosListParams{})
for it.Next() {
	a := it.Current()
	fmt.Println(a.ID)
}
if err := it.Err(); err != nil { … }
```

## Subidas y descargas

```go
res, err := c.Speech.Stt.Transcribe(ctx,
	vocea.File{Name: "audio.mp3", Reader: f, ContentType: "audio/mpeg"},
	vocea.SpeechSttTranscribeParams{Language: "es-ES"})

dl, err := c.Speech.Audios.Download(ctx, audio.ID)
if err != nil { … }
defer dl.Body.Close()
io.Copy(dst, dl.Body) // dl.ContentType, dl.ContentLength (-1 si no viene)
```

Las subidas se leen en memoria antes de enviarse (los límites del servidor son pequeños: 10 MB por transcripción, 5 MiB por CSV, 20 muestras de clonado). En las descargas el timeout cubre solo hasta las cabeceras; el `ctx` sigue mandando. Cierre siempre `Body`.

## Webhooks de Calls

Se configuran en la web; el SDK solo **verifica**, sin red y sin cliente. Pase el cuerpo **crudo**, byte a byte, no el JSON vuelto a serializar:

```go
func handler(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(r.Body)
	if err != nil { http.Error(w, "", 400); return }
	ev, err := vocea.VerifyWebhook(payload, r.Header, os.Getenv("VOCEA_WEBHOOK_SECRET"))
	if err != nil { http.Error(w, "firma inválida", 400); return }
	// Deduplique por ev.ID y responda 2xx en menos de 10 s.
	fmt.Println(ev.Type, ev.Data)
	w.WriteHeader(http.StatusNoContent)
}
```

Comprueba `X-Vocea-Timestamp` (tolerancia de 300 s, `vocea.WithWebhookTolerance`) y `X-Vocea-Signature` (`v1=<hex>`, con dos firmas durante una rotación de secreto) en tiempo constante. `ev.Type` es un string abierto (`vocea.WebhookCallEnded` y demás constantes son solo una ayuda).

## Modelos

Los tipos llevan el nombre del producto (`SpeechVoice`, `CallsAgent`, `AccountWallet`) y los campos de Go son PascalCase con la etiqueta `json` exacta del cable. Los campos que pueden venir `null` son punteros; los importes que el cable manda como cadena (`AccountWallet.AvailableUSD`, `CallsCall.Charge`) siguen siendo cadenas, y los instantes son cadenas RFC 3339 tal cual. Todo modelo devuelto lleva `Raw json.RawMessage` con el JSON completo, para los campos que el SDK no tipa. Un campo desconocido nunca rompe la decodificación.

## Cambios

### 1.1.0

- **Se retira `Calls.Calls.GetRecording`**, con su tipo de respuesta y la constante de ámbito `ScopeCallsRecordingsRead`. Las grabaciones de llamadas
  solo se escuchan desde la web: las claves de API ya no dan acceso a ellas.
- Con una versión 1.0.0, esa llamada responde ahora `403` (`api_key_not_allowed`).
- Las claves que tenían ese permiso siguen funcionando con los demás.
- Los datos sobre la grabación que devuelven las llamadas y los espacios de trabajo, y el aviso
  `call.recording_ready`, no cambian.

## Migración de 0.x a 1.0

Desde la cuenta global (VOC-44/49) la identidad, el saldo y los pagos son de la **organización**, y las claves son **de organización con ámbitos**. Las claves personales de 0.x **ya no funcionan**: cree una nueva en la web de la cuenta (Organización > Claves de API) con los ámbitos que necesite. 1.0 es una reescritura y no es compatible con 0.x.

| 0.x | 1.0 |
|---|---|
| `github.com/vocea-admin/sdk-go/vocea` | `github.com/vocea-app/sdk-go` (paquete `vocea` en la raíz) |
| `vocea.New(key, vocea.WithBaseURL(u))` | `vocea.New(vocea.WithAPIKey(k), vocea.WithAccountURL(u))`; `New` devuelve `error` y `WithBaseURL` desaparece: los hosts salen del descubrimiento |
| `client.Audios`, `Stt`, `Voices`, `Models` | `c.Speech.Audios`, `c.Speech.Stt`, `c.Speech.Voices`, `c.Speech.Models` |
| `client.Auth.*` | No existe: se hace en la web de la cuenta |
| `client.Users.Me` | `c.Account.Me` |
| `Users.Update`, `DeleteAccount`, `APIKeyStatus/CreateAPIKey/DeleteAPIKey` | No existen con clave (web de la cuenta) |
| `Users.Balance` | `c.Account.Wallet.Get` (`AvailableUSD`, cadena) |
| `Balance.ListPackages` | `c.Account.Billing.ListPackages` |
| `Balance.Checkout(packageID, successURL)` | `c.Account.Billing.CreateCheckout(ctx, AccountBillingCreateCheckoutParams{PackageID, SuccessURL})` (`account:billing.write`, y quien creó la clave debe ser owner) |
| `Balance.ListTransactions` | `c.Account.Wallet.ListTransactions` (`PageSize`, tipos nuevos, importes en cadena) |
| `Balance.Referrals*` | No existe con clave (panel de afiliado en la web) |
| `Audios.PlayURL(id)` | `audio.AudioURL` de la respuesta |
| `Voices.Favorite(id)` | `c.Speech.Voices.ToggleFavorite` |
| `Voices.Earnings`, `Voices.RequestPublic` | Ya no existen en la API |
| `APIError{StatusCode, Body}` | `APIError{Status, Code, RawCode, Details, RequestID…}` y `errors.Is` con los centinelas |
| `StandardParams` / `PremiumParams` / `StudioParams` devolvían `map[string]any` | Devuelven `*SpeechAdvancedParams`; los rangos se comprueban antes de enviar |
| — | `c.Speech.Providers`, `c.Speech.Countries`, `Voices.Explore`, `Voices.UpdateProviders` (nuevos) |
| — | `c.Calls.*` y `vocea.VerifyWebhook` (nuevos) |

## Pruebas

```bash
go vet ./... && go test -race ./...
```

Las pruebas unitarias usan `httptest.Server` y no hacen red. La suite e2e (`go test -tags e2e ./...`) es **solo a demanda**, nunca en CI, y va contra la API real con una organización de prueba: se salta entera sin `VOCEA_API_KEY`. Las variables que lee están documentadas al principio de `e2e_test.go`; las claves viven en un `.env` local ignorado por git.

## Licencia

MIT. Ver `LICENSE`.
