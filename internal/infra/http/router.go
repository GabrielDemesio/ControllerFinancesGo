package http

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"

	"example.com/finance/internal/app"
	"example.com/finance/internal/infra/auth"
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

type Server struct{ Mux *chi.Mux }

func NewServer(authSvc *app.AuthService, cardSvc *CardSvc, purSvc *app.PurchaseService, invSvc *app.InvoiceService, jwt *auth.JWT) *Server {
	r := chi.NewRouter()
	r.Use(WithCommon)
	r.Use(RateLimit)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/api/v1", func(api chi.Router) {
		api.Post("/auth/register", registerHandler(authSvc))
		api.Post("/auth/login", loginHandler(authSvc))

		api.Group(func(pr chi.Router) {
			pr.Use(AuthMiddleware(jwt))
			pr.Get("/cards", cardSvc.ListHandler())
			pr.Post("/cards", cardSvc.CreateHandler())
			pr.Post("/cards/{card_id}/purchases", createPurchaseHandler(purSvc))
			pr.Get("/cards/{card_id}/invoices", getInvoiceHandler(invSvc))
			pr.Post("/cards/{card_id}/invoices/{month}/pay", payInvoiceHandler(invSvc))
		})
	})

	return &Server{Mux: r}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// registerHandler godoc
// @Summary      Registrar novo usuário
// @Description  Cria uma nova conta de usuário
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body object{name=string,email=string,password=string} true "Dados do usuário"
// @Success      201 {object} object{user_id=int}
// @Failure      400 {string} string "bad body"
// @Router       /auth/register [post]
func registerHandler(s *app.AuthService) http.HandlerFunc {
	type req struct{ Name, Email, Password string }
	return func(w http.ResponseWriter, r *http.Request) {
		var body req
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad body", 400)
			return
		}
		id, err := s.Register(r.Context(), body.Name, body.Email, body.Password)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, 201, map[string]any{"user_id": id})
	}
}

// loginHandler godoc
// @Summary      Login
// @Description  Autentica um usuário e retorna um token JWT
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body object{email=string,password=string} true "Credenciais"
// @Success      200 {object} object{access_token=string}
// @Failure      400 {string} string "bad body"
// @Failure      401 {string} string "invalid credentials"
// @Router       /auth/login [post]
func loginHandler(s *app.AuthService) http.HandlerFunc {
	type req struct{ Email, Password string }
	return func(w http.ResponseWriter, r *http.Request) {
		var body req
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad body", 400)
			return
		}
		tk, err := s.Login(r.Context(), body.Email, body.Password)
		if err != nil {
			http.Error(w, "invalid credentials", 401)
			return
		}
		writeJSON(w, 200, map[string]any{"access_token": tk})
	}
}

// createPurchaseHandler godoc
// @Summary      Criar compra parcelada
// @Description  Registra uma nova compra parcelada no cartão
// @Tags         purchases
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        card_id path int true "ID do cartão"
// @Param        request body object{product_name=string,description=string,total_cents=int,installments=int,first_month=string} true "Dados da compra"
// @Success      201 {object} object{purchase_id=int}
// @Failure      400 {string} string "bad body"
// @Router       /cards/{card_id}/purchases [post]
func createPurchaseHandler(s *app.PurchaseService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := UserIDFromCtx(r.Context())
		cid64, _ := strconv.ParseInt(chi.URLParam(r, "card_id"), 10, 64)
		type req struct {
			ProductName  string  `json:"product_name"`
			Description  *string `json:"description"`
			TotalCents   int64   `json:"total_cents"`
			Installments int     `json:"installments"`
			FirstMonth   string  `json:"first_month"`
		}
		var body req
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad body", 400)
			return
		}
		id, err := s.CreateWithInstallments(r.Context(), app.CreatePurchaseInput{
			UserID: userID, CardID: cid64, ProductName: body.ProductName, Description: body.Description,
			TotalCents: body.TotalCents, Installments: body.Installments, FirstMonth: body.FirstMonth,
		})
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, 201, map[string]any{"purchase_id": id})
	}
}

// getInvoiceHandler godoc
// @Summary      Consultar fatura
// @Description  Retorna os detalhes de uma fatura específica
// @Tags         invoices
// @Produce      json
// @Security     BearerAuth
// @Param        card_id path int true "ID do cartão"
// @Param        month query string true "Mês da fatura (YYYY-MM)"
// @Success      200 {object} app.InvoiceView
// @Failure      400 {string} string "error"
// @Router       /cards/{card_id}/invoices [get]
func getInvoiceHandler(s *app.InvoiceService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := UserIDFromCtx(r.Context())
		cid64, _ := strconv.ParseInt(chi.URLParam(r, "card_id"), 10, 64)
		month := r.URL.Query().Get("month")
		iv, err := s.Get(r.Context(), userID, cid64, month)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, 200, iv)
	}
}

// payInvoiceHandler godoc
// @Summary      Pagar fatura
// @Description  Marca uma fatura como paga
// @Tags         invoices
// @Produce      json
// @Security     BearerAuth
// @Param        card_id path int true "ID do cartão"
// @Param        month path string true "Mês da fatura (YYYY-MM)"
// @Success      200 {object} object{status=string}
// @Failure      400 {string} string "error"
// @Router       /cards/{card_id}/invoices/{month}/pay [post]
func payInvoiceHandler(s *app.InvoiceService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := UserIDFromCtx(r.Context())
		cid64, _ := strconv.ParseInt(chi.URLParam(r, "card_id"), 10, 64)
		month := chi.URLParam(r, "month")
		if err := s.Pay(r.Context(), userID, cid64, month); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, 200, map[string]string{"status": "PAID"})
	}
}

func Addr() string {
	if a := os.Getenv("HTTP_ADDR"); a != "" {
		return a
	}
	return ":8080"
}
