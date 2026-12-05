package core_http_response

import "net/http"

var StatusCodeUnInitialized = -1

type ResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func NewHttpResponseWriter(w http.ResponseWriter) *ResponseWriter {
	return &ResponseWriter{
		ResponseWriter: w,
		statusCode:     StatusCodeUnInitialized,
	}

}

func (rw *ResponseWriter) WriteHeader(statusCode int) {
	rw.ResponseWriter.WriteHeader(statusCode)
	rw.statusCode = statusCode
}

func (rw *ResponseWriter) GetStatusCodeOrPanic() int {
	if rw.statusCode == StatusCodeUnInitialized {
		panic("no status code set")
	}

	return rw.statusCode
}
