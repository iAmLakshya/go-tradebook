# Go Tradebook

A backtesting engine for algorithmic trading strategies, written in Go. This framework enables rapid prototyping and validation of trading ideas against historical market data.

## Overview

Go Tradebook provides a modular architecture for developing, testing, and analysing quantitative trading strategies. It connects to the OANDA API for market data and offers a comprehensive suite of technical indicators.

```mermaid
graph TB
    subgraph Data Layer
        OANDA[OANDA API Client]
        BARS[(Bar Data)]
    end

    subgraph Core Engine
        ENGINE[Backtest Engine]
        ACCOUNT[Account Manager]
    end

    subgraph Strategy Layer
        STRATEGY[Strategy Interface]
        INDICATORS[Technical Indicators]
    end

    subgraph Output
        STATS[Statistics]
        PINE[Pine Script Export]
    end

    OANDA --> BARS
    BARS --> ENGINE
    ENGINE --> ACCOUNT
    STRATEGY --> ENGINE
    INDICATORS --> STRATEGY
    ENGINE --> STATS
    ENGINE --> PINE
```

## Features

- Event driven backtesting engine with realistic trade execution
- OANDA integration for fetching historical candlestick data
- Configurable technical indicators (EMA, SMA, ATR, custom ATR Candle)
- Position sizing based on risk percentage
- Automatic stop loss and take profit management
- Comprehensive trade statistics and performance metrics
- Pine Script export for TradingView visualisation

## Project Structure

```
go-tradebook/
├── cmd/
│   └── tradebook/          # Application entry point
├── internal/
│   ├── account/            # Position and trade management
│   ├── backtest/           # Core backtesting engine
│   ├── logging/            # Topic based debug logging
│   ├── oanda/              # OANDA API client
│   ├── strategy/           # Strategy interface and indicators
│   ├── tradingview/        # Pine Script generation
│   └── types/              # Shared data structures
├── go.mod
├── go.sum
└── Makefile
```

## Getting Started

### Prerequisites

- Go 1.23 or later
- OANDA practice account (for API access)

### Installation

```bash
git clone https://github.com/iAmLakshya/go-tradebook.git
cd go-tradebook
go mod download
```

### Configuration

Create a `.env` file based on the example:

```bash
cp .env-example .env
```

Configure your OANDA credentials:

```
OANDA_API_URL=https://api-fxpractice.oanda.com
OANDA_API_KEY=your_api_key_here
OANDA_ACCOUNT_ID=your_account_id_here
```

### Running

```bash
# Run the backtest
make run

# Run unit tests
make test

# Run integration tests (requires OANDA credentials)
make integration-test

# Build the binary
make build
```

## Architecture

### Backtest Engine

The engine processes bars sequentially, checking for stop loss and take profit exits before evaluating strategy signals.

```mermaid
sequenceDiagram
    participant E as Engine
    participant A as Account
    participant S as Strategy

    loop For each bar
        E->>A: Check exits (SL/TP)
        A-->>E: Closed trades
        E->>S: OnBar(bars, index, account)
        S-->>E: Trading signals
        E->>A: Open new positions
    end
    E->>A: Close remaining positions
    E-->>E: Calculate statistics
```

### Strategy Interface

Strategies implement a simple interface that receives bar data and returns trading signals:

```go
type Strategy interface {
    OnBar(bars []types.Bar, currentIndex int, account *account.Account) []types.Signal
    GetRiskPercentage() float64
    GetRiskRatio() float64
    GetBalanceToRisk() float64
    GetStopLossPips() int
    GetSymbol() string
    GetPeriod() string
}
```

### Technical Indicators

Available indicators include:

| Indicator | Description |
|-----------|-------------|
| EMA | Exponential Moving Average |
| SMA | Simple Moving Average |
| ATR | Average True Range |
| ATR Candle | Custom indicator detecting ATR violations with engulfing patterns |

### Trade Flow

```mermaid
stateDiagram-v2
    [*] --> Waiting
    Waiting --> SignalGenerated: Strategy condition met
    SignalGenerated --> PositionOpened: Valid signal
    PositionOpened --> TakeProfitHit: Price reaches TP
    PositionOpened --> StopLossHit: Price reaches SL
    PositionOpened --> EndOfBacktest: No exit triggered
    TakeProfitHit --> Waiting
    StopLossHit --> Waiting
    EndOfBacktest --> [*]
```

## Debug Logging

Enable topic based debug logging via environment variables:

```bash
# Enable specific topics
DEBUG_TOPICS=atr,ema,strategy make run

# Enable all debug output
DEBUG_TOPICS=all make run
```

Available topics: `atr`, `atrcandle`, `ema`, `sma`

## Pine Script Export

Export trades to Pine Script for TradingView visualisation:

```bash
DEBUG_DUMP=1 make run
```

This outputs Pine Script code that marks entry and exit points on your chart.

## Statistics Output

After running a backtest, the engine produces comprehensive statistics:

```
=== Backtest Results ===
Total Trades:     42
Winning Trades:   25 (59.52%)
Losing Trades:    17

Total P&L:        £1,234.56 (12.35%)
Gross Profit:     £2,500.00
Gross Loss:       £-1,265.44
Profit Factor:    1.98

Avg Win:          £100.00
Avg Loss:         £-74.44
Expected Value:   £29.39 per trade

Max Drawdown:     £456.78 (4.57%)
Avg Duration:     2h15m
```

## Creating Custom Strategies

1. Create a new file in `internal/strategy/`
2. Implement the `Strategy` interface
3. Use helper functions like `OpenLong()` and `OpenShort()` for position sizing
4. Register your strategy in `cmd/tradebook/main.go`

Example skeleton:

```go
type MyStrategy struct {
    *Base
    ema *EMA
}

func (s *MyStrategy) OnBar(bars []types.Bar, idx int, acc *account.Account) []types.Signal {
    bar := bars[idx]
    s.ema.Update(bar.Close)

    if !s.ema.Ready() {
        return nil
    }

    // Your logic here
    if bar.Close > s.ema.Value() {
        return []types.Signal{OpenLong(s, bar, acc)}
    }

    return nil
}
```

## Supported Instruments

Currently configured for:

- NAS100_USD (NASDAQ 100)
- GBP_USD (British Pound / US Dollar)

Additional instruments can be added by extending the `oanda` package.

## Contributing

Contributions are welcome. Please ensure:

1. Code follows existing patterns and style
2. All tests pass (`make test`)
3. New features include appropriate tests

## Licence

MIT Licence. See the source files for details.
