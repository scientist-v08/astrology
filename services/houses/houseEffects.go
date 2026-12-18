package houses

import (
	"slices"

	"github.com/scientist-v08/bphs/constants"
	"github.com/scientist-v08/bphs/dto"
	"github.com/scientist-v08/bphs/utils"
)

func getShadBalaStyleComment(score int8) string {
	switch score {
	case 60:
		return "This house carries the highest strength. Excellent and prominent results can be expected from all matters signified by this house."
	case 50:
		return "Very good strength. Strong and mostly positive results are likely from this house."
	case 40:
		return "Good strength. Favourable results are generally obtained, though not at the highest level."
	case 30:
		return "Moderate strength. Results are mixed — some positive outcomes are possible with effort."
	case 20:
		return "Below average strength. Positive results are limited; challenges are more likely."
	case 10:
		return "Weak strength. Positive manifestations are difficult; problems tend to dominate."
	case 0:
		return "This house is very weak. Positive results are unlikely to manifest; negative tendencies and difficulties are almost certain."
	default:
		return "Unusual strength value — please verify calculation."
	}
}

func getBhavaEffect(
	house int8,
	req *dto.HouseEffectsReqBody,
	housePlacements *map[string]int16,
	guruAspects *[]dto.AllRaashis,
	shaniAspects *[]dto.AllRaashis,
	kujaAspects *[]dto.AllRaashis,
) []string {
	switch house {
	case 1:
		return FirstHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 2:
		return SecondHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 3:
		return ThirdHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 4:
		return FourthHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 5:
		return FifthHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 6:
		return SixthHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 7:
		return SeventhHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 8:
		return EighthHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 9:
		return NinthHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 10:
		return TenthHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 11:
		return EleventHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	case 12:
		return TwelfthHouseEffects(req, housePlacements, guruAspects, shaniAspects, kujaAspects)
	default:
		return []string{}
	}
}

func buildKarakamshaReqBody(req dto.HouseEffectsReqBody) dto.KarakamshaReqBody {
	return dto.KarakamshaReqBody{
		Ascendant:        req.NavAscendant,
		Karakamsha:       req.Karakamsha,
		Surya:            req.NavSuryaPlacement,
		Budha:            req.NavBudhaPlacement,
		Shukra:           req.NavShukraPlacement,
		Chandra:          req.NavChandraPlacement,
		Rahu:             req.NavRahuPlacement,
		Ketu:             req.NavKetuPlacement,
		Kuja:             req.NavKujaPlacement,
		Guru:             req.NavGuruPlacement,
		Shani:            req.NavShaniPlacement,
		MercuryAfflicted: req.NavBudhaAfflicted,
		MoonWaxing:       req.ChandraWaxing,
	}
}

func toIndexedStrings(input []string) []dto.IndexedString {
	result := make([]dto.IndexedString, len(input))

	for i, v := range input {
		result[i] = dto.IndexedString{
			Index: int16(i),
			Value: v,
		}
	}

	return result
}

func isGrahaAfflicted(
	budha string,
	surya string,
	shani string,
	kuja string,
	chandra string,
	chandraWaxing bool,
	isCombust bool,
	shaniAspects *[]dto.AllRaashis,
	kujaAspects *[]dto.AllRaashis,
) bool {
	// Conjunctions
	isConjunctSurya := budha == surya
	isConjunctShani := budha == shani
	isConjunctKuja := budha == kuja
	isConjunctWaningMoon := budha == chandra && !chandraWaxing

	// Malefic aspects
	isAspectedByShani := slices.Contains(*shaniAspects, dto.AllRaashis(budha))
	isAspectedByKuja := slices.Contains(*kujaAspects, dto.AllRaashis(budha))

	// Opposition by a waning Moon
	isOpposedByWaningMoon := !chandraWaxing && constants.OppositeAspectsStore[dto.AllRaashis(chandra)] == dto.AllRaashis(budha)

	return isConjunctSurya ||
		isConjunctShani ||
		isConjunctKuja ||
		isConjunctWaningMoon ||
		isAspectedByShani ||
		isAspectedByKuja ||
		isOpposedByWaningMoon ||
		isCombust
}

func isBudhaAfflicted(
	req *dto.HouseEffectsReqBody,
	shaniAspects *[]dto.AllRaashis,
	kujaAspects *[]dto.AllRaashis,
) bool {
	return isGrahaAfflicted(
		req.BudhaPlacement.Placement,
		req.SuryaPlacement,
		req.ShaniPlacement.Placement,
		req.KujaPlacement.Placement,
		req.ChandraPlacement,
		req.ChandraWaxing,
		req.BudhaPlacement.Combustion,
		shaniAspects,
		kujaAspects,
	)
}

func isNavBudhaAfflicted(
	req *dto.HouseEffectsReqBody,
	navShaniAspects *[]dto.AllRaashis,
	navKujaAspects *[]dto.AllRaashis,
) bool {
	return isGrahaAfflicted(
		req.NavBudhaPlacement,
		req.NavSuryaPlacement,
		req.NavShaniPlacement,
		req.NavKujaPlacement,
		req.NavChandraPlacement,
		req.ChandraWaxing,
		false, // Navamsha combustion is not separately supplied.
		navShaniAspects,
		navKujaAspects,
	)
}

// CalculateHouseEffects computes all house effects, proportions, general effects, and Karakamsha results for a horoscope.
func CalculateHouseEffects(req *dto.HouseEffectsReqBody) dto.HouseEffectsResponse {
	// 1. Compute the different house numbers with respect to the ascendant and the navamsha ascedant and karakamsha.
	housePlacements := map[string]int16{
		"Surya":            utils.GetHouse(req.Ascendant, req.SuryaPlacement),
		"Budha":            utils.GetHouse(req.Ascendant, req.BudhaPlacement.Placement),
		"Shukra":           utils.GetHouse(req.Ascendant, req.ShukraPlacement.Placement),
		"Chandra":          utils.GetHouse(req.Ascendant, req.ChandraPlacement),
		"RahuPlacement":    utils.GetHouse(req.Ascendant, req.RahuPlacement),
		"KetuPlacement":    utils.GetHouse(req.Ascendant, req.KetuPlacement),
		"Kuja":             utils.GetHouse(req.Ascendant, req.KujaPlacement.Placement),
		"Guru":             utils.GetHouse(req.Ascendant, req.GuruPlacement.Placement),
		"Shani":            utils.GetHouse(req.Ascendant, req.ShaniPlacement.Placement),
		"NavSurya":         utils.GetHouse(req.NavAscendant, req.NavSuryaPlacement),
		"NavBudha":         utils.GetHouse(req.NavAscendant, req.NavBudhaPlacement),
		"NavShukra":        utils.GetHouse(req.NavAscendant, req.NavShukraPlacement),
		"NavChandra":       utils.GetHouse(req.NavAscendant, req.NavChandraPlacement),
		"NavRahuPlacement": utils.GetHouse(req.NavAscendant, req.NavRahuPlacement),
		"NavKetuPlacement": utils.GetHouse(req.NavAscendant, req.NavKetuPlacement),
		"NavKuja":          utils.GetHouse(req.NavAscendant, req.NavKujaPlacement),
		"NavGuru":          utils.GetHouse(req.NavAscendant, req.NavGuruPlacement),
		"NavShani":         utils.GetHouse(req.NavAscendant, req.NavShaniPlacement),
	}
	karakamshaReqBody := buildKarakamshaReqBody(*req)
	karakamshaHousePlacements := map[string]int16{
		"Surya":   utils.GetHouse(karakamshaReqBody.Karakamsha, karakamshaReqBody.Surya),
		"Budha":   utils.GetHouse(karakamshaReqBody.Karakamsha, karakamshaReqBody.Budha),
		"Shukra":  utils.GetHouse(karakamshaReqBody.Karakamsha, karakamshaReqBody.Shukra),
		"Chandra": utils.GetHouse(karakamshaReqBody.Karakamsha, karakamshaReqBody.Chandra),
		"Rahu":    utils.GetHouse(karakamshaReqBody.Karakamsha, karakamshaReqBody.Rahu),
		"Ketu":    utils.GetHouse(karakamshaReqBody.Karakamsha, karakamshaReqBody.Ketu),
		"Kuja":    utils.GetHouse(karakamshaReqBody.Karakamsha, karakamshaReqBody.Kuja),
		"Guru":    utils.GetHouse(karakamshaReqBody.Karakamsha, karakamshaReqBody.Guru),
		"Shani":   utils.GetHouse(karakamshaReqBody.Karakamsha, karakamshaReqBody.Shani),
		"Lagna":   utils.GetHouse(karakamshaReqBody.Karakamsha, karakamshaReqBody.Ascendant),
	}

	guruAspects := utils.GetGuruAspectRaashis(dto.AllRaashis(req.GuruPlacement.Placement))
	shaniAspects := utils.GetShaniAspectRaashis(dto.AllRaashis(req.ShaniPlacement.Placement))
	navShaniAspects := utils.GetShaniAspectRaashis(dto.AllRaashis(req.NavShaniPlacement))
	kujaAspects := utils.GetKujaAspectRaashis(dto.AllRaashis(req.KujaPlacement.Placement))
	navKujaAspects := utils.GetKujaAspectRaashis(dto.AllRaashis(req.NavKujaPlacement))
	// Calculate Mercury affliction.
	req.BudhaUnafflicted = !isBudhaAfflicted(req, &shaniAspects, &kujaAspects)
	req.NavBudhaAfflicted = isNavBudhaAfflicted(req, &navShaniAspects, &navKujaAspects)

	// 2. Determine which proportion array to use
	proportions := make([]int8, 12)
	asc := req.Ascendant
	specialKey := ""
	if asc == "Makara" || asc == "Dhanassu" {
		switch asc {
		case "Makara":
			if req.FirstHalf {
				specialKey = "Makara1"
			} else {
				specialKey = "Makara2"
			}
		case "Dhanassu":
			if req.FirstHalf {
				specialKey = "Dhanassu1"
			} else {
				specialKey = "Dhanassu2"
			}
		}

		if specialKey != "" {
			copy(proportions, constants.SpecialHouseEffectsProportionStore[specialKey])
		}
	} else {
		copy(proportions, constants.HouseeffectProprtionStore[dto.AllRaashis(asc)])
	}

	// 3. Prepare results
	var result []dto.HouseEffectsWithCommentory
	for i := range int8(12) {
		houseNum := i + 1
		proportion := proportions[i]

		if slices.Contains([]int8{60, 50, 40}, proportion) {
			comment := getShadBalaStyleComment(proportion)

			item := dto.HouseEffectsWithCommentory{
				HouseNumber: houseNum,
				Theme:       constants.Themes[i],
				Comments:    comment,
				Effects:     getBhavaEffect(houseNum, req, &housePlacements, &guruAspects, &shaniAspects, &kujaAspects),
			}

			result = append(result, item)
		}
	}

	var zeroProportionHouse = int8(0)
	for i, item := range proportions {
		if item == 0 {
			zeroProportionHouse = int8(i + 1)
		}
	}

	otherEffects := GeneralEffects(req, &housePlacements, &guruAspects, &shaniAspects, &kujaAspects)

	var sum int = 0
	for _, v := range proportions {
		sum += int(v)
	}

	percentages := make([]float64, 12)
	for i, val := range proportions {
		percentages[i] = (float64(val) / float64(sum)) * 100
	}

	// 4. Proceed with the response
	return dto.HouseEffectsResponse{
		AllHouseEffects:   result,
		ZeroProportion:    zeroProportionHouse,
		Proportions:       percentages,
		GeneralEffects:    otherEffects,
		KarakamshaResults: toIndexedStrings(KarakamshaEffectsService(&karakamshaHousePlacements, &karakamshaReqBody)),
		Horoscope:         req,
	}
}
