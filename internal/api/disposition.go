package api

import "mime"

func parseDisposition(v string) (string, map[string]string, error) {
	return mime.ParseMediaType(v)
}
