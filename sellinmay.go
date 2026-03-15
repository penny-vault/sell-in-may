// Copyright 2021-2026
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/penny-vault/pvbt/asset"
	"github.com/penny-vault/pvbt/engine"
	"github.com/penny-vault/pvbt/portfolio"
	"github.com/penny-vault/pvbt/tradecron"
)

//go:embed README.md
var description string

// SellInMay implements the Halloween Effect calendar anomaly: hold equities
// November through April, hold bonds May through October.
type SellInMay struct {
	EquityTicker string `pvbt:"equity-ticker" desc:"Equity asset for the strong season (Nov-Apr)" default:"SPY" suggest:"default=SPY"`
	BondTicker   string `pvbt:"bond-ticker" desc:"Bond/cash asset for the weak season (May-Oct)" default:"IEF" suggest:"default=IEF"`
}

func (s *SellInMay) Name() string {
	return "Sell in May"
}

func (s *SellInMay) Setup(eng *engine.Engine) {
	tc, err := tradecron.New("@monthend", tradecron.MarketHours{Open: 930, Close: 1600})
	if err != nil {
		panic(err)
	}

	eng.Schedule(tc)
	eng.SetBenchmark(eng.Asset("VFINX"))
	eng.RiskFreeAsset(eng.Asset("DGS3MO"))
}

func (s *SellInMay) Describe() engine.StrategyDescription {
	return engine.StrategyDescription{
		ShortCode:   "sim",
		Description: description,
		Source:      "https://doi.org/10.1257/000282802762024683",
		Version:     "1.0.0",
		VersionDate: time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
	}
}

func (s *SellInMay) Compute(_ context.Context, eng *engine.Engine, strategyPortfolio portfolio.Portfolio) error {
	currentDate := eng.CurrentDate()
	month := currentDate.Month()
	ts := currentDate.Unix()

	equityAsset := eng.Asset(s.EquityTicker)
	bondAsset := eng.Asset(s.BondTicker)

	// Strong season: November through April (months 11, 12, 1, 2, 3, 4).
	// Weak season: May through October (months 5, 6, 7, 8, 9, 10).
	//
	// Only rebalance at the transition points:
	// - End of April (month 4): switch to bonds
	// - End of October (month 10): switch to equities
	// All other months: hold current position.
	var selectedAsset asset.Asset

	var justification string

	switch month {
	case time.April:
		// Transition to weak season -- sell equities, buy bonds.
		selectedAsset = bondAsset
		justification = fmt.Sprintf("sell in May: 100%% %s for May-Oct", s.BondTicker)
	case time.October:
		// Transition to strong season -- sell bonds, buy equities.
		selectedAsset = equityAsset
		justification = fmt.Sprintf("Halloween buy: 100%% %s for Nov-Apr", s.EquityTicker)
	default:
		// Not a transition month -- hold current position.
		return nil
	}

	strategyPortfolio.Annotate(ts, "justification", justification)

	allocation := portfolio.Allocation{
		Date:          currentDate,
		Members:       map[asset.Asset]float64{selectedAsset: 1.0},
		Justification: justification,
	}

	if err := strategyPortfolio.RebalanceTo(context.Background(), allocation); err != nil {
		return fmt.Errorf("rebalance failed: %w", err)
	}

	return nil
}
