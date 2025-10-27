package repository

import (
	"belajar-golang-unit-test/entity"

	"github.com/stretchr/testify/mock"
)

type CategoryRepositoryMock struct {
	Mock mock.Mock
}

func (repository CategoryRepositoryMock) FindById(id string) *entity.Category {
	argumens := repository.Mock.Called(id)
	if argumens.Get(0) == nil {
		return nil
	}
	category := argumens.Get(0).(entity.Category)
	return &category
}
