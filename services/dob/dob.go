package dob

import (
	"fmt"

	"github.com/scientist-v08/bphs/dto"
	"github.com/scientist-v08/bphs/services/bhavaLords"
	"github.com/scientist-v08/bphs/services/houses"
	"github.com/scientist-v08/bphs/services/shadbala"
	swissEphemeris "github.com/scientist-v08/bphs/services/swiss-ephemeris"
	"github.com/scientist-v08/bphs/services/upagrahas"
	"github.com/scientist-v08/bphs/utils"
)

// Calculate computes the birth chart, house effects, shadbala-based bhava lord effects, and upagraha effects.
func Calculate(req dto.BirthChartReq) (dto.DobResponse, error) {
	// Obtain the chart from the DOB
	chart, err := swissEphemeris.CalculateGrahaRashis(req)
	if err != nil {
		return dto.DobResponse{}, err
	}

	// Obtain the correct request body format
	houseEffectsReqBody := utils.ToHouseEffectsReqBody(chart)

	// Obtain the house effects results
	result := houses.CalculateHouseEffects(&houseEffectsReqBody)

	// Obtain the balas, bhava lord effects, and upagrahas
	balas, err := shadbala.Calculate(dto.ShadbalaInput{
		Planets:           chart.GrahaData,
		Chart:             *result.Horoscope,
		AscendantLong:     chart.AscendantLong,
		MsLong:            chart.MsLong,
		SunriseJD:         chart.SunriseJD,
		SunsetJD:          chart.SunsetJD,
		IsDayBirth:        chart.IsDayBirth,
		BirthDateTime:     req.BirthDateTime,
		Latitude:          req.Latitude,
		Longitude:         req.Longitude,
		MeshaJD:           chart.MeshaJD,
		SolarMonthStartJD: chart.SolarMonthStartJD,
	})
	if err != nil {
		fmt.Printf("Shadbala calculation failed: %v\n", err)
		return dto.DobResponse{}, err
	}

	bhavaLordsReq := shadbala.ToBhavaLordAndShadBalaReq(houseEffectsReqBody, *balas)
	bhavaLordsResults := bhavaLords.CalculateFullBhavaLordEffects(bhavaLordsReq)

	upagrahaRes, err := upagrahas.Calculate(&chart, req.BirthDateTime, req.Latitude, req.Longitude)
	if err != nil {
		fmt.Printf("Couldn't calculate upagrahas: %v\n", err)
		return dto.DobResponse{}, err
	}

	return dto.DobResponse{
		Result:            result,
		BhavaLordsResults: bhavaLordsResults,
		UpagrahaRes:       upagrahaRes,
	}, nil
}
