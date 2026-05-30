package entity

import "testing"

// CalculatePriority is the core business rule; this exercises the inclusive
// threshold boundary directly at the domain level (no external deps).
func TestClient_CalculatePriority(t *testing.T) {
	tests := []struct {
		name  string
		valor float64
		want  ClientPriority
	}{
		{"above threshold", 250000, PrioridadeAlta},
		{"exactly at threshold (inclusive)", 200000, PrioridadeAlta},
		{"just below threshold", 199999.99, PrioridadeNormal},
		{"well below threshold", 150000, PrioridadeNormal},
		{"zero net worth", 0, PrioridadeNormal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Client{ValorPatrimonio: tt.valor}
			if got := c.CalculatePriority(); got != tt.want {
				t.Errorf("CalculatePriority(%.2f) = %q, want %q", tt.valor, got, tt.want)
			}
		})
	}
}
