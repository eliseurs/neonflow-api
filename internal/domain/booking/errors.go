package booking

import "errors"

var (
	ErrBookingNotFound      = errors.New("reserva não encontrada")
	ErrVehicleNotFound      = errors.New("veículo não encontrado")
	ErrVehicleInMaintenance = errors.New("veículo em manutenção não aceita reservas")
	// ErrVehicleNotListed: o cadastro do carro não foi aprovado (RN-01.11).
	ErrVehicleNotListed     = errors.New("veículo não liberado para locação")
	ErrPeriodUnavailable    = errors.New("período indisponível para este veículo")
	ErrVehicleRequired      = errors.New("veículo é obrigatório")
	ErrClientNameRequired   = errors.New("nome do cliente é obrigatório")
	ErrInvalidDate          = errors.New("data e hora inválidas: use AAAA-MM-DDTHH:MM")
	ErrInvalidPeriod        = errors.New("a devolução deve ser depois da retirada")
	ErrInvalidCheck         = errors.New("conferência inválida")
	ErrChecksPending        = errors.New("conferências pendentes")
	ErrStageFinal           = errors.New("reserva encerrada ou cancelada não muda de etapa")
	ErrNotCancelable        = errors.New("só reservas em preparação ou confirmadas podem ser canceladas")
	ErrStageChanged         = errors.New("a reserva mudou de etapa; recarregue e tente de novo")
	ErrAwaitingChecklist    = errors.New("o veículo aguarda o checklist de devolução de outra reserva")
	ErrVehicleInUse         = errors.New("o veículo ainda está em locação em outra reserva")
	ErrFutureTime           = errors.New("a hora informada ainda não chegou")
	ErrReturnBeforeDelivery = errors.New("a devolução precisa ser depois da entrega")
	ErrInvalidKmPlan        = errors.New("plano de km inválido: use livre ou limitado")
	ErrKmPlanUnavailable    = errors.New("o veículo não tem limite de km cadastrado; use km livre ou cadastre o limite")
	ErrKmRequired           = errors.New("informe a quilometragem do odômetro")
	ErrInvalidKm            = errors.New("a quilometragem não pode ser negativa")
	ErrKmBeforeDelivery     = errors.New("a quilometragem da devolução não pode ser menor que a da entrega")
	ErrReferrerNotFound     = errors.New("parceiro indicador não encontrado")
	ErrCustomerNotFound     = errors.New("cliente não encontrado")
	ErrPhotosRequired       = errors.New("envie ao menos uma foto da devolução antes de marcar o item Fotos")
	// ErrBelowMinDays: o período tem menos diárias que o mínimo do carro (RN-02.32); a mensagem
	// mostrada vem de MinDaysError, com o número.
	ErrBelowMinDays = errors.New("período menor que o mínimo de diárias do carro")
)
