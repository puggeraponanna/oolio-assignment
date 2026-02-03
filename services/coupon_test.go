package services_test

import (
	"os"
	"path/filepath"
	"testing"

	"oolio-assignment/services"

	"github.com/dgraph-io/badger/v4"
	"github.com/stretchr/testify/assert"
)

func TestCouponService(t *testing.T) {
	os.MkdirAll("./tmp", 0755)

	tempDir, err := os.MkdirTemp("./tmp", "coupons-test")
	assert.NoError(t, err)
	defer os.RemoveAll(tempDir)

	badgerDir, err := os.MkdirTemp("./tmp", "badger-test")
	assert.NoError(t, err)
	defer os.RemoveAll(badgerDir)

	db, err := badger.Open(badger.DefaultOptions(badgerDir).WithLogger(nil))
	assert.NoError(t, err)
	defer db.Close()

	file1 := filepath.Join(tempDir, "file1.txt")
	os.WriteFile(file1, []byte("CODE12345\nCODE67890\nVALIDONLY1"), 0644)
	file2 := filepath.Join(tempDir, "file2.txt")
	os.WriteFile(file2, []byte("CODE12345\nVALIDONLY2"), 0644)

	service := services.NewCouponService(tempDir, db)

	tests := []struct {
		name       string
		code       string
		preIngest  bool // Expected before ingestion
		postIngest bool // Expected after ingestion
	}{
		{
			name:       "Appearing in 2 files",
			code:       "CODE12345",
			preIngest:  true,
			postIngest: true,
		},
		{
			name:       "Appearing in 1 file only (CODE67890)",
			code:       "CODE67890",
			preIngest:  false,
			postIngest: false,
		},
		{
			name:       "Appearing in 1 file only (VALIDONLY1)",
			code:       "VALIDONLY1",
			preIngest:  false,
			postIngest: false,
		},
		{
			name:       "Non-existent code",
			code:       "NONEXISTENT",
			preIngest:  false,
			postIngest: false,
		},
		{
			name:       "Too short code",
			code:       "SHORT",
			preIngest:  false,
			postIngest: false,
		},
	}

	// 1. Test before ingestion (Fallback/File Search)
	for _, tt := range tests {
		t.Run(tt.name+" (pre-ingest)", func(t *testing.T) {
			actual, err := service.ValidateCoupon(tt.code)
			assert.NoError(t, err)
			assert.Equal(t, tt.preIngest, actual)
		})
	}

	// 2. Run ingestion
	service.StartBackgroundIngestion()

	// 3. Test after ingestion (Indexed)
	for _, tt := range tests {
		t.Run(tt.name+" (post-ingest)", func(t *testing.T) {
			actual, err := service.ValidateCoupon(tt.code)
			assert.NoError(t, err)
			assert.Equal(t, tt.postIngest, actual)
		})
	}
}

func BenchmarkValidateCoupon(b *testing.B) {
	couponDir := "./couponbase"
	if _, err := os.Stat(couponDir); os.IsNotExist(err) {
		b.Skip("couponbase directory not found")
	}

	badgerDir, _ := os.MkdirTemp("./tmp", "bench-badger")
	defer os.RemoveAll(badgerDir)
	db, _ := badger.Open(badger.DefaultOptions(badgerDir).WithLogger(nil))
	defer db.Close()

	service := services.NewCouponService(couponDir, db)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := service.ValidateCoupon("SUPER100")
		if err != nil {
			b.Fatalf("validation failed: %v", err)
		}
	}
}

func BenchmarkValidateCouponIndexed(b *testing.B) {
	couponDir := "./couponbase"
	if _, err := os.Stat(couponDir); os.IsNotExist(err) {
		b.Skip("couponbase directory not found")
	}

	badgerDir, _ := os.MkdirTemp("./tmp", "bench-indexed")
	defer os.RemoveAll(badgerDir)
	db, _ := badger.Open(badger.DefaultOptions(badgerDir).WithLogger(nil))
	defer db.Close()

	service := services.NewCouponService(couponDir, db)

	db.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte("c:SUPER100"), []byte{1, 2})
	})

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := service.ValidateCoupon("SUPER100")
		if err != nil {
			b.Fatalf("validation failed: %v", err)
		}
	}
}
