package services_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"oolio-assignment/mocks"
	"oolio-assignment/services"

	"github.com/stretchr/testify/assert"
)

func TestValidateCoupon(t *testing.T) {
	tests := []struct {
		name           string
		code           string
		mockCount      func(code string) (int, error)
		expectedResult bool
		expectedError  bool
	}{
		{
			name:           "Code too short",
			code:           "SHORT",
			expectedResult: false,
		},
		{
			name:           "Code too long",
			code:           "WAYTOOLONGCODE",
			expectedResult: false,
		},
		{
			name: "Valid code found",
			code: "VALIDCODE",
			mockCount: func(code string) (int, error) {
				return 2, nil
			},
			expectedResult: true,
		},
		{
			name: "Valid code not found",
			code: "NOTEXIST",
			mockCount: func(code string) (int, error) {
				return 0, nil
			},
			expectedResult: false,
		},
		{
			name: "Repository error",
			code: "MOCKERROR",
			mockCount: func(code string) (int, error) {
				return 0, sql.ErrConnDone
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mocks.RepoMock{
				GetCouponFileCountFunc: tt.mockCount,
			}
			service := services.NewCouponService(repo)

			result, err := service.ValidateCoupon(tt.code)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedResult, result)
			}
		})
	}
}

func TestIngestCoupons(t *testing.T) {
	tests := []struct {
		name            string
		mockCount       func() (int, error)
		mockUpsert      func(code string, fileID int) error
		setup           func(t *testing.T) (string, func())
		expectedUpserts int
		expectedError   bool
	}{
		{
			name: "Already ingested",
			mockCount: func() (int, error) {
				return 100, nil
			},
			setup: func(t *testing.T) (string, func()) {
				return "anydir", func() {}
			},
			expectedUpserts: 0,
			expectedError:   false,
		},
		{
			name: "Successful ingestion",
			mockCount: func() (int, error) {
				return 0, nil
			},
			mockUpsert: func(code string, fileID int) error {
				return nil
			},
			setup: func(t *testing.T) (string, func()) {
				os.MkdirAll("./tmp", 0755)
				tempDir, err := os.MkdirTemp("./tmp", "coupons-test")
				assert.NoError(t, err)

				file1 := filepath.Join(tempDir, "file1.txt")
				os.WriteFile(file1, []byte("CODE1\nCODE2"), 0644)
				file2 := filepath.Join(tempDir, "file2.txt")
				os.WriteFile(file2, []byte("CODE3"), 0644)

				return tempDir, func() { os.RemoveAll(tempDir) }
			},
			expectedUpserts: 3,
			expectedError:   false,
		},
		{
			name: "Missing directory",
			mockCount: func() (int, error) {
				return 0, nil
			},
			setup: func(t *testing.T) (string, func()) {
				return "invalid-dir-path", func() {}
			},
			expectedUpserts: 0,
			expectedError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mocks.RepoMock{
				CountCouponsFunc: tt.mockCount,
				UpsertCouponFunc: tt.mockUpsert,
			}
			service := services.NewCouponService(repo)

			dir, cleanup := tt.setup(t)
			defer cleanup()

			err := service.IngestCoupons(dir)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedUpserts, len(repo.UpsertCouponCalls()))
			}
		})
	}
}
