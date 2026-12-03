package products

import (
	"log"
	"net/http"
	"strconv"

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
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	json.Write(w, http.StatusOK, products)
}

func (h *handler) FindProductById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	id_int, erreur := strconv.ParseInt(id, 10, 16)

	if erreur != nil {
		log.Println("error: id is empty or is not a number")
	}
	product, err := h.service.FindProductById(r.Context(), id_int)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	json.Write(w, http.StatusOK, product)
}
