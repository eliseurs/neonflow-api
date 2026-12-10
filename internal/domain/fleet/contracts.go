package fleet

import (
	"context"
	"time"
)

type Repository interface {
	List(ctx context.Context) ([]Vehicle, error)
	FindByID(ctx context.Context, id string) (Vehicle, error)
	// Create grava o veículo em verificação; Update devolve para verificação o carro aprovado que
	// trocou de placa ou de proprietário (RN-01.11). Os dois registram o histórico em nome do ator.
	Create(ctx context.Context, v VehicleRequest, by Actor) (Vehicle, error)
	Update(ctx context.Context, id string, v VehicleRequest, by Actor) (Vehicle, error)
	// SetListing muda a situação do cadastro com o veículo travado; mesma situação é ErrListingUnchanged.
	SetListing(ctx context.Context, id string, req ListingRequest, by Actor) (Vehicle, error)
	ListingEvents(ctx context.Context, id string) ([]ListingEvent, error)
	// Stats do período [since, agora): de um carro (id) ou de todos (id vazio).
	Stats(ctx context.Context, id string, since time.Time) ([]Stats, error)
}

type Service interface {
	List(ctx context.Context) ([]Vehicle, error)
	Get(ctx context.Context, id string) (Vehicle, error)
	Create(ctx context.Context, req VehicleRequest, by Actor) (Vehicle, error)
	Update(ctx context.Context, id string, req VehicleRequest, by Actor) (Vehicle, error)
	SetListing(ctx context.Context, id string, req ListingRequest, by Actor) (Vehicle, error)
	ListingEvents(ctx context.Context, id string) ([]ListingEvent, error)
	// Comparison é o desempenho de toda a frota nos últimos 12 meses.
	Comparison(ctx context.Context) ([]Stats, error)
	VehicleStats(ctx context.Context, id string) (Stats, error)
}

type Logger interface {
	Error(msg string, args ...any)
}
