# Microsserviço de Order - Arquitetura Hexagonal em Go

Este é o microsserviço responsável pelo gerenciamento de pedidos, desenvolvido em Go (Golang) utilizando os conceitos de **Arquitetura Hexagonal (Ports and Adapters)** e comunicação via **gRPC**.

## 🛠️ Tecnologias Utilizadas
* **Go 1.26+**
* **gRPC / Protocol Buffers**
* **GORM (ORM)**
* **MySQL (via Docker)**

## ⚠️ Aviso sobre o ambiente local (go.mod)
Este projeto consome os contratos gRPC gerados no repositório `microservices-proto`. Como as dependências estão configuradas localmente para avaliação, **atenção ao clonar os repositórios**:

Se você clonar ambos os repositórios lado a lado no mesmo diretório, será necessário ajustar a diretiva `replace` no arquivo `go.mod` deste projeto para voltar apenas um nível de diretório:
```go
// Mude de:
replace [github.com/flaviorique10/microservices-proto/golang/order](https://github.com/flaviorique10/microservices-proto/golang/order) => ../../microservices-proto/golang/order

// Para:
replace [github.com/flaviorique10/microservices-proto/golang/order](https://github.com/flaviorique10/microservices-proto/golang/order) => ../microservices-proto/golang/order
