package inference

import inferenceclient "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/inference"

type Dependencies struct {
	Client inferenceclient.Client
	Gate   UsageGate
}
