package models

import (
	"gorm.io/gorm"
)

type Event struct {
	gorm.Model
	Name        string `json:"name" binding: "required"`
	Description string `json:"description" binding: "required"`
	Location    string `json:"location" binding: "required"`
	Userid      int    `json:"userid"`
}

var events []Event = []Event{}

// fungsi untuk simpan event
func (e Event) Save() {
	events = append(events, e)
}

// fungsi menampilkan semua event
func GetAllEvents() []Event {
	return events
}
