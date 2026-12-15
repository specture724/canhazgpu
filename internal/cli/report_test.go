package cli

import (
	"testing"
	"time"

	"github.com/russellb/canhazgpu/internal/gpu"
	"github.com/russellb/canhazgpu/internal/types"
	"github.com/stretchr/testify/assert"
)

func TestReportWindow(t *testing.T) {
	end := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	start := end.Add(-24 * time.Hour)
	history := []*types.UsageRecord{{
		User: "bob", ReservationType: types.ReservationTypeManual,
		StartTime: types.FlexibleTime{Time: start.Add(-time.Hour)},
		EndTime:   types.FlexibleTime{Time: start.Add(8 * time.Hour)},
		Duration:  9 * 3600,
	}}
	statuses := []gpu.GPUStatusInfo{
		{GPUID: 0, Status: "IN_USE", User: "alice", ReservationType: types.ReservationTypeRun,
			Duration: 8 * time.Hour, LastHeartbeat: end.Add(-time.Second)},
		{GPUID: 1, Status: "IN_USE", User: "alice", ReservationType: types.ReservationTypeManual, Duration: 30 * time.Hour},
	}
	report := generateReportData(reportRecords(history, statuses, start, end), start, end, 1)
	assert.Equal(t, 40.0, report.TotalGPUHours)
	assert.Equal(t, 3, report.TotalReservations)
	assert.Equal(t, 2, report.UniqueUsers)
	assert.Equal(t, []userReport{
		{Name: "alice", GPUHours: 32, Percentage: 80, RunCount: 1, ManualCount: 1},
		{Name: "bob", GPUHours: 8, Percentage: 20, ManualCount: 1},
	}, report.Users)
}

func TestEmptyReport(t *testing.T) {
	end := time.Now()
	start := end.Add(-24 * time.Hour)
	history := []*types.UsageRecord{{
		User: "bob", StartTime: types.FlexibleTime{Time: start.Add(-time.Hour)},
		EndTime: types.FlexibleTime{Time: start},
	}}
	records := reportRecords(history, []gpu.GPUStatusInfo{{Status: "IN_USE", User: "alice"}}, start, end)
	report := generateReportData(records, start, end, 1)
	assert.Empty(t, report.Users)
	assert.Zero(t, report.TotalReservations)
	assert.Zero(t, report.TotalGPUHours)
}
