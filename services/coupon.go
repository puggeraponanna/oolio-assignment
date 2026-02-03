package services

import (
	"bufio"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/dgraph-io/badger/v4"
)

type CouponService interface {
	ValidateCoupon(code string) (bool, error)
	StartBackgroundIngestion()
}

type couponService struct {
	baseDir   string
	db        *badger.DB
	ingesting int32
	indexed   int32
}

func NewCouponService(baseDir string, db *badger.DB) *couponService {
	return &couponService{
		baseDir: baseDir,
		db:      db,
	}
}

func (s *couponService) StartBackgroundIngestion() {
	if !atomic.CompareAndSwapInt32(&s.ingesting, 0, 1) {
		return
	}
	defer atomic.StoreInt32(&s.ingesting, 0)
	defer atomic.StoreInt32(&s.indexed, 1)

	log.Println("Starting background coupon ingestion")

	files, err := os.ReadDir(s.baseDir)
	if err != nil {
		log.Printf("Error reading coupon directory: %v", err)
		return
	}

	for i, f := range files {
		if f.IsDir() {
			continue
		}
		log.Printf("Indexing file %d/%d: %s", i+1, len(files), f.Name())
		err := s.indexFile(f.Name(), i)
		if err != nil {
			log.Printf("Error indexing file %s: %v", f.Name(), err)
		}
	}

	log.Println("Background coupon ingestion complete.")
}

func (s *couponService) indexFile(filename string, fileIndex int) error {
	path := filepath.Join(s.baseDir, filename)
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0

	const batchSize = 50000
	codes := make([]string, 0, batchSize)

	flush := func() error {
		if len(codes) == 0 {
			return nil
		}
		err := s.db.Update(func(txn *badger.Txn) error {
			for _, code := range codes {
				key := []byte("c:" + code)
				item, err := txn.Get(key)
				var val []byte
				if err == nil {
					val, _ = item.ValueCopy(nil)
				}

				exists := false
				for _, b := range val {
					if int(b) == fileIndex {
						exists = true
						break
					}
				}

				if !exists {
					val = append(val, byte(fileIndex))
					if err := txn.Set(key, val); err != nil {
						return err
					}
				}
			}
			return nil
		})
		codes = codes[:0]
		return err
	}

	for scanner.Scan() {
		code := strings.TrimSpace(scanner.Text())
		if code == "" {
			continue
		}
		codes = append(codes, code)

		if len(codes) >= batchSize {
			if err := flush(); err != nil {
				return err
			}
		}

		count++
		if count%100000 == 0 {
			log.Printf("indexed %d coupons in %s", count, filename)
		}
	}

	if err := flush(); err != nil {
		return err
	}

	return scanner.Err()
}

func (s *couponService) ValidateCoupon(code string) (bool, error) {
	if len(code) < 8 || len(code) > 10 {
		return false, nil
	}

	foundInIndex := false
	matchCount := 0
	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte("c:" + code))
		if err != nil {
			return err
		}
		val, _ := item.ValueCopy(nil)
		matchCount = len(val)
		foundInIndex = true
		return nil
	})

	if err == nil && foundInIndex {
		if matchCount >= 2 {
			return true, nil
		}
		if atomic.LoadInt32(&s.ingesting) == 0 && atomic.LoadInt32(&s.indexed) == 1 {
			return false, nil
		}
	}

	if atomic.LoadInt32(&s.ingesting) == 1 || atomic.LoadInt32(&s.indexed) == 0 {
		return s.validateByFileSearch(code)
	}

	return false, nil
}

func (s *couponService) validateByFileSearch(code string) (bool, error) {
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
