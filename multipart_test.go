package vocea

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"time"
)

type part struct {
	name, filename, ctype string
	data                  string
}

func parseMultipart(t *testing.T, r recorded) []part {
	t.Helper()
	mt, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/form-data" {
		t.Fatalf("Content-Type = %q", r.Header.Get("Content-Type"))
	}
	mr := multipart.NewReader(bytes.NewReader(r.Body), params["boundary"])
	var out []part
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			return out
		}
		mustNoErr(t, err)
		data, _ := io.ReadAll(p)
		out = append(out, part{p.FormName(), p.FileName(), p.Header.Get("Content-Type"), string(data)})
	}
}

func values(ps []part, name string) []string {
	var out []string
	for _, p := range ps {
		if p.name == name {
			out = append(out, p.data)
		}
	}
	return out
}

func TestCloneMultipart(t *testing.T) {
	f := newFake(t)
	f.reply("POST "+speechBase+"/voices/clone", 201, `{"id":"v1","name":"Ana","status":"pending","warnings":[{"provider":"minimax","text":"w"}],"providers":[]}`)
	c := newTestClient(t, f)
	v, err := c.Speech.Voices.Clone(bg(), SpeechCloneVoiceRequest{
		Name: "Ana",
		AudioSample: []File{
			{Name: "uno.mp3", Reader: strings.NewReader("AAA"), ContentType: "audio/mpeg"},
			{Reader: strings.NewReader("BBB")},
		},
		ProviderIDs:  []string{"p1", "p2"},
		SampleText:   "texto",
		LanguageCode: "es-CO",
	})
	mustNoErr(t, err)
	if v.ID != "v1" || len(v.Warnings) != 1 {
		t.Fatalf("%+v", v)
	}
	r := f.last()
	ps := parseMultipart(t, r)
	if got := values(ps, "providerIds"); len(got) != 2 || got[0] != "p1" || got[1] != "p2" {
		t.Fatalf("providerIds = %v; deben viajar como partes repetidas", got)
	}
	if values(ps, "name")[0] != "Ana" || values(ps, "sample_text")[0] != "texto" || values(ps, "language_code")[0] != "es-CO" {
		t.Fatalf("partes = %+v", ps)
	}
	var files []part
	for _, p := range ps {
		if p.name == "audio_sample" {
			files = append(files, p)
		}
	}
	if len(files) != 2 || files[0].filename != "uno.mp3" || files[0].data != "AAA" || files[0].ctype != "audio/mpeg" ||
		files[1].filename != "audio_sample" || files[1].data != "BBB" || files[1].ctype != "application/octet-stream" {
		t.Fatalf("archivos = %+v", files)
	}
	if r.Header.Get("Idempotency-Key") != "" {
		t.Fatal("clonar no lleva Idempotency-Key")
	}
}

func TestCloneOmitsOptionalFields(t *testing.T) {
	f := newFake(t)
	f.reply("POST "+speechBase+"/voices/clone", 201, `{}`)
	c := newTestClient(t, f)
	_, err := c.Speech.Voices.Clone(bg(), SpeechCloneVoiceRequest{Name: "n", AudioSample: []File{{Reader: strings.NewReader("x")}}, ProviderIDs: []string{"p"}})
	mustNoErr(t, err)
	ps := parseMultipart(t, f.last())
	if len(values(ps, "sample_text")) != 0 || len(values(ps, "language_code")) != 0 {
		t.Fatalf("campos vacíos enviados: %+v", ps)
	}
}

func TestTranscribeMultipart(t *testing.T) {
	f := newFake(t)
	f.reply("POST "+speechBase+"/stt/transcribe", 201, `{"transcript":"hola","characterCount":4,"balanceConsumed":0.002,"durationMs":1000}`)
	c := newTestClient(t, f)
	res, err := c.Speech.Stt.Transcribe(bg(), File{Reader: strings.NewReader("RIFF....")}, SpeechSttTranscribeParams{Language: "es-ES"})
	mustNoErr(t, err)
	if res.Transcript != "hola" || *res.DurationMs != 1000 {
		t.Fatalf("%+v", res)
	}
	r := f.last()
	if r.Query("language") != "es-ES" {
		t.Fatalf("query = %q", r.RawQuery)
	}
	ps := parseMultipart(t, r)
	if len(ps) != 1 || ps[0].name != "audio" || ps[0].filename != "audio" || ps[0].data != "RIFF...." {
		t.Fatalf("partes = %+v", ps)
	}
	// Sin idioma: no se envía.
	_, err = c.Speech.Stt.Transcribe(bg(), File{Name: "x.wav", Reader: strings.NewReader("z")}, SpeechSttTranscribeParams{})
	mustNoErr(t, err)
	if f.last().RawQuery != "" || parseMultipart(t, f.last())[0].filename != "x.wav" {
		t.Fatalf("query %q", f.last().RawQuery)
	}
}

func (r recorded) Query(k string) string { return r.query().Get(k) }

func TestTranscribeIsNotRetriedAfterSend(t *testing.T) {
	f := newFake(t)
	f.reply("POST "+speechBase+"/stt/transcribe", 502, `<html>`)
	c := newTestClient(t, f)
	_, err := c.Speech.Stt.Transcribe(bg(), File{Reader: strings.NewReader("x")}, SpeechSttTranscribeParams{})
	if !errors.Is(err, ErrServer) || len(f.requests()) != 1 {
		t.Fatalf("err=%v peticiones=%d", err, len(f.requests()))
	}
}

func TestMultipartBodyIsResentIntact(t *testing.T) {
	// Un multipart se guarda en memoria: un 429 con Retry-After lo repite igual.
	f := newFake(t)
	f.sequence("POST "+speechBase+"/stt/transcribe",
		reply{status: 429, header: map[string]string{"Retry-After": "1"}},
		reply{status: 201, body: `{"transcript":"ok"}`})
	c := newTestClient(t, f)
	_, err := c.Speech.Stt.Transcribe(bg(), File{Reader: strings.NewReader("DATOS")}, SpeechSttTranscribeParams{})
	mustNoErr(t, err)
	rs := f.requests()
	if len(rs) != 2 {
		t.Fatalf("peticiones = %d", len(rs))
	}
	for _, r := range rs {
		if ps := parseMultipart(t, r); len(ps) != 1 || ps[0].data != "DATOS" {
			t.Fatalf("cuerpo reenviado = %+v", ps)
		}
	}
}

func TestImportsCreateMultipart(t *testing.T) {
	f := newFake(t)
	f.reply("POST "+callsBase+"/workspaces/ws1/campaigns/k1/import", 202, `{"id":"b1","campaign_id":"k1","status":"queued","file_name":"pedidos.csv","size_bytes":22,"mapping":{"phone":"tel"},"total_rows":0,"error":null}`)
	c := newTestClient(t, f)
	imp, err := c.Calls.Imports.Create(bg(), "ws1", "k1", CallsImportsCreateParams{
		File:            File{Name: "pedidos.csv", Reader: strings.NewReader("tel,nombre\n+57300,Ana\n"), ContentType: "text/csv"},
		Mapping:         &CallsImportMapping{Phone: "tel", ExternalID: "ref", Variables: map[string]string{"nombre": "nombre"}},
		DataDeclaration: CallsDataDeclarationAcceptance{Accepted: true, Version: "2026-10"},
	})
	mustNoErr(t, err)
	if imp.ID != "b1" || imp.Status != "queued" || imp.Error != nil || imp.Mapping["phone"] != "tel" || imp.SizeBytes != 22 {
		t.Fatalf("%+v", imp)
	}
	r := f.last()
	ps := parseMultipart(t, r)
	var file part
	for _, p := range ps {
		if p.name == "file" {
			file = p
		}
	}
	if file.filename != "pedidos.csv" || file.data != "tel,nombre\n+57300,Ana\n" || file.ctype != "text/csv" {
		t.Fatalf("file = %+v", file)
	}
	if got := values(ps, "mapping"); len(got) != 1 || got[0] != `{"phone":"tel","external_id":"ref","variables":{"nombre":"nombre"}}` {
		t.Fatalf("mapping = %v", got)
	}
	if got := values(ps, "data_declaration"); len(got) != 1 || got[0] != `{"accepted":true,"version":"2026-10"}` {
		t.Fatalf("data_declaration = %v", got)
	}
	if r.Header.Get("Idempotency-Key") != "" {
		t.Fatal("las importaciones no llevan Idempotency-Key")
	}
	// Sin mapping, no se envía la parte.
	_, err = c.Calls.Imports.Create(bg(), "ws1", "k1", CallsImportsCreateParams{File: File{Reader: strings.NewReader("x")}, DataDeclaration: CallsDataDeclarationAcceptance{Accepted: true, Version: "v"}})
	mustNoErr(t, err)
	if len(values(parseMultipart(t, f.last()), "mapping")) != 0 {
		t.Fatal("mapping vacío enviado")
	}
	if _, err := c.Calls.Imports.Create(bg(), "ws1", "k1", CallsImportsCreateParams{}); !isInvalidArg(err) {
		t.Fatalf("sin archivo: %v", err)
	}
}

func TestImportsTooManyIsNotRetried(t *testing.T) {
	f := newFake(t)
	f.reply("POST "+callsBase+"/workspaces/ws1/campaigns/k1/import", 429, `{"error":{"code":"too_many_imports","message":"x"}}`)
	c := newTestClient(t, f)
	_, err := c.Calls.Imports.Create(bg(), "ws1", "k1", CallsImportsCreateParams{File: File{Reader: strings.NewReader("x")}})
	if !errors.Is(err, ErrRateLimited) || len(f.requests()) != 1 {
		t.Fatalf("err=%v peticiones=%d", err, len(f.requests()))
	}
}

func TestDownloads(t *testing.T) {
	f := newFake(t)
	f.on("GET "+speechBase+"/audios/a1/download", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("ID3-bytes"))
	})
	f.on("GET "+speechBase+"/voices/v1/sample", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/wav")
		_, _ = w.Write([]byte("RIFFxx"))
	})
	f.reply("GET "+speechBase+"/audios/nope/download", 404, `{"statusCode":404,"errorCode":"AUDIO_NOT_FOUND"}`)
	c := newTestClient(t, f)

	d, err := c.Speech.Audios.Download(bg(), "a1")
	mustNoErr(t, err)
	b, _ := io.ReadAll(d.Body)
	mustNoErr(t, d.Body.Close())
	if string(b) != "ID3-bytes" || d.ContentType != "audio/mpeg" || d.ContentLength != 9 {
		t.Fatalf("%q %q %d", b, d.ContentType, d.ContentLength)
	}
	if f.last().Header.Get("Authorization") == "" {
		t.Fatal("la descarga lleva la clave")
	}

	d, err = c.Speech.Voices.Sample(bg(), "v1", SpeechVoicesSampleParams{ProviderID: "p1"})
	mustNoErr(t, err)
	b, _ = io.ReadAll(d.Body)
	_ = d.Body.Close()
	if string(b) != "RIFFxx" || f.last().Query("providerId") != "p1" {
		t.Fatalf("%q query=%q", b, f.last().RawQuery)
	}

	// Un error de ruta binaria llega en JSON y se convierte igual.
	_, err = c.Speech.Audios.Download(bg(), "nope")
	var ae *APIError
	if !errors.As(err, &ae) || ae.Code != "audio_not_found" || !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestDownloadTimeoutCoversOnlyHeaders(t *testing.T) {
	f := newFake(t)
	f.on("GET "+speechBase+"/audios/a1/download", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		time.Sleep(150 * time.Millisecond) // el cuerpo tarda más que el timeout
		_, _ = w.Write([]byte("tarde"))
	})
	c := newTestClient(t, f)
	d, err := c.Speech.Audios.Download(bg(), "a1", WithRequestTimeout(60*time.Millisecond))
	mustNoErr(t, err)
	b, err := io.ReadAll(d.Body)
	_ = d.Body.Close()
	if err != nil || string(b) != "tarde" {
		t.Fatalf("cuerpo = %q err = %v: el timeout cubre solo hasta las cabeceras", b, err)
	}
}
