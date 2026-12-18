package dto

import "time"

// Input is everything the Shad Bala calculation needs.
type ShadbalaInput struct {
	// Planets is the value already returned by calculatePlanetaryLongitudes
	// (sidereal longitudes, 0..360). Must also carry Speeds, Declinations
	// and EclipticLatitudes when available.
	Planets PlanetaryData

	// Chart carries the already-computed D1/D9 placements and the ascendant.
	Chart HouseEffectsReqBody

	// For Dig / Drik / Kaala
	AscendantLong     float64
	MsLong            float64 // Midheaven longitude
	SunriseJD         float64
	SunsetJD          float64
	IsDayBirth        bool
	BirthDateTime     time.Time
	Latitude          float64
	Longitude         float64
	MeshaJD           float64 // JD of Mesha Sankranti of the year of birth
	SolarMonthStartJD float64 // JD when Sun entered the current rāśi

	// Optional: pre-computed Chesta elements (mean / true / seeghrochcha).
	// If nil, Chesta Bala for the five tara grahas will be zero.
	ChestaElements map[Raashyadhipati]ChestaElements
}
