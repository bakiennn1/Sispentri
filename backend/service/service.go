package service

import (
	"context"
	"sispentri/backend/models/dto"
	"sispentri/backend/repository"
)

type UserService interface {
	CreatePatient(ctx context.Context, data dto.PatientRequest) error
	DeletePatient(ctx context.Context, idPatient int) error
}

type userService struct {
	repo repository.UserRepository
}

func NewService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreatePatient(ctx context.Context, data dto.PatientRequest) error {
	entityData := data.ToEntity()
	if err := entityData.Validate(); err != nil {
		return err
	}
	if err := s.repo.CreatePatient(ctx, entityData); err != nil {
		return err
	}
	return nil
}

func (s *userService) DeletePatient(ctx context.Context, idPatient int) error {
	return s.repo.DeletePatient(ctx, idPatient)
}
