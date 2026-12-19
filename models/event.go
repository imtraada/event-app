package models

import "time"

type Event struct {
	Id          int
	Name        string `binding: "required"`
	Description string `binding: "required"`
	Location    string `binding: "required"`
	DateTime    time.Time
	Userid      int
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
