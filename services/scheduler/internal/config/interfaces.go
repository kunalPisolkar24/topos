package config

import (
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config/adapters"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config/planes"
)

type Source = planes.Source

var (
	_ Source = (*planes.DevSource)(nil)
	_ Source = (*planes.ProdSource)(nil)

	_ planes.Plane = (*adapters.SecretsManagerAdapter)(nil)
	_ planes.Plane = (*adapters.ParameterStoreAdapter)(nil)
)
