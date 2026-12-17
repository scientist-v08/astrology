package shadbala

import (
	"fmt"

	"github.com/scientist-v08/bphs/dto"
)

// Calculate validates the chart once, then runs every implemented bala.
func Calculate(in dto.ShadbalaInput) (*dto.ShadbalaResult, error) {
	ctx, err := newChartContext(in)
	if err != nil {
		return nil, fmt.Errorf("invalid chart input: %w", err)
	}

	kaala := calculateKaalaBala(ctx, in.Planets)
	chesta := calculateChestaBala(ctx, kaala)

	return &dto.ShadbalaResult{
		Sthana: calculateSthanaBala(ctx),
		Dig:    calculateDigBala(ctx),
		Drik:   calculateDrikBala(ctx),
		Kaala:  kaala,
		Chesta: chesta,
	}, nil
}
