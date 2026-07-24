package etl

import (
	"context"
	"database/sql"
	"socialScanner/internal/common"
	"socialScanner/internal/models"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/telegram"
	"time"

	"github.com/acaloiaro/neoq"
	"github.com/acaloiaro/neoq/jobs"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

const (
	// etlStartDelay gives the telegram client time to log in before the
	// first load; a not-ready client fails the run and waits for the next
	// tick anyway.
	etlStartDelay = time.Minute
	etlInterval   = 24 * time.Hour
)

type Service struct {
	ctx         context.Context
	cancel      context.CancelFunc
	config      *config.TelegramServiceConfig
	telegramCmd chan *telegram.ActionCommand
	analyzerCmd chan *analyzer.Command
	db          *sql.DB
	queue       neoq.Neoq
	tracer      trace.Tracer
	logger      *common.Logger
}

func NewService(
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	db *sql.DB,
	queue neoq.Neoq,
	telegramCmd chan *telegram.ActionCommand,
	analyzerCmd chan *analyzer.Command,
	tracer trace.Tracer,
	logger *common.Logger,
) (*Service, error) {
	s := &Service{
		config:      cfg,
		db:          db,
		queue:       queue,
		telegramCmd: telegramCmd,
		analyzerCmd: analyzerCmd,
		tracer:      tracer,
		logger:      logger,
	}
	s.ctx, s.cancel = context.WithCancel(ctx)

	return s, nil
}

func (s *Service) Run() error {
	s.logger.Sugar().Info("etl service start...")

	go s.processing()

	<-s.ctx.Done()
	return nil
}

func (s *Service) processing() {
	timer := time.NewTimer(etlStartDelay)
	defer timer.Stop()
	select {
	case <-s.ctx.Done():
		return
	case <-timer.C:
	}

	ticker := time.NewTicker(etlInterval)
	defer ticker.Stop()

	for {
		if err := LoadMessagesFromFolder(s.ctx, models.Approved, s.config, s.db, s.telegramCmd, s.tracer, s.logger); err != nil {
			s.logger.Error("etl load messages", zap.Error(err))
		}

		if _, err := s.queue.Enqueue(s.ctx, &jobs.Job{
			Queue:   config.EstimateMessagesQueueName,
			Payload: map[string]interface{}{},
		}); err != nil {
			s.logger.Error("failed etl estimate messages processing", zap.Error(err))
		}

		//if err := BulkEstimateMessages(s.ctx, s.config, s.db, s.analyzerCmd, s.tracer, s.logger); err != nil {
		//	s.logger.Error("etl estimate messages failed", zap.Error(err))
		//}
		//
		//if err := BulkFinallyMessages(s.ctx, s.config, s.db, s.analyzerCmd, s.tracer, s.logger); err != nil {
		//	s.logger.Error("etl finally estimate messages failed", zap.Error(err))
		//}

		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) Shutdown(ctx context.Context) error {
	s.cancel()

	return nil
}
