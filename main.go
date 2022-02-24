package main

import (
	"net/http"
	"os"
)

func main() {
	port := ":" + os.Getenv("PORT")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("FOOB"))
	})

	s := &http.Server{
		Addr: port,
	}

	println("Server listening on port " + port)
	s.ListenAndServe()

}
