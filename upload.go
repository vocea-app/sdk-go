package vocea

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"sort"
	"strings"
)

// File es un archivo para subir (multipart). Reader se lee entero y se guarda
// en memoria antes de enviar, para poder repetir el envío en los casos en que
// los reintentos lo permiten; los límites de las APIs son pequeños (10 MB por
// transcripción, 5 MiB por CSV, 20 muestras de clonado).
type File struct {
	// Name es el nombre del archivo en el formulario. Si queda vacío se usa
	// uno por defecto según el método ("audio", "audio_sample", "file").
	Name   string
	Reader io.Reader
	// ContentType es el tipo MIME de la parte. Por omisión application/octet-stream.
	ContentType string
}

// FormFile es un archivo de un formulario hecho con WithForm.
type FormFile struct {
	Field string
	File  File
}

type formSpec struct {
	fields map[string][]string
	files  []FormFile
}

var quoteEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// encode escribe el formulario en memoria. Los valores repetidos de un campo
// viajan como partes repetidas, que es como la API recibe listas (providerIds)
// y varios archivos bajo un mismo campo (audio_sample).
func (f *formSpec) encode() ([]byte, string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	keys := make([]string, 0, len(f.fields))
	for k := range f.fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, v := range f.fields[k] {
			if err := mw.WriteField(k, v); err != nil {
				return nil, "", err
			}
		}
	}
	for _, ff := range f.files {
		if ff.File.Reader == nil {
			return nil, "", argErr("el archivo del campo %q no tiene Reader", ff.Field)
		}
		name := ff.File.Name
		if name == "" {
			name = "file"
		}
		ct := ff.File.ContentType
		if ct == "" {
			ct = "application/octet-stream"
		}
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, quoteEscaper.Replace(ff.Field), quoteEscaper.Replace(name)))
		h.Set("Content-Type", ct)
		part, err := mw.CreatePart(h)
		if err != nil {
			return nil, "", err
		}
		if _, err := io.Copy(part, ff.File.Reader); err != nil {
			return nil, "", fmt.Errorf("vocea: leer el archivo %q: %w", name, err)
		}
	}
	if err := mw.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), mw.FormDataContentType(), nil
}

// withDefaultName devuelve el archivo con un nombre si no traía.
func (f File) withDefaultName(name string) File {
	if f.Name == "" {
		f.Name = name
	}
	return f
}
