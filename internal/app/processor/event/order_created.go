package eprocessor

import (
	"context"
	"sync"

	"github.com/Dopesonic/worker-service/internal/app/entity"
	ehandler "github.com/Dopesonic/worker-service/internal/app/handler/event"
	"github.com/Dopesonic/worker-service/internal/app/processor"
	"github.com/Dopesonic/worker-service/internal/pkg/broker"
	"github.com/rs/zerolog/log"
)

type orderCreatedProc struct {
	h   ehandler.OrderCreated
	bus broker.Bus[entity.EventOrderCreated]
}

func NewOrderCreatedEventsCatcher(
	h ehandler.OrderCreated,
	bus broker.Bus[entity.EventOrderCreated],
) processor.Processor {
	return &orderCreatedProc{h, bus}
}

func (p *orderCreatedProc) StartAsync(ctx context.Context, wg *sync.WaitGroup) {
	topic := p.bus.QueueName()

	if err := p.bus.Subscribe(ctx, wg, p.h.CallbackOrderCreated); err != nil {
		log.Fatal().Err(err).Str("topic", topic).Msg("Failed to subscribe to order created")
	}

	log.Info().Str("topic", topic).Msg("subscription requested")
}
