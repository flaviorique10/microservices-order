# Microsserviço de Order - Arquitetura Hexagonal em Go

Este é o microsserviço responsável pelo gerenciamento de pedidos, desenvolvido em Go (Golang) utilizando os conceitos de **Arquitetura Hexagonal (Ports and Adapters)** e comunicação via **gRPC**.

---

## 🛠️ Tecnologias Utilizadas

* **Go 1.26+**
* **gRPC / Protocol Buffers**
* **GORM (ORM)**
* **MySQL (via Docker)**

---

## ⚠️ Aviso sobre o ambiente local (`go.mod`)

Este projeto consome os contratos gRPC gerados no repositório `microservices-proto`. Como as dependências estão configuradas localmente para avaliação, **atenção ao clonar os repositórios**:

Se você clonar ambos os repositórios lado a lado no mesmo diretório, será necessário ajustar a diretiva `replace` no arquivo `go.mod` deste projeto para voltar apenas um nível de diretório:

```go
// Mude de:
replace github.com/flaviorique10/microservices-proto/golang/order => ../../microservices-proto/golang/order

// Para:
replace github.com/flaviorique10/microservices-proto/golang/order => ../microservices-proto/golang/order
```

---

# 🚀 Como executar o projeto

## 1. Subir o Banco de Dados (MySQL)

Certifique-se de ter o Docker instalado e rodando.

Execute o comando abaixo para iniciar o container do banco de dados:

```bash
docker run -d \
  -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD=minhasenha \
  -e MYSQL_DATABASE=order \
  --name mysql-order \
  mysql
```

---

## 2. Instalar as dependências e iniciar o servidor

Com o banco rodando, execute os comandos abaixo para baixar as dependências e iniciar o servidor Go.

As tabelas serão criadas automaticamente via GORM.

```bash
go mod tidy
```

```bash
DATA_SOURCE_URL="root:minhasenha@tcp(127.0.0.1:3306)/order?parseTime=true" \
APPLICATION_PORT=3000 \
ENV=development \
go run cmd/main.go
```

O servidor ficará rodando e escutando na porta `3000`.

---

## 3. Realizar um teste (Client gRPC)

Abra um novo terminal e utilize o `grpcurl` para simular a criação de um pedido:

```bash
grpcurl -d '{
  "costumer_id": 123,
  "order_items": [
    {
      "product_code": "prod",
      "quantity": 4,
      "unit_price": 12
    }
  ]
}' -plaintext localhost:3000 Order/Create
```

### ✅ Resposta esperada

A resposta esperada deve retornar o ID do pedido criado no banco de dados:

```json
{
  "orderId": 1
}
```
