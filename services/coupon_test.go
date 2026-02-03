package services_test

import (
	"os"
	"path/filepath"
	"testing"

	"oolio-assignment/services"

	"github.com/stretchr/testify/assert"
)

func TestCouponService(t *testing.T) {
	os.MkdirAll("./tmp", 0755)
	tempDir, err := os.MkdirTemp("./tmp", "coupons-test")
	assert.NoError(t, err)
	defer os.RemoveAll(tempDir)

	file1 := filepath.Join(tempDir, "file1.txt")
	os.WriteFile(file1, []byte("CODE12345\nCODE67890\nVALIDONLY1"), 0644)
	file2 := filepath.Join(tempDir, "file2.txt")
	os.WriteFile(file2, []byte("CODE12345\nVALIDONLY2"), 0644)

	service := services.NewCouponService(tempDir)

	tests := []struct {
		name           string
		code           string
		expectedResult bool
	}{
		{
			name:           "Valid: appearing in 2 files",
			code:           "CODE12345",
			expectedResult: true,
		},
		{
			name:           "Invalid: appearing in only 1 file (file1)",
			code:           "CODE67890",
			expectedResult: false,
		},
		{
			name:           "Invalid: appearing in only 1 file (file1 only)",
			code:           "VALIDONLY1",
			expectedResult: false,
		},
		{
			name:           "Invalid: appearing in only 1 file (file2 only)",
			code:           "VALIDONLY2",
			expectedResult: false,
		},
		{
			name:           "Invalid: short code",
			code:           "SHORT",
			expectedResult: false,
		},
		{
			name:           "Invalid: long code",
			code:           "WAYTOOLONGCODE",
			expectedResult: false,
		},
		{
			name:           "Invalid: non-existent code",
			code:           "NONEXISTENT",
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := service.ValidateCoupon(tt.code)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedResult, actual)
		})
	}
}

func BenchmarkValidateCoupon(b *testing.B) {
	couponDir := "./couponbase"

	if _, err := os.Stat(couponDir); os.IsNotExist(err) {
		b.Skip("couponbase directory not found")
	}

	service := services.NewCouponService(couponDir)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := service.ValidateCoupon("SUPER100")
		if err != nil {
			b.Fatalf("validation failed: %v", err)
		}
	}
}
