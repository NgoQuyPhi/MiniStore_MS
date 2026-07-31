package admin_models

type DateTime struct {
	Day   int    `json:"day"`
	Month int    `json:"month"`
	Year  uint16 `json:"year"`
}
