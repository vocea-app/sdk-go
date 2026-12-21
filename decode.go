package vocea

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

var rawMessageType = reflect.TypeOf(json.RawMessage(nil))

// decodeModel decodifica el cuerpo en out y rellena el campo Raw de los modelos
// (y de los elementos de sus listas) con el JSON tal cual llegó. Un cuerpo
// vacío (204) o un out nil no hacen nada.
func decodeModel(body []byte, out any) error {
	if out == nil || len(body) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("vocea: respuesta ilegible: %w", err)
	}
	fillRaw(reflect.ValueOf(out), body)
	return nil
}

// decodeSlice lee una lista que llega sola ([...]) o envuelta en una clave
// ({"items": [...]}). Cada elemento recibe su Raw.
func decodeSlice[T any](body []byte, key string) ([]T, error) {
	var arr []json.RawMessage
	if err := json.Unmarshal(body, &arr); err != nil {
		var env map[string]json.RawMessage
		if json.Unmarshal(body, &env) != nil || key == "" {
			return nil, fmt.Errorf("vocea: respuesta ilegible: se esperaba una lista")
		}
		inner, ok := env[key]
		if !ok {
			return nil, fmt.Errorf("vocea: respuesta ilegible: falta %q", key)
		}
		if err := json.Unmarshal(inner, &arr); err != nil {
			return nil, fmt.Errorf("vocea: respuesta ilegible: %q no es una lista", key)
		}
	}
	out := make([]T, len(arr))
	for i, raw := range arr {
		if err := json.Unmarshal(raw, &out[i]); err != nil {
			return nil, fmt.Errorf("vocea: respuesta ilegible: %w", err)
		}
		fillRaw(reflect.ValueOf(&out[i]), raw)
	}
	return out, nil
}

func hasRaw(t reflect.Type) bool {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return false
	}
	f, ok := t.FieldByName("Raw")
	return ok && f.Type == rawMessageType
}

func jsonFieldName(sf reflect.StructField) string {
	tag := sf.Tag.Get("json")
	if tag == "-" {
		return ""
	}
	name := strings.Split(tag, ",")[0]
	if name == "" {
		return sf.Name
	}
	return name
}

// fillRaw pone el JSON original en el campo Raw del modelo y recorre las listas
// de modelos que contiene (las páginas: Items, Calls, Campaigns...).
func fillRaw(v reflect.Value, raw json.RawMessage) {
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	if f := v.FieldByName("Raw"); f.IsValid() && f.Type() == rawMessageType && f.CanSet() {
		f.Set(reflect.ValueOf(append(json.RawMessage(nil), raw...)))
	}
	t := v.Type()
	var obj map[string]json.RawMessage
	parsed := false
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		fv := v.Field(i)
		if !sf.IsExported() || sf.Anonymous || fv.Kind() != reflect.Slice || !hasRaw(sf.Type.Elem()) {
			continue
		}
		if !parsed {
			parsed = true
			_ = json.Unmarshal(raw, &obj)
		}
		name := jsonFieldName(sf)
		var arr []json.RawMessage
		if name == "" || json.Unmarshal(obj[name], &arr) != nil {
			continue
		}
		for j := 0; j < fv.Len() && j < len(arr); j++ {
			fillRaw(fv.Index(j), arr[j])
		}
	}
}
