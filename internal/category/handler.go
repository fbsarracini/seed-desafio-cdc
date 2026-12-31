package category

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

// criar struct Handler
// criar funcao factory
// fazer o parse do request
// fazer integracao com o banco via service
// criar funcao de retorno de erros

type Handler struct {
	service *CategoryService
}

func CreateHandler(db *sql.DB) http.Handler {
	repository := NewCategoryRepository(db)
	service := NewCategoryService(repository)
	return &Handler{service: service}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	var req CreateRequest
	// parametro de entrada
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "request inválido", http.StatusBadRequest)
	}

	if err := h.service.Create(r.Context(), req)

}
