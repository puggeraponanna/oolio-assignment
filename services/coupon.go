package services

import (
	"bufio"
	"log"
	"oolio-assignment/repository"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type CouponService interface {
	IngestCoupons(baseDir string) error
	ValidateCoupon(code string) (bool, error)
}

type couponService struct {
	repo repository.Repo
}

func NewCouponService(repo repository.Repo) *couponService {
	return &couponService{repo: repo}
}

func (s *couponService) IngestCoupons(baseDir string) error {
	count, err := s.repo.CountCoupons()
	if err == nil && count > 0 {
		log.Println("Coupons already ingested")
		return nil
	}

	files, err := os.ReadDir(baseDir)
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	for i, file := range files {
		wg.Add(1)
		go func(fileID int, name string) {
			defer wg.Done()
			path := filepath.Join(baseDir, name)
			err := s.ingestFile(path, fileID+1)
			if err != nil {
				log.Println("Error ingesting file ", err)
			}
		}(i, file.Name())
	}

	wg.Wait()
	log.Println("Coupon ingestion complete.")
	return nil
}

func (s *couponService) ingestFile(path string, fileID int) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	log.Println("Starting ingestion of file: ", path)

	scanner := bufio.NewScanner(file)
	batchSize := 10000
	var batch []string
	batchNumber := 0
	totalProcessed := 0

	for scanner.Scan() {
		code := strings.TrimSpace(scanner.Text())
		batch = append(batch, code)
		totalProcessed++

		if len(batch) >= batchSize {
			batchNumber++
			err := s.processBatch(batch, fileID)
			if err != nil {
				return err
			}
			log.Printf("[%s] Processed batch %d (Total count: %d)", filepath.Base(path), batchNumber, totalProcessed)
			batch = nil
		}
	}

	if len(batch) > 0 {
		batchNumber++
		s.processBatch(batch, fileID)
		log.Printf("[%s] Processed final batch %d (Total count: %d)", filepath.Base(path), batchNumber, totalProcessed)
	}

	if err := scanner.Err(); err != nil {
		return err
	}
	log.Println("Completed ingestion of file: ", path)
	return nil
}

func (s *couponService) processBatch(batch []string, fileID int) error {
	for _, code := range batch {
		if err := s.repo.UpsertCoupon(code, fileID); err != nil {
			return err
		}
	}
	return nil
}

func (s *couponService) ValidateCoupon(code string) (bool, error) {
	if len(code) < 8 || len(code) > 10 {
		return false, nil
	}
	count, err := s.repo.GetCouponFileCount(code)
	if err != nil {
		return false, err
	}
	return count >= 2, nil
}
