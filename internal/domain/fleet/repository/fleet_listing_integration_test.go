//go:build integration

package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"neonflow-api/internal/domain/fleet"
	"neonflow-api/internal/infra/migrator"
	"neonflow-api/internal/testutil"
)

// Situação do cadastro (RN-01.11): nasce em verificação, muda só com histórico, e o carro aprovado que troca
// de placa ou de proprietário volta para verificação.
func TestFleetRepository_Listing(t *testing.T) {
	database := testutil.MigratedDB(t, "../../../../sql/migrations")
	repo := NewFleetRepository(database)
	ctx := context.Background()

	var adminID, partnerID string
	require.NoError(t, database.QueryRowContext(ctx,
		`INSERT INTO users (name, email, password_hash, role) VALUES ('Admin', 'admin@neonflow.test', 'x', 'admin') RETURNING id`).Scan(&adminID))
	require.NoError(t, database.QueryRowContext(ctx,
		`INSERT INTO partners (name, is_owner, referral_code) VALUES ('Dono', true, 'OWN234') RETURNING id`).Scan(&partnerID))
	admin := fleet.Actor{UserID: adminID, Role: "admin"}

	req := fleet.VehicleRequest{Plate: "TST1A23", Name: "Sedã Teste", Category: "economy", Owner: "Neon Flow",
		Seats: 5, Gear: "manual", DailyRateCents: 10000}
	v, err := repo.Create(ctx, req, admin)
	require.NoError(t, err)
	assert.Equal(t, fleet.ListingPendenteTitularidade, v.ListingStatus, "cadastro novo nasce em verificação")

	_, err = repo.SetListing(ctx, v.ID, fleet.ListingRequest{Status: fleet.ListingPendenteTitularidade, Reason: "x"}, admin)
	assert.ErrorIs(t, err, fleet.ErrListingUnchanged)
	_, err = repo.SetListing(ctx, "00000000-0000-0000-0000-000000000000", fleet.ListingRequest{Status: fleet.ListingAprovado}, admin)
	assert.ErrorIs(t, err, fleet.ErrVehicleNotFound)

	approved, err := repo.SetListing(ctx, v.ID, fleet.ListingRequest{Status: fleet.ListingAprovado}, admin)
	require.NoError(t, err)
	assert.Equal(t, fleet.ListingAprovado, approved.ListingStatus)

	// Mudar a diária não mexe na situação; trocar o proprietário devolve para verificação (D5, 07/12/2026).
	req.DailyRateCents = 12000
	same, err := repo.Update(ctx, v.ID, req, admin)
	require.NoError(t, err)
	assert.Equal(t, fleet.ListingAprovado, same.ListingStatus)
	req.OwnerPartnerID = &partnerID
	moved, err := repo.Update(ctx, v.ID, req, admin)
	require.NoError(t, err)
	assert.Equal(t, fleet.ListingPendenteTitularidade, moved.ListingStatus)

	_, err = repo.SetListing(ctx, v.ID, fleet.ListingRequest{Status: fleet.ListingAprovado}, admin)
	require.NoError(t, err)
	req.Plate = "TST9Z99"
	replated, err := repo.Update(ctx, v.ID, req, admin)
	require.NoError(t, err)
	assert.Equal(t, fleet.ListingPendenteTitularidade, replated.ListingStatus, "placa nova também volta")

	events, err := repo.ListingEvents(ctx, v.ID)
	require.NoError(t, err)
	require.Len(t, events, 5)
	assert.Nil(t, events[0].FromStatus)
	assert.Equal(t, fleet.ReasonNewVehicle, events[0].Reason)
	assert.Equal(t, adminID, *events[0].UserID)
	assert.Equal(t, "admin", events[1].Role)
	assert.Equal(t, fleet.ListingAprovado, events[1].ToStatus)
	assert.Equal(t, fleet.ReasonOwnerChanged, events[2].Reason)
	assert.Equal(t, fleet.ListingAprovado, *events[2].FromStatus)

	// O histórico é só de inclusão.
	_, err = database.ExecContext(ctx, `UPDATE vehicle_listing_events SET reason = 'x'`)
	assert.ErrorContains(t, err, "não pode ser alterado")
	_, err = database.ExecContext(ctx, `DELETE FROM vehicle_listing_events`)
	assert.ErrorContains(t, err, "não pode ser alterado")
}

// V26: a frota própria entra aprovada e o carro de parceiro volta para verificação (D4, 07/12/2026).
func TestListingMigration(t *testing.T) {
	database := testutil.MigratedDB(t, "../../../../sql/migrations")
	ctx := context.Background()
	m := migrator.New(database, "../../../../sql/migrations")
	m.SetOutput(nil)
	require.NoError(t, m.Down(ctx), "desfaz a V26")

	var partnerID, own, partnerCar string
	require.NoError(t, database.QueryRowContext(ctx,
		`INSERT INTO partners (name, is_owner, referral_code) VALUES ('Dono', true, 'OWN234') RETURNING id`).Scan(&partnerID))
	require.NoError(t, database.QueryRowContext(ctx, `INSERT INTO vehicles (plate, name, category, owner, seats, gear, daily_rate_cents)
		VALUES ('TST1A23', 'Própria', 'economy', 'Neon Flow', 5, 'manual', 10000) RETURNING id`).Scan(&own))
	require.NoError(t, database.QueryRowContext(ctx, `INSERT INTO vehicles (plate, name, category, owner, seats, gear, daily_rate_cents, owner_partner_id)
		VALUES ('TST2B34', 'Do parceiro', 'economy', 'Dono', 5, 'manual', 10000, $1) RETURNING id`, partnerID).Scan(&partnerCar))

	require.NoError(t, m.Up(ctx))
	repo := NewFleetRepository(database)
	v, err := repo.FindByID(ctx, own)
	require.NoError(t, err)
	assert.Equal(t, fleet.ListingAprovado, v.ListingStatus)
	v, err = repo.FindByID(ctx, partnerCar)
	require.NoError(t, err)
	assert.Equal(t, fleet.ListingPendenteTitularidade, v.ListingStatus)
	events, err := repo.ListingEvents(ctx, partnerCar)
	require.NoError(t, err)
	require.Len(t, events, 1, "a situação inicial fica no histórico")
	assert.Nil(t, events[0].UserID, "mudança do sistema")
}
