package entity

import (
	"errors"
)

type Patient struct {
	Name      string `gorm:"column:name"`
	Age       int    `gorm:"column:age"`
	Gender    string `gorm:"column:gender"`
	Device_id int    `gorm:"column:device_id"`
}

func (Patient) TableName() string {
	return "patients"
}

func (p Patient) Validate() error {
	if p.Name == "" {
		return errors.New("nama harus diisi")
	} else if p.Age == 0 {
		return errors.New("umur harus diisi")
	} else if p.Gender == "" {
		return errors.New("gender harus diisi")
	} else if p.Device_id == 0 {
		return errors.New("id_device harus diisi")
	}

	if len(p.Name) < 3 {
		return errors.New("panjang nama minimal 3")
	} else if p.Gender != "Laki-laki" && p.Gender != "Perempuan" {
		return errors.New("Gender tidak ditemukan")
	}
	return nil
}

type DataPatient struct {
	Id        int    `gorm:"column:id"`
	Id_device int    `gorm:"device_id"`
	Name      string `gorm:"column:name"`
	Age       int    `gorm:"column:age"`
	Gender    string `gorm:"column:gender"`
	Bpm       int    `gorm:"column:bpm"`
	Spo2      int    `gorm:"column:spo2"`
	Temp      int    `gorm:"column:temperature_celsius"`
}
