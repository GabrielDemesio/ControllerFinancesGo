# 📖 Guia de Uso do Swagger

## Acessando a Documentação

1. Inicie a aplicação:
```bash
go run ./cmd/api
```

2. Abra o navegador em: **http://localhost:8080/swagger/index.html**

## Como Usar o Swagger UI

### 1. Registrar um Novo Usuário

1. Expanda o endpoint `POST /api/v1/auth/register`
2. Clique em **"Try it out"**
3. Edite o JSON de exemplo:
```json
{
  "name": "João Silva",
  "email": "joao@example.com",
  "password": "senha123"
}
```
4. Clique em **"Execute"**
5. Veja a resposta com o `user_id`

### 2. Fazer Login

1. Expanda o endpoint `POST /api/v1/auth/login`
2. Clique em **"Try it out"**
3. Use as credenciais criadas:
```json
{
  "email": "joao@example.com",
  "password": "senha123"
}
```
4. Clique em **"Execute"**
5. **Copie o `access_token` da resposta**

### 3. Autenticar no Swagger

1. Clique no botão **"Authorize"** (cadeado) no topo da página
2. No campo "Value", digite: `Bearer SEU_TOKEN_AQUI`
   - Exemplo: `Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...`
3. Clique em **"Authorize"**
4. Clique em **"Close"**

Agora você está autenticado e pode usar os endpoints protegidos! 🔐

### 4. Criar um Cartão

1. Expanda o endpoint `POST /api/v1/cards`
2. Clique em **"Try it out"**
3. Edite o JSON:
```json
{
  "name": "Nubank",
  "last4": "1234",
  "closing_day": 10,
  "due_day": 17
}
```
4. Clique em **"Execute"**
5. Anote o `card_id` retornado

### 5. Listar Cartões

1. Expanda o endpoint `GET /api/v1/cards`
2. Clique em **"Try it out"**
3. Clique em **"Execute"**
4. Veja a lista de todos os seus cartões

### 6. Criar uma Compra Parcelada

1. Expanda o endpoint `POST /api/v1/cards/{card_id}/purchases`
2. Clique em **"Try it out"**
3. Preencha o `card_id` (ex: 1)
4. Edite o JSON:
```json
{
  "product_name": "Notebook Dell",
  "description": "Notebook para trabalho",
  "total_cents": 300000,
  "installments": 12,
  "first_month": "2025-10"
}
```
5. Clique em **"Execute"**

**Nota**: `total_cents` é o valor em centavos (300000 = R$ 3.000,00)

### 7. Consultar Fatura

1. Expanda o endpoint `GET /api/v1/cards/{card_id}/invoices`
2. Clique em **"Try it out"**
3. Preencha:
   - `card_id`: 1
   - `month`: 2025-10
4. Clique em **"Execute"**
5. Veja os detalhes da fatura com todas as parcelas

### 8. Pagar Fatura

1. Expanda o endpoint `POST /api/v1/cards/{card_id}/invoices/{month}/pay`
2. Clique em **"Try it out"**
3. Preencha:
   - `card_id`: 1
   - `month`: 2025-10
4. Clique em **"Execute"**
5. A fatura será marcada como paga

## Dicas

### Códigos de Status HTTP

- **200 OK**: Requisição bem-sucedida
- **201 Created**: Recurso criado com sucesso
- **400 Bad Request**: Dados inválidos
- **401 Unauthorized**: Token inválido ou ausente
- **404 Not Found**: Recurso não encontrado

### Formato de Datas

- Use o formato `YYYY-MM` para meses (ex: `2025-10`)
- Datas completas: `YYYY-MM-DD` (ex: `2025-10-16`)

### Valores Monetários

Todos os valores são em **centavos**:
- R$ 10,00 = 1000 centavos
- R$ 100,50 = 10050 centavos
- R$ 3.000,00 = 300000 centavos

### Token JWT Expirado

Se você receber erro 401 após algum tempo:
1. Faça login novamente
2. Copie o novo token
3. Clique em "Authorize" e atualize o token

## Regenerando a Documentação

Se você modificar os comentários da API:

```bash
make swagger
```

Ou manualmente:

```bash
swag init -g cmd/api/main.go -o docs
```

## Estrutura dos Modelos

### Card (Cartão)
```json
{
  "id": 1,
  "user_id": 1,
  "name": "Nubank",
  "last_4": "1234",
  "closing_day": 10,
  "due_day": 17
}
```

### InvoiceView (Fatura)
```json
{
  "month": "2025-10",
  "status": "OPEN",
  "total_cents": 25000,
  "items": [
    {
      "installment_number": 1,
      "amount_cents": 25000,
      "paid": false
    }
  ]
}
```

## Troubleshooting

### Swagger não carrega
- Verifique se a aplicação está rodando
- Acesse http://localhost:8080/healthz para confirmar
- Verifique se não há erros no console

### Erro 401 em endpoints protegidos
- Certifique-se de que fez login
- Verifique se copiou o token completo
- Confirme que adicionou "Bearer " antes do token
- Verifique se o token não expirou (24 horas)

### Erro ao criar recursos
- Verifique o formato do JSON
- Confirme que todos os campos obrigatórios estão preenchidos
- Veja a mensagem de erro na resposta

---

**Desenvolvido com ❤️ usando Swagger/OpenAPI**

