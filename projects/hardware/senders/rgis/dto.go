package rgis

type rgisMessage struct {
	Time   int64        `json:"time"`
	PostID string       `json:"post_id"`
	Data   []sensorData `json:"data"`
}

type sensorData struct {
	Name    string  `json:"name"`
	Formula string  `json:"formula"`
	PDK     float64 `json:"pdk"`
	Val     float64 `json:"val"`
	Unit    string  `json:"unit"`
}

type rgisStatusResponse struct {
	Status     bool   `json:"status"`
	TransferID uint64 `json:"transferID"`
}
