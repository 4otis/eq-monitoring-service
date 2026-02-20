package dto

type EquipmentsResponse struct {
	Equipments []Equipment
}

type Equipment struct {
	N         int    `json:"n"`
	MQTT      string `json:"mqtt"`
	InvID     string `json:"inv_id"`
	UnitGUID  string `json:"unit_guid"`
	MsgID     string `json:"msg_id"`
	Text      string `json:"text"`
	Context   string `json:"context"`
	Class     string `json:"class"`
	Level     int    `json:"level"`
	Area      string `json:"area"`
	Addr      string `json:"addr"`
	Block     string `json:"block"`
	Type      string `json:"type"`
	Bit       int    `json:"bit"`
	InvertBit bool   `json:"invert_bit"`
}
