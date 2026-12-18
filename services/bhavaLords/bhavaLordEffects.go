package bhavaLords

import "github.com/scientist-v08/bphs/dto"

func calculateBhavaLordEffects(req dto.BhavaLordAndShadBalaReqBody, includeDigAndChesta bool) map[string]any {
	housePlacements := GetHousePlacements(req)

	sthanaRanks, top3SthanaLords, totalSthana := CalculateSthanaBalaEffects(req, housePlacements)
	kaalaRanks, top3KaalaLords, totalKaala := CalculateKaalaBalaEffects(req)
	drikComments := CalculateDrikBalaEffects(req)
	shadRanks, effects, shadBalaComments := CalculateShadbalaEffects(req, housePlacements, totalSthana, totalKaala)

	shadBalaComments = shadBalaComments + drikComments
	if includeDigAndChesta {
		digComments := CalculateDigBalaEffects(req)
		chestaComments := CalculateChestaBalaEffects(req)
		shadBalaComments = shadBalaComments + digComments + chestaComments
	}

	return map[string]any{
		"effects":          effects,
		"shadRanks":        shadRanks,
		"shadBalaComments": shadBalaComments,
		"top3KaalaLords":   top3KaalaLords,
		"kaalaranks":       kaalaRanks,
		"top3SthanaLords":  top3SthanaLords,
		"sthanaRanks":      sthanaRanks,
	}
}

// CalculateBhavaLordEffects computes Sthana, Kaala, Drik, and Shadbala bhava lord effects.
func CalculateBhavaLordEffects(req dto.BhavaLordAndShadBalaReqBody) map[string]any {
	return calculateBhavaLordEffects(req, false)
}

// CalculateFullBhavaLordEffects computes Sthana, Kaala, Dig, Chesta, Drik, and Shadbala bhava lord effects.
func CalculateFullBhavaLordEffects(req dto.BhavaLordAndShadBalaReqBody) map[string]any {
	return calculateBhavaLordEffects(req, true)
}
