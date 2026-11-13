# vocea-admin/sdk-go

Official Vocea SDK for Go 1.21+. No external dependencies: standard library only.

## Installation

```bash
go get github.com/vocea-admin/sdk-go
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/vocea-admin/sdk-go/vocea"
)

func main() {
    client := vocea.New(os.Getenv("VOCEA_API_KEY"))
    ctx := context.Background()

    // Pick a model. The listing is also where provider IDs come from, which
    // you need to clone a voice.
    models, err := client.Models.List(ctx)
    if err != nil {
        panic(err)
    }

    speed := 1.0
    audio, err := client.Audios.Generate(ctx, vocea.GenerateAudioRequest{
        VoiceID:        "uuid-of-voice",
        TtsModelID:     &models[0].ID,
        Text:           "Hello, world!",
        LanguageCode:   "en",
        Speed:          &speed,
        AdvancedParams: vocea.StudioParams(50, 75, 0),
    })
    if err != nil {
        panic(err)
    }
    fmt.Println(audio.AudioURL)

    // Transcribe audio
    f, _ := os.Open("recording.mp3")
    defer f.Close()
    result, err := client.Stt.Transcribe(ctx, f, "recording.mp3", "en-US")
    if err != nil {
        panic(err)
    }
    fmt.Println(result.Transcript, result.BalanceConsumed)
}
```

## Getting an API key

Everything except `client.Auth` needs an API key. If you do not have one yet,
the SDK can issue it: sign in and create one. Pass an empty key to `New` when
you are only going to call `Auth`.

```go
client := vocea.New("")

session, err := client.Auth.Login(ctx, "you@example.com", "your-password")
if err != nil {
    panic(err)
}
fmt.Println(session.User.Email, session.User.Balance)

// The key is readable exactly once: only its hash is stored. Creating a new
// one replaces the previous key.
authed := vocea.New(session.AccessToken)
key, err := authed.Users.CreateAPIKey(ctx)
if err != nil {
    panic(err)
}
fmt.Println(key.APIKey)
```

`Auth` also covers `Register`, `VerifyEmail`, `ResendVerification`,
`ForgotPassword`, `ResetPassword` and `Logout`. `ForgotPassword` answers the
same whether or not the address exists — telling them apart would let anyone
check which emails are registered.

### Registering an account and accepting the terms

```go
msg, err := vocea.New("").Auth.Register(ctx, vocea.RegisterRequest{
    FullName:    "Ada Lovelace",
    Email:       "ada@example.com",
    Password:    "a-strong-password",
    BirthYear:   1990,
    AcceptTerms: true, // only after the person has accepted the terms
})
if err != nil {
    var apiErr *vocea.APIError
    if errors.As(err, &apiErr) {
        // Without acceptance the API answers 400/422 and the server's message
        // reaches you untouched: "Debes aceptar los Términos de Servicio y la
        // Política de Privacidad".
        fmt.Println(apiErr.StatusCode, apiErr)
    }
    panic(err)
}
fmt.Println(msg)
```

`AcceptTerms: true` means the person signing up has read and expressly accepted
Vocea's Terms of Service and Privacy Policy. Accepting is that person's act, so
the SDK never does it for them: the field is `false` unless you set it, and
`false` is not sent at all (the request body is exactly what it was before
v0.5.0). Show your users the terms and collect their consent before setting it.

Until the Vocea API starts requiring it, the field is optional. Once it does,
calling `Register` without it fails with a `*vocea.APIError` (status 400 or 422)
carrying the message above; the fix is to ask for acceptance in your sign-up
flow and set `AcceptTerms: true`.

## Advanced generation parameters

Each quality tier takes its own parameters, and sending one from another tier
fails the call with `INVALID_ADVANCED_PARAMS`. Build the map with the helpers
so you do not have to remember the names:

| Tier                  | Helper                             | Parameters and ranges                                                    |
| --------------------- | ---------------------------------- | ------------------------------------------------------------------------ |
| `standard` (Inworld)  | `vocea.StandardParams(e)`          | `expressiveness` 0–100 (default 50)                                      |
| `premium` (Minimax)   | `vocea.PremiumParams(p, v, emo)`   | `pitch` **integer −12…12**, `volume` 0–100, `emotion`                    |
| `studio` (ElevenLabs) | `vocea.StudioParams(s, c, st)`     | `stability` 0–100, `clarity` 0–100, `style` 0–100                        |

Everything is a 0–100 scale that the API rescales per provider, with one
exception: `pitch` is a real semitone count, so it runs from −12 to 12 and has
to be a whole number.

`Speed` (0.5–1.5) applies to every tier and goes outside `AdvancedParams`.

Emotions are constants: `vocea.EmotionNeutral`, `EmotionHappy`, `EmotionSad`,
`EmotionAngry`, `EmotionFearful`, `EmotionSurprised`, `EmotionDisgusted` and
`EmotionWhisper`.

## Balance

The platform tracks one USD balance per user, with 8 decimals of precision.

```go
balance, err := client.Users.Balance(ctx)
if err != nil {
    panic(err)
}
fmt.Println(balance.Balance) // e.g. 10.42544375
```

### Topping up

`Balance.ListPackages` is public — it answers without a valid API key — while
the checkout and the history need one. `Checkout` returns the payment URL to
open; pass an empty `successURL` to come back to the platform's own page.

```go
packages, err := client.Balance.ListPackages(ctx)
if err != nil {
    panic(err)
}
for _, p := range packages {
    fmt.Println(p.ID, p.Name, p.PriceUsd) // priceUsd is a number, not a string
}

checkout, err := client.Balance.Checkout(ctx, packages[0].ID, "")
if err != nil {
    panic(err)
}
fmt.Println(checkout.CheckoutURL)
```

### Transaction history

Paginated and newest first. Pass an empty type to get every movement;
`Amount` is in USD and comes negative when the movement spends balance.

```go
page, err := client.Balance.ListTransactions(ctx, 1, 20, vocea.TransactionConsumption)
if err != nil {
    panic(err)
}
fmt.Println(page.Total, page.TotalPages)
for _, tx := range page.Items {
    fmt.Println(tx.CreatedAt, tx.Type, tx.Amount, tx.Description)
}
```

The five types the API records are:

| Constant                             | Value                 | What it is                                                     |
| ------------------------------------ | --------------------- | -------------------------------------------------------------- |
| `vocea.TransactionPurchase`          | `purchase`            | Balance bought through a package                               |
| `vocea.TransactionConsumption`       | `consumption`         | Balance spent generating or transcribing audio                 |
| `vocea.TransactionAdjustment`        | `adjustment`          | Manual correction made by the platform                         |
| `vocea.TransactionEarnedPublicVoice` | `earned_public_voice` | What a public voice earns when somebody else generates with it |
| `vocea.TransactionWelcomeBonus`      | `welcome_bonus`       | The starting balance granted on sign-up                        |

## Cloning a Voice

`Clone` takes one or more samples (the API accepts up to 20) and the providers
to clone into. At least one provider is required: an empty `providerIDs` is
rejected with `PROVIDERS_REQUIRED`, and an unknown or inactive id with
`PROVIDER_NOT_AVAILABLE`. Pass several to have the same voice in more than one
quality tier. Get the ids from the providers endpoint.

```go
a, _ := os.Open("sample-1.mp3")
defer a.Close()
b, _ := os.Open("sample-2.wav")
defer b.Close()

voice, err := client.Voices.Clone(ctx, "My voice", []vocea.NamedReader{
    {Filename: "sample-1.mp3", R: a},
    {Filename: "sample-2.wav", R: b},
}, []string{"provider-uuid"})
if err != nil {
    panic(err)
}
fmt.Println(voice.ID, voice.Status)
```

### Publishing a voice

A voice needs its origin and age range filled in before it can be submitted to
the public catalogue. Once published it earns balance every time somebody else
generates audio with it.

```go
_, err := client.Voices.UpdateMetadata(ctx, voice.ID, vocea.UpdateVoiceMetadataRequest{
    CountryID: "country-uuid",
    AgeRange:  "adult",
    // Or create the region on the fly if it is not in the catalogue yet:
    NewRegionName: "Andalucía",
})
if err != nil {
    panic(err)
}

// Fails with VOICE_METADATA_INCOMPLETE if anything above is missing.
if err := client.Voices.RequestPublic(ctx, voice.ID); err != nil {
    panic(err)
}

earnings, _ := client.Voices.Earnings(ctx, voice.ID)
fmt.Println(earnings.BalanceEarnedTotal, earnings.TimesUsed)
```

Browse what others have published with `ListPublic`. The zero
`PublicVoiceFilters` lists everything:

```go
page, err := client.Voices.ListPublic(ctx, 1, 20, vocea.PublicVoiceFilters{
    CountryID: "country-uuid",
    AgeRange:  "young",
})
```

## Transcriptions

`Transcribe` sends the audio; the transcriptions it produces are stored and can
be listed or removed later. Deleting one does not refund the balance it spent.

```go
page, err := client.Stt.ListTranscriptions(ctx, 1, 20)
for _, t := range page.Items {
    fmt.Println(t.CreatedAt, t.DurationMs, t.Transcript)
}

err = client.Stt.DeleteTranscription(ctx, page.Items[0].ID)
```

## Referrals

What each person you brought in has generated, and the commission share that
applies. `LatestStatus` is nil while a referee has not purchased anything yet.

```go
stats, err := client.Balance.Referrals(ctx)
if err != nil {
    panic(err)
}
fmt.Printf("%.2f USD earned at %.0f%%\n", stats.TotalEarned, stats.ReferralPercentage)

for _, r := range stats.Items {
    fmt.Println(r.RefereeEmail, r.TotalUsd, r.HasPurchased)
}

history, _ := client.Balance.ReferralHistory(ctx, stats.Items[0].RefereeID)
for _, c := range history.Transactions {
    fmt.Println(c.Date, c.CommissionUsd, c.Status)
}
```

## Your account

```go
me, err := client.Users.Me(ctx)
fmt.Println(me.Email, me.PreferredLanguage, me.Balance)

// The request body is snake_case and the response comes back camelCase.
// Fields you leave empty are not sent, so this only changes the name.
me, err = client.Users.Update(ctx, vocea.UpdateUserRequest{FullName: "New Name"})

status, _ := client.Users.APIKeyStatus(ctx)
fmt.Println(status.HasAPIKey)
```

## Error Handling

Any non-2xx response comes back as `*vocea.APIError`. The API sanitizes its
errors and does not send a `message`: it answers `{ statusCode, errorCode? }`.
`ErrorCode` is the stable code — branch on it instead of matching on the
message text.

```go
var apiErr *vocea.APIError
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.StatusCode, apiErr.ErrorCode(), apiErr.Body)

    if apiErr.ErrorCode() == "INSUFFICIENT_BALANCE" { // 402
        // send the user to Balance.Checkout
    }
}
```

`Error()` reports the most useful text the body carries: the `message` when
there is one (a list of validation errors is joined with commas), otherwise the
`errorCode`, otherwise a description of the status.

```
vocea: API error 402: INSUFFICIENT_BALANCE
```

## New in v0.5.0

- `RegisterRequest.AcceptTerms`: new optional field (`json:"accept_terms,omitempty"`).
  Set it to `true` only when the person signing up has accepted Vocea's Terms of
  Service and Privacy Policy; the SDK never accepts on their behalf. When it is
  `false` the request body is identical to v0.4.x, so this version keeps working
  against an API that does not know the field yet. See
  [Registering an account and accepting the terms](#registering-an-account-and-accepting-the-terms).
