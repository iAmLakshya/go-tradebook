package strategy

import (
	"github.com/iAmLakshya/go-tradebook/internal/account"
	"github.com/iAmLakshya/go-tradebook/internal/types"
)

// DJATRParams holds the parameters for the DJATR strategy
type DJATRParams struct {
	ATRPeriod      int
	ATRMultiplier  float64
	RiskPercentage float64
	RiskRatio      float64
	StopLossPips   int
}

// DefaultDJATRParams returns sensible default parameters
func DefaultDJATRParams() DJATRParams {
	return DJATRParams{
		ATRPeriod:      14,
		ATRMultiplier:  1.5,
		RiskPercentage: 1.0,
		RiskRatio:      2.0,
		StopLossPips:   50,
	}
}

// DJATRStrategy implements a simple ATR-based strategy
type DJATRStrategy struct {
	*Base
	params    DJATRParams
	atr       *ATR
	atrCandle *ATRCandle
}

// NewDJATRStrategy creates a new DJATR strategy instance
func NewDJATRStrategy(symbol, period string, params DJATRParams) *DJATRStrategy {
	return &DJATRStrategy{
		Base: NewBaseStrategy(
			symbol,
			period,
			params.RiskPercentage,
			params.RiskRatio,
			0,
			params.StopLossPips,
		),
		params:    params,
		atr:       NewATR(params.ATRPeriod),
		atrCandle: NewATRCandle(params.ATRPeriod, params.ATRMultiplier, 1.5, true),
	}
}

// OnBar processes each bar and returns trading signals
func (s *DJATRStrategy) OnBar(bars []types.Bar, currentIndex int, acc *account.Account) []types.Signal {
	if currentIndex < 0 || currentIndex >= len(bars) {
		return nil
	}

	bar := bars[currentIndex]

	// Update indicators
	s.atr.Update(bar)
	s.atrCandle.Update(bar)

	// Wait for indicators to warm up
	if !IndicatorsReady(s.atr, s.atrCandle) {
		return nil
	}

	// Skip if already in a position
	if acc.PositionCount() > 0 {
		return nil
	}

	// Check for ATR candle violation (potential reversal signal)
	if s.atrCandle.Value() > 0 {
		// Determine direction based on candle colour
		if bar.Close > bar.Open {
			// Bullish candle - look for short (fade the move)
			return []types.Signal{OpenShort(s, bar, acc)}
		} else {
			// Bearish candle - look for long (fade the move)
			return []types.Signal{OpenLong(s, bar, acc)}
		}
	}

	return nil
}

// GetRiskPercentage returns the risk percentage per trade
func (s *DJATRStrategy) GetRiskPercentage() float64 {
	return s.riskPercentage
}

// GetRiskRatio returns the risk:reward ratio
func (s *DJATRStrategy) GetRiskRatio() float64 {
	return s.riskRatio
}

// GetBalanceToRisk returns the balance to use for risk calculations
func (s *DJATRStrategy) GetBalanceToRisk() float64 {
	return s.balanceToRisk
}

// GetStopLossPips returns the stop loss in pips
func (s *DJATRStrategy) GetStopLossPips() int {
	return s.stopLossPips
}

// GetSymbol returns the trading symbol
func (s *DJATRStrategy) GetSymbol() string {
	return s.symbol
}

// GetPeriod returns the timeframe period
func (s *DJATRStrategy) GetPeriod() string {
	return s.period
}
