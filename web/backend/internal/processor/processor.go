package processor

import (
	"github.com/Alonza0314/quant-tranc/web/backend/internal/context"
	"github.com/Alonza0314/quant-tranc/web/backend/internal/history"
	"github.com/Alonza0314/quant-tranc/web/backend/internal/market"
	"github.com/Alonza0314/quant-tranc/web/backend/logger"
	"time"
)

type ProcessorIE struct {
	Username string
	Password string

	JwtSecret    string
	JwtExpiresIn time.Duration

	*context.SystemContext

	QuoteSource    *market.QuoteSource
	OverviewSource *market.OverviewSource
	StockSource    *market.StockSource
	History        *history.Syncer

	*logger.BackendLogger
}

type Processor struct {
	username string
	password string

	jwtSecret    string
	jwtExpiresIn time.Duration

	*context.SystemContext

	quoteSource    *market.QuoteSource
	overviewSource *market.OverviewSource
	stockSource    *market.StockSource
	history        *history.Syncer

	*logger.BackendLogger
}

func NewProcessor(ie *ProcessorIE) *Processor {
	return &Processor{
		username: ie.Username,
		password: ie.Password,

		jwtSecret:    ie.JwtSecret,
		jwtExpiresIn: ie.JwtExpiresIn,

		SystemContext: ie.SystemContext,

		quoteSource:    ie.QuoteSource,
		overviewSource: ie.OverviewSource,
		stockSource:    ie.StockSource,
		history:        ie.History,

		BackendLogger: ie.BackendLogger,
	}
}

func (p *Processor) Release() {
	p.ProcLog.Infoln("Release processor...")

	p.history.Stop()

	p.SystemContext.Release()

	p.ProcLog.Infoln("Processor released")
}
