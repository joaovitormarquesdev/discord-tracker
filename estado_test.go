package main

import (
	"testing"
	"time"
)

func TestPausa(t *testing.T) {
	h := func(s string) time.Time { x, _ := time.Parse("15:04", s); return x }
	casos := []struct {
		agora, das, ate string
		quer            bool
	}{
		{"23:30", "23:00", "07:00", true},
		{"03:00", "23:00", "07:00", true},
		{"07:00", "23:00", "07:00", false},
		{"12:00", "23:00", "07:00", false},
		{"13:00", "12:00", "14:00", true},
		{"15:00", "12:00", "14:00", false},
		{"10:00", "", "", false},
		{"10:00", "xx", "07:00", false},
	}
	for _, c := range casos {
		if got := dentroDaPausa(h(c.agora), c.das, c.ate); got != c.quer {
			t.Errorf("%s em %s-%s = %v", c.agora, c.das, c.ate, got)
		}
	}
	if formatarTempo(130*time.Minute) != "2h10" || formatarTempo(45*time.Minute) != "45 min" || formatarTempo(10*time.Second) != "menos de 1 min" {
		t.Error("formatarTempo")
	}
}
