package handler

import (
	"net/http"
	"github.com/shiven-lohia/inventory-system/internal/service"
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	message := service.SayHello(name)

	w.Write([]byte(message))
}