package vocea

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
)

// El catálogo público vive en GET /voices/public, no en /voices: son dos
// listados distintos y el segundo solo devuelve las voces del propio usuario.
// Con la estructura de filtros a cero no debe colarse ningún parámetro vacío,
// porque el backend compara el filtro contra la columna y "" no casa con nada.
func TestVoicesListPublicSinFiltrosSoloMandaPaginacion(t *testing.T) {
	var metodo, ruta string
	var claves []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		for k := range r.URL.Query() {
			claves = append(claves, k)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[],"total":0,"page":1,"limit":20,"totalPages":0}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Voices.ListPublic(context.Background(), 1, 20, PublicVoiceFilters{}); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/voices/public" {
		t.Errorf("ruta = %q, se esperaba /voices/public", ruta)
	}
	sort.Strings(claves)
	if len(claves) != 2 || claves[0] != "limit" || claves[1] != "page" {
		t.Errorf("parámetros = %v, se esperaban solo limit y page", claves)
	}
}

// Los tres filtros del catálogo viajan con el nombre que espera la API
// (countryId, regionId, ageRange), no con el nombre del campo Go.
func TestVoicesListPublicEnviaLosTresFiltrosEnLaQuery(t *testing.T) {
	var pais, region, edad, pagina, limite string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		pais, region, edad = q.Get("countryId"), q.Get("regionId"), q.Get("ageRange")
		pagina, limite = q.Get("page"), q.Get("limit")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"items":[{"id":"voz-1","name":"Voz pública","countryId":"pais-es","ageRange":"adult","isPublic":true,"timesUsed":47}],
			"total":1,"page":3,"limit":5,"totalPages":1
		}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	pag, err := c.Voices.ListPublic(context.Background(), 3, 5, PublicVoiceFilters{
		CountryID: "pais-es",
		RegionID:  "region-and",
		AgeRange:  "adult",
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if pagina != "3" || limite != "5" {
		t.Errorf("page=%q limit=%q, se esperaban 3 y 5", pagina, limite)
	}
	if pais != "pais-es" {
		t.Errorf("countryId = %q, se esperaba pais-es", pais)
	}
	if region != "region-and" {
		t.Errorf("regionId = %q, se esperaba region-and", region)
	}
	if edad != "adult" {
		t.Errorf("ageRange = %q, se esperaba adult", edad)
	}
	if len(pag.Items) != 1 {
		t.Fatalf("items = %d, se esperaba 1", len(pag.Items))
	}
	voz := pag.Items[0]
	if !voz.IsPublic || voz.TimesUsed != 47 {
		t.Errorf("voz = %+v, se esperaba IsPublic true y TimesUsed 47", voz)
	}
	if voz.CountryID == nil || *voz.CountryID != "pais-es" {
		t.Errorf("CountryID = %v, se esperaba pais-es", voz.CountryID)
	}
	if voz.RegionID != nil {
		t.Errorf("RegionID = %v, se esperaba nil: la API lo manda null", *voz.RegionID)
	}
}

// Los metadatos se actualizan en PATCH /voices/{id}/metadata, aparte del PATCH
// del nombre. Los campos sin valor no viajan: un "" borraría el dato que ya
// tiene la voz en vez de dejarlo como está.
func TestVoicesUpdateMetadataMandaSoloLosCamposConValor(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"id":"voz-1","name":"Mi voz","countryId":"pais-es","regionId":null,"ageRange":"adult"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	voz, err := c.Voices.UpdateMetadata(context.Background(), "voz-1", UpdateVoiceMetadataRequest{
		CountryID: "pais-es",
		AgeRange:  "adult",
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPatch {
		t.Errorf("método = %q, se esperaba PATCH", metodo)
	}
	if ruta != "/voices/voz-1/metadata" {
		t.Errorf("ruta = %q, se esperaba /voices/voz-1/metadata", ruta)
	}
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, se esperaba application/json", contentType)
	}
	if cuerpo["countryId"] != "pais-es" {
		t.Errorf("countryId = %v, se esperaba pais-es", cuerpo["countryId"])
	}
	if cuerpo["ageRange"] != "adult" {
		t.Errorf("ageRange = %v, se esperaba adult", cuerpo["ageRange"])
	}
	for _, clave := range []string{"regionId", "newCountryName", "newRegionName"} {
		if _, sobra := cuerpo[clave]; sobra {
			t.Errorf("%s no debe viajar cuando no se indica", clave)
		}
	}
	if voz.AgeRange == nil || *voz.AgeRange != "adult" {
		t.Errorf("AgeRange = %v, se esperaba adult", voz.AgeRange)
	}
}

// Cuando el país o la región todavía no existen en el catálogo se mandan por
// nombre: es lo que evita que el llamante tenga que crearlos antes por su
// cuenta. Y entonces sí deben viajar los dos campos.
func TestVoicesUpdateMetadataMandaLosNombresNuevosCuandoLosHay(t *testing.T) {
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"voz-1","name":"Mi voz"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Voices.UpdateMetadata(context.Background(), "voz-1", UpdateVoiceMetadataRequest{
		NewCountryName: "Andorra",
		NewRegionName:  "Ordino",
		AgeRange:       "senior",
	}); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if cuerpo["newCountryName"] != "Andorra" {
		t.Errorf("newCountryName = %v, se esperaba Andorra", cuerpo["newCountryName"])
	}
	if cuerpo["newRegionName"] != "Ordino" {
		t.Errorf("newRegionName = %v, se esperaba Ordino", cuerpo["newRegionName"])
	}
	if cuerpo["ageRange"] != "senior" {
		t.Errorf("ageRange = %v, se esperaba senior", cuerpo["ageRange"])
	}
	if len(cuerpo) != 3 {
		t.Errorf("cuerpo = %v, se esperaban solo los tres campos con valor", cuerpo)
	}
}

// Solicitar la publicación es un POST sin cuerpo: la voz se identifica por la
// ruta y no hay nada que enviar. Mandar un JSON vacío haría que el backend
// validara un cuerpo que no espera.
func TestVoicesRequestPublicEsUnPostSinCuerpo(t *testing.T) {
	var metodo, ruta, contentType, autorizacion string
	var cuerpo []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		contentType = r.Header.Get("Content-Type")
		autorizacion = r.Header.Get("Authorization")
		cuerpo, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if err := c.Voices.RequestPublic(context.Background(), "voz-1"); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/voices/voz-1/request-public" {
		t.Errorf("ruta = %q, se esperaba /voices/voz-1/request-public", ruta)
	}
	if len(cuerpo) != 0 {
		t.Errorf("cuerpo = %q, se esperaba vacío", cuerpo)
	}
	if contentType != "" {
		t.Errorf("Content-Type = %q, no debe mandarse sin cuerpo", contentType)
	}
	if autorizacion != "Bearer vca_test" {
		t.Errorf("Authorization = %q, se esperaba Bearer vca_test", autorizacion)
	}
}

// Sin país, región y franja de edad la API rechaza la solicitud con
// VOICE_METADATA_INCOMPLETE. Ese código es la parte accionable —dice que hay
// que pasar antes por UpdateMetadata— y debe llegar al llamante por
// ErrorCode(), sin que tenga que leer el texto del mensaje.
func TestVoicesRequestPublicExponeVoiceMetadataIncomplete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"statusCode": 400,
			"errorCode":  "VOICE_METADATA_INCOMPLETE",
		})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	err := c.Voices.RequestPublic(context.Background(), "voz-1")
	if err == nil {
		t.Fatal("se esperaba error y no hubo ninguno")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, se esperaba 400", apiErr.StatusCode)
	}
	if apiErr.ErrorCode() != "VOICE_METADATA_INCOMPLETE" {
		t.Errorf("ErrorCode() = %q, se esperaba VOICE_METADATA_INCOMPLETE", apiErr.ErrorCode())
	}
	if apiErr.Error() != "vocea: API error 400: VOICE_METADATA_INCOMPLETE" {
		t.Errorf("Error() = %q, se esperaba que el código sirviera de mensaje", apiErr.Error())
	}
}
