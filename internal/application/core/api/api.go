package api

import (
	"github.com/flaviorique10/microservices/order/internal/application/core/domain"
	"github.com/flaviorique10/microservices/order/internal/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Application struct {
	db ports.DBPort
	payment ports.PaymentPort
}

func NewApplication(db ports.DBPort, payment ports.PaymentPort) *Application {
	return &Application{
		db: db,
		payment: payment,
	}
}

func (a Application) PlaceOrder(order domain.Order) (domain.Order, error) {
	// 1. Validação: Não permitir pedidos com mais de 50 itens no total
	var totalQuantity int32
	for _, item := range order.OrderItems {
		totalQuantity += int32(item.Quantity)
	}
	
	if totalQuantity > 50 {
		return domain.Order{}, status.Errorf(codes.InvalidArgument, "Order cannot have more than 50 items in total")
	}

	// Salva o pedido inicial no banco 
	err := a.db.Save(&order)
	if err != nil {
		return domain.Order{}, err
	}

	// Faz a chamada gRPC para o microsserviço Payment
	paymentErr := a.payment.Charge(&order)
	if paymentErr != nil {
		// 2. Erro no pagamento (ex: valor > 1000). Atualiza o status para Canceled.
		order.Status = "Canceled"
		a.db.Save(&order) 
		return domain.Order{}, status.Errorf(codes.Internal, "payment failed: %v", paymentErr)
	}

	// 3. Sucesso! Atualiza o status para Paid.
	order.Status = "Paid"
	a.db.Save(&order) 

	return order, nil
}