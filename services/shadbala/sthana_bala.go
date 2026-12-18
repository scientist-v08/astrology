package shadbala

import (
	"github.com/scientist-v08/bphs/constants"
	"github.com/scientist-v08/bphs/dto"
)

// Sthana Bala = Uchcha + Saptavargaja + Ojayugma-rasyamsa + Kendradi + Drekkana
// All values are in Virupas (60 Virupas = 1 Rupa).

// Minimum Sthana Bala required (Virupas) - Parashara, as tabulated in the book.
var sthanaMinimum = map[dto.Raashyadhipati]float64{
	constants.Surya:   165,
	constants.Chandra: 133,
	constants.Kuja:    96,
	constants.Budha:   165,
	constants.Guru:    165,
	constants.Shukra:  133,
	constants.Shani:   96,
}

// Debilitation points (exaltation point + 180), sidereal degrees.
// Exaltation: Sun 10 Ari, Moon 3 Tau, Mars 28 Cap, Mer 15 Vir, Jup 5 Can, Ven 27 Pis, Sat 20 Lib.
var debilitationPoint = map[dto.Raashyadhipati]float64{
	constants.Surya:   190,
	constants.Chandra: 213,
	constants.Kuja:    118,
	constants.Budha:   345,
	constants.Guru:    275,
	constants.Shukra:  177,
	constants.Shani:   20,
}

// calculateSthanaBala computes Sthana Bala for the seven grahas.
//
// Note: Jaya Sekhar adds Drik Bala to Sthana Bala before ranking/ratio
// ("effective Sthana Bala"). Ratio/MeetsMinimum here are therefore on the
// raw value; once Drik Bala exists, apply it in the orchestrator.
func calculateSthanaBala(ctx *dto.ShadbalaChartContext) dto.SthanaBalaResult {
	result := make(dto.SthanaBalaResult, len(shadbalaGrahas))

	for _, g := range shadbalaGrahas {
		lon := ctx.Longitude[g]

		sb := dto.SthanaBala{
			Uchcha:   uchchaBala(g, lon),
			OjaYugma: ojaYugmaBala(g, ctx.RasiSign[g], ctx.NavamsaSign[g]),
			Kendra:   kendradiBala(ctx.RasiSign[g], ctx.AscSign),
			Drekkana: drekkanaBala(g, lon),
		}
		sb.SaptavargaDetail, sb.Saptavarga = saptavargajaBala(g, ctx)

		sb.Total = sb.Uchcha + sb.Saptavarga + sb.OjaYugma + sb.Kendra + sb.Drekkana
		sb.TotalRupas = sb.Total / 60
		sb.Required = sthanaMinimum[g]
		sb.Ratio = sb.Total / sb.Required
		sb.MeetsMinimum = sb.Total >= sb.Required

		result[g] = sb
	}
	return result
}

// uchchaBala: distance from the debilitation point (shortest arc, max 180) / 3.
// 0 at debilitation, 60 at exaltation.
func uchchaBala(g dto.Raashyadhipati, lon float64) float64 {
	return angularDistance(lon, debilitationPoint[g]) / 3
}

// ojaYugmaBala: 15 Virupas for the D1 placement and 15 for the D9 placement
// in the "right" polarity. Moon and Venus like even (yugma) signs; the rest
// (Sun, Mars, Jupiter, Mercury, Saturn) like odd (oja) signs.
func ojaYugmaBala(g dto.Raashyadhipati, rasiSign, navamsaSign int) float64 {
	female := g == constants.Chandra || g == constants.Shukra
	total := 0.0
	for _, sign := range []int{rasiSign, navamsaSign} {
		if isOddSign(sign) != female { // odd & male, or even & female
			total += 15
		}
	}
	return total
}

// kendradiBala: 60 in kendras (1,4,7,10), 30 in panaparas (2,5,8,11),
// 15 in apoklimas (3,6,9,12), counted from the lagna sign.
func kendradiBala(planetSign, ascSign int) float64 {
	house := ((planetSign-ascSign)%12+12)%12 + 1
	switch house {
	case 1, 4, 7, 10:
		return 60
	case 2, 5, 8, 11:
		return 30
	default:
		return 15
	}
}

// drekkanaBala: 15 Virupas when the planet occupies its
// favoured Drekkana.
// Sun/Mars/Jupiter: 1st Drekkana
// Moon/Venus:       2nd Drekkana
// Mercury/Saturn:   3rd Drekkana
func drekkanaBala(g dto.Raashyadhipati, lon float64) float64 {
	decanate := int(DegreesInSign(lon) / 10)
	if decanate > 2 {
		decanate = 2
	}
	want := map[dto.Raashyadhipati]int{
		constants.Surya: 0, constants.Kuja: 0, constants.Guru: 0,
		constants.Chandra: 1, constants.Shukra: 1,
		constants.Budha: 2, constants.Shani: 2,
	}[g]
	if decanate == want {
		return 15
	}
	return 0
}
