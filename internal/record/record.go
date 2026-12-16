package record

type Record struct {
	ID       int    `json:"id"`
	Key      string `json:"key"`
	Name     string `json:"name"`
	Data     string `json:"data"`
	Location int    `json:"location"`
}
