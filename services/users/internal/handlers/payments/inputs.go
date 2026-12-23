package payments

import "github.com/kunalPisolkar24/detectAI/services/users/internal/services"

type Dependencies struct {
	Payments services.PaymentService
}
