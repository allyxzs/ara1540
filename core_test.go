package main

import "testing"

func TestDemoScore(t *testing.T) {
	s, err := Analyze(DemoInput())
	if err != nil { t.Fatal(err) }
	if s.Headline != "44/100" || s.Status != "critical" { t.Fatalf("%s %s", s.Headline, s.Status) }
}
func TestRightsDedup(t *testing.T) {
	s, _ := Analyze(Input{Needs: []string{"mobility", "transport"}})
	// mobility 3 + transport 3, one shared concept text differs -> 6 areas
	if len(s.Rows) != 6 { t.Fatalf("rows %d", len(s.Rows)) }
}
func TestNoBarriersScore100(t *testing.T) {
	s, _ := Analyze(Input{Needs: []string{"income"}})
	if s.Headline != "100/100" || s.Status != "ok" { t.Fatalf("%s %s", s.Headline, s.Status) }
}
func TestUnknownNeedRejected(t *testing.T) {
	if _, err := Analyze(Input{Needs: []string{"magic"}}); err == nil { t.Fatal("expected error") }
}
func TestSeverityRange(t *testing.T) {
	if _, err := Analyze(Input{Barriers: []Barrier{{Label: "x", Category: "mobility", Severity: 9}}}); err == nil { t.Fatal("expected error") }
}
func TestWorstBarrierFirst(t *testing.T) {
	s, _ := Analyze(DemoInput())
	last := s.Rows[len(s.Rows)-1]
	if last.Value != 2 { t.Fatalf("last barrier value %v", last.Value) }
}
