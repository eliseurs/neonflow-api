-- Situação do cadastro do veículo (RN-01.11; minutas V15: 01 §6.4, 02 A.2, 04 §2.3): só o carro aprovado
-- aparece no site e aceita reserva ou pedido. Separada do estado operacional (manutenção, reservado) e da reserva.
ALTER TABLE vehicles ADD COLUMN listing_status TEXT NOT NULL DEFAULT 'pendente_titularidade'
    CHECK (listing_status IN ('pendente_titularidade', 'pendente_autorizacao', 'pendente_seguro',
                              'pendente_vistoria', 'aprovado', 'bloqueado'));

-- Situação inicial (fundador, 07/12/2026): frota própria aprovada; carro de parceiro volta para verificação.
UPDATE vehicles SET listing_status = 'aprovado' WHERE owner_partner_id IS NULL;

-- Histórico das situações, só de inclusão. user_id nulo = mudança feita pelo sistema (migração).
CREATE TABLE IF NOT EXISTS vehicle_listing_events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id  UUID        NOT NULL REFERENCES vehicles (id),
    from_status TEXT,
    to_status   TEXT        NOT NULL,
    reason      TEXT        NOT NULL DEFAULT '',
    user_id     UUID        REFERENCES users (id),
    role        TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS vehicle_listing_events_vehicle_idx ON vehicle_listing_events (vehicle_id, created_at);

INSERT INTO vehicle_listing_events (vehicle_id, to_status, reason)
SELECT id, listing_status, 'situação inicial (frota própria aprovada, carro de parceiro em verificação)' FROM vehicles;

CREATE OR REPLACE FUNCTION vehicle_listing_append_only() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'histórico da situação do veículo não pode ser alterado nem apagado' USING ERRCODE = 'P0001';
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS vehicle_listing_events_append_only ON vehicle_listing_events;
CREATE TRIGGER vehicle_listing_events_append_only BEFORE UPDATE OR DELETE ON vehicle_listing_events
    FOR EACH ROW EXECUTE FUNCTION vehicle_listing_append_only();
