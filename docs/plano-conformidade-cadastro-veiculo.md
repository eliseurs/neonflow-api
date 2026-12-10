# Plano de conformidade — cadastro do veículo, titularidade e fornecedor

> **Estado em 07/12/2026:** Fase 1 implementada (RN-01.11, `V26_situacao_cadastro_veiculo`); fases 2 a 5 aguardam decisões (PEN-80). Fonte: minutas v0.4 do pacote V15 (07/11/2026, Drive `09_CONTRATOS_V15_REVISAO_JURIDICA_E_DEV_2026-11-07`) e `05_ESPECIFICACAO_DEV_V15.md`. As minutas não foram homologadas (PEN-71); este plano prepara o sistema para elas sem publicar contrato nenhum.

## Objetivo

Fazer o sistema cumprir o que as minutas exigem do cadastro de veículo e da identificação das partes:

| # | Exigência | Fonte | Hoje |
|---|---|---|---|
| E1 | Carro só é publicado depois de verificados titular ou autorização, documento, seguro compatível com locação remunerada e vistoria; sem comprovação, **bloquear publicação** | 01 §6.4; 02 A.2, B.3; 04 §2.1, §2.3(c) | Site e reserva aceitam qualquer carro fora de manutenção (`photo_repository.go:41`, `booking_repository.go:60,138`, `siterequest_repository.go:37`) |
| E2 | Separar titular registral, quem cadastrou, locador contratual e quem recebe o repasse | 04 §2.1; spec V15 | Só `vehicles.owner` (texto) e `owner_partner_id`, que faz os três papéis; o repasse vai para ele (`V11:36`) |
| E3 | Guardar a prova da titularidade ou da autorização (escrita, procuração, título), com acesso restrito e retenção LGPD | 02 A.1; 04 §2.3; spec V15 (`evidence_id`) | Nada (RN-07.7: só dados básicos) |
| E4 | Prestador por módulo: locador PF (A), locadora PJ (B), motorista (C), operador de transfer (D), organizador de passeio (E); cadastro pessoal não habilita veículo nem modalidade | 02 §2.2, módulos A–E | `partners` com `is_owner`, `is_driver`, `is_referrer`; sem CPF/CNPJ, operador ou organizador |
| E5 | Transfer: fornecedor, motorista e veículo identificados à parte | 02 §3.2; 05 §1.1, §3.1 | `driver_partner_id` e `vehicle_id`; sem fornecedor |
| E6 | Toda reserva informa o fornecedor contratual responsável | 01 §2.2 | Não existe |
| E7 | Quadro da Ordem 04 com legitimidade de disponibilização e cobertura (seguradora, apólice, franquia) | 04, quadro da locação | `terms.Quadro` sem esses campos (`terms/entity.go:63-72`) |

Já conforme, manter: transfer não exige procuração só porque o CRLV-e está em outro nome (02 C.3, 05 §3.1); percentual congelado no lançamento do repasse (`V11`).

## Decisões necessárias

Nada abaixo deve ser inventado no código. Cada item vira PEN nova ou atualiza uma existente.

| ID | Decisão | Quem | Trava |
|---|---|---|---|
| D1 | Modelo contratual: Neon Flow intermediador (parceiro é o locador) ou central operando a frota | Fundador + jurídico (**PEN-70**) | Fases 2 e 5 |
| D2 | Retenção, base legal e acesso a CRLV, autorização, procuração, apólice e CPF/CNPJ | Fundador + jurídico (**PEN-48**) | Fases 3 e 4 |
| D3 | Quem aprova a publicação do veículo | Fundador | **Decidido 07/12/2026: só o admin** (`frota.aprovar`) |
| D4 | Situação inicial dos carros já cadastrados | Fundador | **Decidido 07/12/2026:** frota própria (sem `owner_partner_id`) entra `aprovado`; carro de parceiro entra `pendente_titularidade` |
| D5 | Mudar placa ou titular de um carro aprovado o devolve para verificação? | Fundador | **Decidido 07/12/2026: sim**, volta para `pendente_titularidade` |
| D6 | Dono do carro usado no transfer recebe? Base e percentual | Fundador (**PEN-67**) | Fase 5 |
| D7 | Seguradora, apólice e franquia efetivas | Fundador + jurídico (**PEN-71**, PEN-03) | Fases 3 e 5 |

## Fase 1 — Trava de publicação (E1)

Não depende de D1, D2 nem D7. Atende o risco imediato. Os estados vêm da spec V15.

**Regra nova (RN-01.11, em `01-frota.md`):** o veículo tem uma situação de cadastro, separada do estado operacional (manutenção, reservado, em locação) e da situação da reserva: `pendente_titularidade`, `pendente_autorizacao`, `pendente_seguro`, `pendente_vistoria`, `aprovado`, `bloqueado`. Só `aprovado` aparece no site e aceita reserva ou pedido. O transfer não usa essa trava (02 C.3).

**Banco — `V26_situacao_cadastro_veiculo`:**
- `vehicles.listing_status TEXT NOT NULL` com `CHECK` nos seis valores; preenchimento inicial conforme D4.
- `vehicle_listing_events (id, vehicle_id, from_status, to_status, reason, user_id, role, created_at)`: append-only, com trigger que recusa `UPDATE` e `DELETE` (mesmo padrão de `contract_append_only`, ADR-0015). Motivo obrigatório em `bloqueado` e em toda volta para pendente.
- Evento inicial com motivo "situação inicial (migração)" para cada carro.
- `down` testado.

**API:**
- `fleet`: `listing.Next(atual, alvo, papel)` valida a transição. `aprovado` só com a permissão de D3; `bloqueado` e pendências com `operacao`. `POST /api/vehicles/:id/listing` (`{status, reason}`) e `GET /api/vehicles/:id/listing-events`. A alteração trava o veículo (`FOR UPDATE`) e grava o evento na mesma transação.
- Conforme D5: `PUT /api/vehicles/:id` que troca placa ou `owner_partner_id` de carro aprovado o devolve para `pendente_titularidade`, com evento.
- Cadastro novo nasce em `pendente_titularidade`.
- Filtro `listing_status = 'aprovado'` em: `publicCar` (site), `queryAvailable` e a criação da reserva (`booking_repository.go:60,138`), orçamento e pedido do site (`siterequest_repository.go:37`) e a confirmação do pedido pela central. Erro novo: `ErrVehicleNotListed`, "veículo não liberado para locação" (409).
- `GET /api/vehicles` e a área do parceiro (RN-07.9) devolvem a situação.
- `authz`: permissão `frota.aprovar`, conforme D3.

**App (`neonflow-app`):** selo da situação e ação "alterar situação" com motivo na frota e na ficha do carro; histórico das situações; selo na área do parceiro; artigo da Central de Ajuda sobre frota atualizado (`src/modules/help/content/`).

**Testes:**
- Unitários: todas as transições de `listing.Next`, incluindo as proibidas e a permissão.
- Integração:
  - carro pendente não aparece no site;
  - reserva, orçamento e pedido do site são recusados para carro pendente;
  - confirmar um pedido cujo carro foi bloqueado depois é recusado;
  - o trigger recusa `UPDATE` e `DELETE` nos eventos;
  - a migration preenche conforme D4;
  - trocar a placa de um carro aprovado o devolve para pendente.
- Cobertura de `internal/` ≥ 80%.

**Pronto quando:** nenhum caminho público ou da central reserva carro não aprovado, e toda mudança de situação tem autor, papel, motivo e data.

## Fase 2 — Papéis do veículo (E2)

Depende de D1.

- `V27_papeis_do_veiculo`:
  - `listing_partner_id` (quem cadastrou; nulo quando a central cadastra a frota própria) e `created_by_user_id`;
  - `contractual_supplier_partner_id` (locador contratual; nulo significa Neon Flow, se D1 permitir);
  - `payout_partner_id` (quem recebe o repasse).
  - Preenchimento inicial a partir de `owner_partner_id`; depois `owner_partner_id` sai, em migration separada, quando ninguém mais o ler.
  - Titular registral: `registered_owner_name`. O documento (CPF/CNPJ) entra só na fase 3 (D2).
- Repasse (`payout`): passa a usar `payout_partner_id`. Teste de regressão: o mesmo valor para as reservas atuais.
- Regra derivada das minutas: titular registral diferente de `listing_partner_id` exige autorização; sem ela o carro fica em `pendente_autorizacao` e não pode ir para `aprovado` (fecha a matriz da spec V15).
- Área do parceiro: "meus carros" passa a usar o papel certo (a definir com D1: locador ou recebedor).

## Fase 3 — Evidências documentais (E3)

Depende de D2 e D7.

- `vehicle_evidence (id, vehicle_id, kind [crlv, autorizacao, procuracao, titulo, apolice, vistoria], storage_key, verified_by, verified_at, valid_until, notes)`, append-only. O arquivo vai para o bucket privado (ADR-0014), com permissão própria de leitura e prazo de retenção de D2.
- `aprovado` passa a exigir as evidências da matriz:
  - titular confere: CRLV, apólice compatível e vistoria;
  - titular não confere: as mesmas, mais autorização, procuração ou título.
- A transição confere isso no servidor.
- O evento de situação guarda o `evidence_id` que a sustentou (spec V15).
- Vencimento da apólice ou da autorização volta o carro para pendente. É uma rotina, e a regra precisa de decisão do fundador.

## Fase 4 — Prestador por módulo (E4)

Depende de D2 e PEN-71.

- `partners`: `person_type` (`pf`, `pj`), documento (após D2), representante com poderes (PJ) e papéis `is_operator` (D) e `is_tour_organizer` (E).
- `partner_modules (partner_id, module [A–E], status, accepted_version_id, approved_by, approved_at)`: o aceite do Contrato 02 por módulo usa `contract_acceptances` (V21). A aprovação do cadastro pessoal não habilita o módulo (02 §2.2).
- Ligar um veículo a um parceiro como locador exige o módulo A ou B aprovado.

## Fase 5 — Fornecedor na reserva e quadros das ordens (E5, E6, E7)

Depende de D1, D6 e D7.

- `bookings.supplier_snapshot` (nome, papel e documento parcial do locador contratual, congelados na confirmação). O mesmo no transfer, com `operator_partner_id` separado de `driver_partner_id`.
- `terms.Quadro` da Ordem 04 ganha:
  - legitimidade: titular confere, ou ID da autorização, mais a situação da verificação;
  - cobertura: seguradora, apólice, vigência e franquia vindas da evidência;
  - fornecedor contratual.
- O comprovante não expõe o documento completo (spec V15).
- Quadro da Ordem 05 com fornecedor, motorista e veículo (05 §1.1).
- Repasse do transfer ao dono do carro, conforme D6.

## Ordem e dependências

```
Fase 1 (agora) ──► Fase 2 (D1) ──► Fase 3 (D2, D7) ──► Fase 5 (D1, D6, D7)
                                └─► Fase 4 (D2, PEN-71)
```

Cada fase é um PR por repositório, com migration `up`/`down`, testes, `.claude/specs.md`, RN e artigo da Central de Ajuda atualizados no mesmo ciclo.

## Fora deste plano

- Programa de indicações, Módulo B do Contrato 03 (parceiro indica parceiro, teto, 3 operações).
- Ordem 06 (passeio) e o fluxo de reserva de passeio.
- Revisão jurídica, convite e MFA da revisora (PEN-68) e PDF e diff (PEN-69).
