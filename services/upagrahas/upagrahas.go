package upagrahas

import (
	"fmt"
	"time"

	"github.com/mshafiee/swephgo"
	"github.com/scientist-v08/bphs/constants"
	"github.com/scientist-v08/bphs/dto"
	"github.com/scientist-v08/bphs/services/shadbala"
	"github.com/scientist-v08/bphs/utils"
)

type UpagrahaPosition struct {
	Longitude     float64
	Rashi         string
	DegreeInRashi float64
}

type UpagrahaResult struct {
	Dhuma      UpagrahaPosition
	Vyatipata  UpagrahaPosition
	Parivesha  UpagrahaPosition
	Indrachapa UpagrahaPosition
	Upaketu    UpagrahaPosition
	Gulika     UpagrahaPosition
	Pranapada  UpagrahaPosition
}

// Saturn's 1-indexed portion (out of 8) per Vedic weekday lord (BPHS Ch. 3, Slokas 66-69)
var gulikaDayPortion = map[dto.Raashyadhipati]int{
	constants.Surya:   7,
	constants.Chandra: 6,
	constants.Kuja:    5,
	constants.Budha:   4,
	constants.Guru:    3,
	constants.Shukra:  2,
	constants.Shani:   1,
}

var gulikaNightPortion = map[dto.Raashyadhipati]int{
	constants.Surya:   3,
	constants.Chandra: 2,
	constants.Kuja:    1,
	constants.Budha:   7,
	constants.Guru:    6,
	constants.Shukra:  5,
	constants.Shani:   4,
}

// Calculate computes the 5 Aprakasha Grahas, Gulika, and Pranapada per BPHS (R. Santhanam).
func Calculate(chart *dto.ChartResult, birthJD time.Time, lat, lon float64) (dto.UpagrahasForReportResBody, error) {
	sunLon, ok := chart.Longitudes[constants.Surya]
	if !ok {
		return dto.UpagrahasForReportResBody{}, fmt.Errorf("missing Surya longitude in chart")
	}
	birthTime := shadbala.JulianDayUT(birthJD)

	// 1-5: Non-luminous Upagrahas (Sun-based)
	dhuma := utils.Normalize360(sunLon + 133.0 + 20.0/60.0)
	vyatipata := utils.Normalize360(360.0 - dhuma)
	parivesha := utils.Normalize360(vyatipata + 180.0)
	indrachapa := utils.Normalize360(360.0 - parivesha)
	upaketu := utils.Normalize360(indrachapa + 16.0 + 40.0/60.0)

	// Vedic day sunrise-to-sunrise interval (handles pre-dawn births correctly)
	startSunriseJD, nextSunriseJD, err := shadbala.GetBirthSunriseInterval(chart.SunriseJD, birthTime, lat, lon)
	if err != nil {
		return dto.UpagrahasForReportResBody{}, fmt.Errorf("failed to get sunrise interval: %w", err)
	}

	// Sunset belonging to this Vedic day (always between startSunriseJD and nextSunriseJD)
	sunsetJD, err := shadbala.CalculateSolarEvent(startSunriseJD, swephgo.SeCalcSet, lat, lon)
	if err != nil {
		return dto.UpagrahasForReportResBody{}, fmt.Errorf("failed to get sunset for Vedic day: %w", err)
	}

	// 6: Gulika
	gulikaLon, err := calculateGulika(startSunriseJD, sunsetJD, nextSunriseJD, birthTime, lat, lon)
	if err != nil {
		return dto.UpagrahasForReportResBody{}, fmt.Errorf("failed to calculate Gulika: %w", err)
	}

	// 7: Pranapada
	pranapadaLon, err := calculatePranapada(sunLon, startSunriseJD, birthTime)
	if err != nil {
		return dto.UpagrahasForReportResBody{}, fmt.Errorf("failed to calculate Pranapada: %w", err)
	}

	req := dto.UpagrahasNKarakamshasReqBody{
		Ascendant:  chart.Ascendant,
		Dhuma:      shadbala.RashiName(shadbala.SignOf(dhuma)),
		Vyatipata:  shadbala.RashiName(shadbala.SignOf(vyatipata)),
		Parivesha:  shadbala.RashiName(shadbala.SignOf(parivesha)),
		Indrachapa: shadbala.RashiName(shadbala.SignOf(indrachapa)),
		Upaketu:    shadbala.RashiName(shadbala.SignOf(upaketu)),
		Gulika:     shadbala.RashiName(shadbala.SignOf(gulikaLon)),
		Pranapada:  shadbala.RashiName(shadbala.SignOf(pranapadaLon)),
	}

	results := CalculateEffects(req)

	finalResult := dto.UpagrahasForReportResBody{
		UpagrahaEffects: results,
		Placements: req,
	}

	return finalResult, nil
}

func CalculateEffects(req dto.UpagrahasNKarakamshasReqBody) []dto.UpagrahasNKarakamshasResBody {
	return []dto.UpagrahasNKarakamshasResBody{
		{Upagraha: "Dhuma", Effects: DhumaEffectsService(utils.GetHouse(req.Ascendant, req.Dhuma))},
		{Upagraha: "Vyatipata", Effects: VyatipatiEffectsService(utils.GetHouse(req.Ascendant, req.Vyatipata))},
		{Upagraha: "Parivesha", Effects: ParidhiEffectsService(utils.GetHouse(req.Ascendant, req.Parivesha))},
		{Upagraha: "Indrachapa", Effects: IndraChapaEffectsService(utils.GetHouse(req.Ascendant, req.Indrachapa))},
		{Upagraha: "Upaketu", Effects: UpaketuEffectsService(utils.GetHouse(req.Ascendant, req.Upaketu))},
		{Upagraha: "Gulika", Effects: GulikaEffectsService(utils.GetHouse(req.Ascendant, req.Gulika))},
		{Upagraha: "Pranapada", Effects: PranapadaEffectsService(utils.GetHouse(req.Ascendant, req.Pranapada))},
	}
}

func calculateGulika(startSunriseJD, sunsetJD, nextSunriseJD, birthJD, lat, lon float64) (float64, error) {
	// Pass startSunriseJD so the Vedic weekday lord is accurate even for pre-dawn births
	vaaraLord := shadbala.WeekdayLord(startSunriseJD, lon)
	isDay := birthJD >= startSunriseJD && birthJD < sunsetJD

	var portion int
	var tStart, duration float64

	if isDay {
		portion = gulikaDayPortion[vaaraLord]
		tStart = startSunriseJD
		duration = sunsetJD - startSunriseJD
	} else {
		portion = gulikaNightPortion[vaaraLord]
		tStart = sunsetJD
		duration = nextSunriseJD - sunsetJD
	}

	// R. Santhanam specifies the BEGINNING of Saturn's 1/8th portion
	gulikaJD := tStart + float64(portion-1)*(duration/8.0)

	return calculateSiderealAscendant(gulikaJD, lat, lon)
}

func calculatePranapada(sunLon, startSunriseJD, birthJD float64) (float64, error) {
	// 1 day = 60 Ghatis = 3600 Vighatis; arc = (Vighatis / 15) * 30° = 2 * Vighatis
	elapsedDays := birthJD - startSunriseJD
	vighatis := elapsedDays * 3600.0
	arcDeg := 2.0 * vighatis

	sunRashi := shadbala.RashiName(shadbala.SignOf(sunLon))
	quality, ok := constants.RaashiQualityStore[sunRashi]
	if !ok {
		return 0, fmt.Errorf("unknown raashi quality for %q", sunRashi)
	}

	var offset float64
	switch quality {
	case constants.Chara:
		offset = 0.0
	case constants.Sthira:
		offset = 240.0 // 8 signs
	case constants.Dwi:
		offset = 120.0 // 4 signs
	default:
		return 0, fmt.Errorf("unhandled raashi quality %v", quality)
	}

	return utils.Normalize360(sunLon + offset + arcDeg), nil
}

func calculateSiderealAscendant(jd, lat, lon float64) (float64, error) {
	cusps := make([]float64, 13)
	ascmc := make([]float64, 10)

	ret := swephgo.HousesEx(jd, swephgo.SeflgSidereal, lat, lon, int('W'), cusps, ascmc)
	if ret < 0 {
		return 0, fmt.Errorf("swephgo.HousesEx failed with code %d at JD %f", ret, jd)
	}

	return utils.Normalize360(ascmc[0]), nil
}

func toPosition(lon float64) UpagrahaPosition {
	norm := utils.Normalize360(lon)
	return UpagrahaPosition{
		Longitude:     norm,
		Rashi:         shadbala.RashiName(shadbala.SignOf(norm)),
		DegreeInRashi: shadbala.DegreesInSign(norm),
	}
}