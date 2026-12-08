package entity

import (
	"errors"
)

type Patient struct {
	Name      string `gorm:"column:name"`
	Gender    string `gorm:"column:gender"`
	Device_id int    `gorm:"column:device_id"`
}

func (Patient) TableName() string {
	return "patients"
}

func (p Patient) Validate() error {
	if len(p.Name) < 3 {
		return errors.New("panjang nama minimal 3")
	} else if p.Gender != "Laki-laki" && p.Gender != "Perempuan" {
		return errors.New("Gender tidak ditemukan")
	}
	return nil
}
