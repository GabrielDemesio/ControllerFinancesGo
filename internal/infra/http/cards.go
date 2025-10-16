package http

import (
	"context"
	"encoding/json"
	"net/http"

	"example.com/finance/internal/domain"
)

type CardRepo interface {
	Create(ctx context.Context, userID int64, name string, last4 *string, closing, due int) (int64, error)
	List(ctx context.Context, userID int64) ([]domain.Card, error)
}

type CardSvc struct{ Repo CardRepo }

func NewCardService(repo CardRepo) *CardSvc { return &CardSvc{Repo: repo} }

// CreateHandler godoc
// @Summary      Criar cartão
// @Description  Cadastra um novo cartão de crédito
// @Tags         cards
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body object{name=string,last4=string,closing_day=int,due_day=int} true "Dados do cartão"
// @Success      200 {object} object{card_id=int}
// @Failure      400 {string} string "bad body"
// @Router       /cards [post]
func (s *CardSvc) CreateHandler() http.HandlerFunc {
	type req struct {
		Name       string  `json:"name"`
		Last4      *string `json:"last4"`
		ClosingDay int     `json:"closing_day"`
		DueDay     int     `json:"due_day"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		uid := UserIDFromCtx(r.Context())
		var body req
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad body", 400)
			return
		}
		id, err := s.Repo.Create(r.Context(), uid, body.Name, body.Last4, body.ClosingDay, body.DueDay)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"card_id": id})
	}
}

// ListHandler godoc
// @Summary      Listar cartões
// @Description  Retorna todos os cartões do usuário autenticado
// @Tags         cards
// @Produce      json
// @Security     BearerAuth
// @Success      200 {array} domain.Card
// @Failure      400 {string} string "error"
// @Router       /cards [get]
func (s *CardSvc) ListHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid := UserIDFromCtx(r.Context())
		cards, err := s.Repo.List(r.Context(), uid)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cards)
	}
}
