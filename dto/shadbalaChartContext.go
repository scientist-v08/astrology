package dto

// chartContext is the single, validated view of the chart that every bala
// reads from. Sign indices follow constants.RaashiOrder (0 = Aries).
type ShadbalaChartContext struct {
	Longitude         map[Raashyadhipati]float64 // sidereal, 0..360
	RasiSign          map[Raashyadhipati]int     // D1 sign index
	NavamsaSign       map[Raashyadhipati]int     // D9 sign index
	AscSign           int
	AscendantLong     float64
	ChandraWaxing     bool
	Speeds            map[Raashyadhipati]float64
	Declinations      map[Raashyadhipati]float64 // tropical
	EclipticLatitudes map[Raashyadhipati]float64
	SunriseJD         float64
	SunsetJD          float64
	IsDayBirth        bool
	Mclong            float64
	BirthDateTime     float64 // JD
	ReqLatitude       float64
	ReqLongitude      float64
	MeshaJD           float64
	SolarMonthStartJD float64
}
