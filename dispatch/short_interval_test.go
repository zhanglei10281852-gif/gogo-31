package dispatch_test

import (
	"testing"
	"time"

	"gridflex/dispatch"
	"gridflex/model"
)

func TestPlanChargesOneWhInShortInterval(t *testing.T) {
	scenario := model.Scenario{
		ScenarioID: "short-top-up", Start: time.Unix(0, 0).UTC(),
		IntervalMinutes: 7, IntervalCount: 1,
		Site:         model.Site{ImportLimitW: 1000},
		Tariffs:      []model.TariffPeriod{{StartIndex: 0, EndIndex: 1, ImportPriceMicroPerKWh: 1}},
		SiteForecast: []model.ForecastPoint{{Index: 0}},
		Vehicles: []model.Vehicle{{
			ID: "ev", CapacityWh: 100, InitialSOCWh: 50,
			MinDepartureSOCWh: 51, MinSOCWh: 0, MaxSOCWh: 100,
			MaxChargeW: 100, ChargeEfficiencyPPM: model.PartsPerMillion,
			DischargeEfficiencyPPM: model.PartsPerMillion,
			ArrivalIndex:           0, DepartureIndex: 1, FairnessWeight: 1,
		}},
	}
	planner, err := dispatch.New(scenario)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planner.Plan()
	if err != nil {
		t.Fatalf("plan a one Wh top-up: %v", err)
	}
	if !plan.Feasible || len(plan.Actions) != 1 {
		t.Fatalf("plan=%#v, want one feasible charging action", plan)
	}
	action := plan.Actions[0]
	if action.GridEnergyWh != 1 || action.BatteryDeltaWh != 1 || action.SOCAfterWh != 51 {
		t.Fatalf("action=%#v, want an exact one Wh top-up", action)
	}
}
