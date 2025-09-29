package main

import (
	"fmt"
	"net/http"
	"strconv"
)

// vk.com/message?id=4&time=2342342
func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/calc", func(w http.ResponseWriter, r *http.Request) {
		a, err := strconv.Atoi(r.URL.Query().Get("a"))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, err.Error())
			return
		}
		b, err := strconv.Atoi(r.URL.Query().Get("b"))
		if b == 0 {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, err.Error())
			return
		}
		fmt.Fprintf(w, "result %d / %d = %d", a, b, a/b)
	})

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
	defer server.Close()
}
