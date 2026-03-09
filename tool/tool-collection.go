package tool

import (
	"io"
	"net/http"
)

func FetchExternalData() (string, error) {
	r, e := http.Get("http://localhost:9090/")
	
	if e != nil {
		return "", e
	}

	b, e := io.ReadAll(r.Body)
	
	if e != nil {
		return "", e
	}

	defer func (response io.ReadCloser) {
		response.Close()
	}(r.Body)


	return string(b), nil
}
