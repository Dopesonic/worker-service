package eorder

import (
	"context"
	"errors"

	"github.com/Dopesonic/worker-service/internal/app/entity"
	ehandler "github.com/Dopesonic/worker-service/internal/app/handler/event"
	"github.com/Dopesonic/worker-service/internal/pkg/broker"
	"github.com/rs/zerolog/log"
)

type handler struct{}

func NewHandler() ehandler.OrderCreated {
	return &handler{}
}

func (h *handler) CallbackOrderCreated(
	ctx context.Context, ev *entity.EventOrderCreated, _ []broker.Header,
) error {
	log.Info().Ctx(ctx).EmbedObject(ev).Msg("Получено событие order.created")

	if ev.OrderGUID == "" {
		return broker.NotCriticalError(errors.New("order guid is empty"))
	}

	return nil
}
