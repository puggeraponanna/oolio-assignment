package mocks

import (
	"oolio-assignment/repository"
	"oolio-assignment/services"
)

//go:generate moq -out mock_repo.go . Repo
//go:generate moq -out mock_coupon.go . CouponService

type Repo interface {
	repository.Repo
}

type CouponService interface {
	services.CouponService
}
