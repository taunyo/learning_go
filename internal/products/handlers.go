package products

import (
	"log"
	"net/http"

	"github.com/taunyo/learning_go/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	products := struct {
		Products []string `json:"product"`
	}{}

	json.Write(w, http.StatusOK, products)
}
