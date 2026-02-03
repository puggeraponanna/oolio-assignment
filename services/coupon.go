package services

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

type CouponService interface {
	ValidateCoupon(code string) (bool, error)
}

type couponService struct {
	baseDir string
}

func NewCouponService(baseDir string) *couponService {
	return &couponService{baseDir: baseDir}
}

func (s *couponService) ValidateCoupon(code string) (bool, error) {
	if len(code) < 8 || len(code) > 10 {
		return false, nil
	}

	files, err := os.ReadDir(s.baseDir)
	if err != nil {
		return false, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var matchCount int32
	var wg sync.WaitGroup

	for _, f := range files {
		wg.Add(1)
		go func(filename string) {
			defer wg.Done()

			found, err := s.searchInFile(ctx, filepath.Join(s.baseDir, filename), code)
			if err != nil || !found {
				return
			}
			if atomic.AddInt32(&matchCount, 1) >= 2 {
				cancel()
			}
		}(f.Name())
	}

	wg.Wait()

	return atomic.LoadInt32(&matchCount) >= 2, nil
}

func (s *couponService) searchInFile(ctx context.Context, path string, code string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return false, nil
		default:
			if strings.TrimSpace(scanner.Text()) == code {
				return true, nil
			}
		}
	}

	return false, scanner.Err()
}
