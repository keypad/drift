package drift

import (
	"net/http"
	"strconv"
)

func Handle(left string, right string, base int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("content-type", "text/plain; charset=utf-8")
		_, _ = writer.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/scan", func(writer http.ResponseWriter, request *http.Request) {
		limit := pull(request, base)
		item, err := Scan(left, right, limit)
		writer.Header().Set("content-type", "text/plain; charset=utf-8")
		if err != nil {
			writer.WriteHeader(http.StatusInternalServerError)
			_, _ = writer.Write([]byte("error " + err.Error() + "\n"))
			return
		}
		_, _ = writer.Write([]byte(View(item)))
	})
	mux.HandleFunc("/list", func(writer http.ResponseWriter, request *http.Request) {
		limit := pull(request, base)
		item, err := Scan(left, right, limit)
		writer.Header().Set("content-type", "text/plain; charset=utf-8")
		if err != nil {
			writer.WriteHeader(http.StatusInternalServerError)
			_, _ = writer.Write([]byte("error " + err.Error() + "\n"))
			return
		}
		_, _ = writer.Write([]byte(List(item)))
	})
	return mux
}

func pull(request *http.Request, base int) int {
	if base < 1 {
		base = 100
	}
	raw := request.URL.Query().Get("limit")
	if raw == "" {
		return base
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return base
	}
	if value > 5000 {
		return 5000
	}
	return value
}
