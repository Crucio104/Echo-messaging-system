package database

import "encoding/base64"

var defaultPhotoBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMB/etnFz8AAAAASUVORK5CYII="

var DefaultPhoto []byte

func init() {
	b, err := base64.StdEncoding.DecodeString(defaultPhotoBase64)
	if err == nil {
		DefaultPhoto = b
	}
}
