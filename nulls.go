package rocketreach

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// StripNulls removes null-valued keys from a JSON request body. New applies it
// to every request.
//
// Fields the spec marks nullable (type: [string, 'null']) are generated
// without omitempty, so unset ones would be sent as explicit nulls. The API
// treats an absent field and a null one differently and rejects null for some
// fields, so leaving a field unset should mean leaving it out.
//
// It has the RequestEditorFn shape minus the context, so a client built with
// NewClient can opt in with:
//
//	WithRequestEditorFn(func(_ context.Context, r *http.Request) error { return StripNulls(r) })
func StripNulls(req *http.Request) error {
	if req.Body == nil || req.Body == http.NoBody || !strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
		return nil
	}
	raw, err := io.ReadAll(req.Body)
	req.Body.Close()
	if err != nil {
		return err
	}
	var v any
	if json.Unmarshal(raw, &v) == nil {
		if cleaned, err := json.Marshal(dropNulls(v)); err == nil {
			raw = cleaned
		}
	}
	req.ContentLength = int64(len(raw))
	req.Body = io.NopCloser(bytes.NewReader(raw))
	req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(raw)), nil }
	return nil
}

func dropNulls(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			if x == nil {
				delete(t, k)
			} else {
				t[k] = dropNulls(x)
			}
		}
	case []any:
		for i, x := range t {
			t[i] = dropNulls(x)
		}
	}
	return v
}
