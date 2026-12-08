package site

import "testing"

func TestLineChart(t *testing.T) {
	pts := []Point{{2016, 22}, {2017, 42}, {2018, 55}, {2023, 72}, {2025, 73}}
	golden(t, "line.svg", string(LineChart(pts, "Using Go at work, <by year>")))
	if LineChart(nil, "x") != "" {
		t.Error("LineChart(nil) should be empty")
	}
}
