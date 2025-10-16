package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"example.com/finance/internal/app"
	"example.com/finance/internal/infra/auth"
	"example.com/finance/internal/infra/db"
	httpx "example.com/finance/internal/infra/http"
	"github.com/joho/godotenv"

	_ "example.com/finance/docs" // Swagger docs
)

// @title           Controller Finances API
// @version         1.0
// @description     API REST para controle financeiro pessoal com gerenciamento de cartões de crédito, compras parceladas e faturas.
// @termsOfService  http://swagger.io/terms/

// @contact.name   Gabriel
// @contact.email  gabriel@example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Carrega variáveis de ambiente do arquivo .env
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	ctx := context.Background()
	store, err := db.Connect(ctx)
	if err != nil {
		log.Fatalf("db connect failed: %v", err)
	}
	jwt := &auth.JWT{Secret: []byte(os.Getenv("JWT_SECRET"))}
	authSvc := &app.AuthService{Users: db.Users{Store: store}, JWT: jwt}
	cardSvc := httpx.NewCardService(db.Cards{Store: store})
	purSvc := &app.PurchaseService{Purchases: db.Purchases{Store: store}, Insts: db.Installments{Store: store}, Invoices: db.Invoices{Store: store}, Clock: app.NewClock()}
	invSvc := &app.InvoiceService{Insts: db.Installments{Store: store}, Invoices: db.Invoices{Store: store}}

	srv := httpx.NewServer(authSvc, cardSvc, purSvc, invSvc, jwt)
	addr := httpx.Addr()
	log.Printf("server listening at %s", addr)
	log.Fatal(http.ListenAndServe(addr, srv.Mux))
}
