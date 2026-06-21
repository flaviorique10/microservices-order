package payment_adapter

import (
    "context"
    "log"
    "time"

    "github.com/flaviorique10/microservices-proto/golang/payment"
    "github.com/flaviorique10/microservices/order/internal/application/core/domain"
    grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/retry"
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/credentials/insecure"
    "google.golang.org/grpc/status"
)

type Adapter struct {
    payment payment.PaymentClient
}

func NewAdapter(paymentServiceUrl string) (*Adapter, error) {
    var opts []grpc.DialOption

    // Configurando o mecanismo de retry (retransmissão automática)
	opts = append(opts,
		grpc.WithUnaryInterceptor(grpc_retry.UnaryClientInterceptor(
			grpc_retry.WithCodes(codes.Unavailable, codes.ResourceExhausted),
			grpc_retry.WithMax(5),
			grpc_retry.WithBackoff(grpc_retry.BackoffLinear(time.Second)),
		)),
	)

    opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
    conn, err := grpc.Dial(paymentServiceUrl, opts...)
    if err != nil {
        return nil, err
    }
    client := payment.NewPaymentClient(conn)
    return &Adapter{payment: client}, nil
}

func (a *Adapter) Charge(order *domain.Order) error {
    // Definindo um deadline de 2 segundos para a requisição
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

    _, err := a.payment.Create(ctx, &payment.CreatePaymentRequest{
        UserId:     order.CustomerID,
        OrderId:    order.ID,
        TotalPrice: order.TotalPrice(),
    })
    if err != nil {
        if status.Code(err) == codes.DeadlineExceeded {
			log.Println("Aviso: Tempo de requisicao ultrapassado (Deadline Exceeded). O servico de pagamento demorou mais de 2 segundos.")
		} else {
			log.Printf("Failed to charge payment: %v", err)
		}
    }
    return err
}