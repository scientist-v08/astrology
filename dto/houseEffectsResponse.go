package dto

type IndexedString struct {
	Index int16  `json:"index"`
	Value string `json:"value"`
}

type HouseEffectsResponse struct {
	AllHouseEffects   []HouseEffectsWithCommentory `json:"allHouseEffects"`
	ZeroProportion    int8                         `json:"zeroProportion"`
	Proportions       []float64                    `json:"proportions"`
	GeneralEffects    []string                     `json:"generalEffects"`
	KarakamshaResults []IndexedString              `json:"karakamshaResults"`
	Horoscope         *HouseEffectsReqBody         `json:"horoscope"`
}
