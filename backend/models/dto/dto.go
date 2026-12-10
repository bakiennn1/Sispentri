package dto

import "sispentri/backend/models/entity"

type PatientRequest struct {
	Name      string `json:"name" binding:"required"`
	Age       int    `json:"age" binding:"required"`
	Gender    string `json:"gender" binding:"required,oneof=Laki-laki Perempuan"`
	Device_id int    `json:"device_id" binding:"required"`
}

func (p PatientRequest) ToEntity() entity.Patient {
	return entity.Patient{
		Name:      p.Name,
		Age:       p.Age,
		Gender:    p.Gender,
		Device_id: p.Device_id,
	}
}
