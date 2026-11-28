package main

import (
	"fmt"
	"net/http"
	"os"
)

func homePage(w http.ResponseWriter, r *http.Request) {
	hostname, _ := os.Hostname()
	fmt.Fprintf(w, "App resiliente en Go | Respondiendo desde el pod: %s\n", hostname)
}

func main() {
	http.HandleFunc("/", homePage)
	fmt.Println("Servidor iniciado en el puerto 3000")
	http.ListenAndServe(":3000", nil)
}