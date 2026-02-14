package entity

import "errors"

var (
	ErrEquipmentNotFound = errors.New("equipment record(s) was(were) not found")
)

type EquipmentRecord struct {
	ID        int
	N         int
	MQTT      string
	InvID     string
	UnitGUID  string
	MsgID     string
	Text      string
	Class     string
	Context   string
	Level     int
	Area      string
	Addr      string
	Block     string
	Type      string
	Bit       int
	InvertBit bool
}

// type Unit struct {
// 	UnitGUID         string
// 	EquipmentRecords []*EquipmentRecord
// }
