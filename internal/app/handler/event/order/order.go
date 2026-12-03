package eorder

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Dopesonic/worker-service/internal/app/entity"
	ehandler "github.com/Dopesonic/worker-service/internal/app/handler/event"
	"github.com/Dopesonic/worker-service/internal/app/service"
	"github.com/Dopesonic/worker-service/internal/pkg/broker"
	"github.com/rs/zerolog/log"
)

type handler struct {
	delivery service.Delivery
	bus      broker.Bus[entity.EventOrderDeliveryCalculated]
}

func NewHandler(
	delivery service.Delivery,
	bus broker.Bus[entity.EventOrderDeliveryCalculated],
) ehandler.OrderCreated {
	return &handler{delivery, bus}
}

func (h *handler) CallbackOrderCreated(
	ctx context.Context, ev *entity.EventOrderCreated, _ []broker.Header,
) error {
	log.Info().
		Ctx(ctx).
		EmbedObject(ev).
		Msg("Получено событие order.created")

	if ev.OrderGUID == "" {
		return broker.NotCriticalError(fmt.Errorf("order.created: empty order_guid"))
	}

	deliveryPrice, err := h.delivery.Calculate(ctx, ev.Currency)
	if err != nil {
		err = fmt.Errorf("calculate delivery for order %s: %w", ev.OrderGUID, err)
		if errors.Is(err, entity.ErrFixerCurrencyNotFound) {
			return broker.NotCriticalError(fmt.Errorf("order.created: fixer_currency_not_found: %w", err))
		}
		return err
	}

	out := &entity.EventOrderDeliveryCalculated{
		OrderGUID:     ev.OrderGUID,
		DeliveryPrice: deliveryPrice,
		Currency:      ev.Currency,
		CalculatedAt:  time.Now().UTC().Format(time.RFC3339),
	}

	if err := h.bus.Send(
		ctx,
		out,
		entity.BrokerHeaderOrderDeliveryCalculatedType(),
		entity.BrokerHeaderOrderDeliveryCalculatedEventID(),
	); err != nil {
		return fmt.Errorf("publish order.delivery.calculated for order %s: %w", ev.OrderGUID, err)
	}

	log.Info().
		Ctx(ctx).
		EmbedObject(out).
		Msg("Опубликовано событие order.delivery.calculated")

	return nil
}
