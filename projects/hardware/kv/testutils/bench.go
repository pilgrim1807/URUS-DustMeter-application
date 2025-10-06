package testutils

import (
	"context"
	"math"
	"math/rand"
	"testing"

	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/kv"
)

// Benchmark runs some basic database benchmarks (see the list in `Run`).
func Benchmark(b *testing.B, mkDB MakeDBFn) {
	s := &benchmarkSuite{
		b:    b,
		mkDB: adaptMaker(mkDB),
	}

	s.Run()
}

type benchmarkSuite struct {
	b    *testing.B
	mkDB func() (kv.Database, func())
}

func (s *benchmarkSuite) Run() {
	s.b.Run("random-inserts-(16/16)", func(b *testing.B) {
		s.benchRandomInserts(b, 16, 16)
	})
	s.b.Run("random-inserts-(16/128)", func(b *testing.B) {
		s.benchRandomInserts(b, 16, 128)
	})
	s.b.Run("random-inserts-(128/17000)", func(b *testing.B) {
		s.benchRandomInserts(b, 128, 17000)
	})
	s.b.Run("counter-(10)", func(b *testing.B) {
		s.benchCounter(b, 10)
	})
	s.b.Run("random-inserts-single-tx-(16/16)", func(b *testing.B) {
		s.benchRandomInsertsSingleTX(b, 16, 16)
	})
	s.b.Run("random-inserts-concurrent-(16/128:10)", func(b *testing.B) {
		s.benchRandomInsertsConcurrent(b, 16, 128, 10)
	})
	s.b.Run("random-reads-(16/128:100000)", func(b *testing.B) {
		s.benchRandomReads(b, 16, 128, 100000)
	})
	s.b.Run("deletes-(16/128:100000)", func(b *testing.B) {
		s.benchDeletes(b, 16, 128, 100000)
	})
}

func (s *benchmarkSuite) benchRandomInserts(b *testing.B, keySize, valSize int) {
	db, cleanup := s.mkDB()
	defer cleanup()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		err := db.Update(func(tx kv.RWTransaction) error {
			return tx.Set(kv.NewEntry(randomBytes(keySize), randomBytes(valSize)))
		})
		if err != nil {
			b.Fatalf("update: %v", err)
		}
	}
}

func (s *benchmarkSuite) benchRandomInsertsSingleTX(b *testing.B, keySize, valSize int) {
	db, cleanup := s.mkDB()
	defer cleanup()

	b.ResetTimer()

	err := db.Update(func(tx kv.RWTransaction) error {
		for i := 0; i < b.N; i++ {
			err := tx.Set(kv.NewEntry(randomBytes(keySize), randomBytes(valSize)))
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		b.Fatalf("update: %v", err)
	}
}

func (s *benchmarkSuite) benchRandomInsertsConcurrent(b *testing.B, keySize, valSize, numGoroutines int) {
	db, cleanup := s.mkDB()
	defer cleanup()

	eg, _ := errgroup.WithContext(context.Background())

	allocTasks := allocateTasks(b.N, numGoroutines)
	b.Logf("allocated tasks: %v", allocTasks)

	b.ResetTimer()

	for ig := 0; ig < numGoroutines; ig++ {
		ig := ig
		eg.Go(func() error {
			numIncr := allocTasks[ig]
			for i := 0; i < numIncr; i++ {
				err := db.Update(func(tx kv.RWTransaction) error {
					return tx.Set(kv.NewEntry(randomBytes(keySize), randomBytes(valSize)))
				})
				if err != nil {
					return err
				}
			}

			return nil
		})
	}

	err := eg.Wait()
	if err != nil {
		b.Fatalf("inserts: %v", err)
	}
}

func (s *benchmarkSuite) benchCounter(b *testing.B, numGoroutines int) {
	db, cleanup := s.mkDB()
	defer cleanup()

	eg, _ := errgroup.WithContext(context.Background())

	counterKey := "myCounter"

	allocTasks := allocateTasks(b.N, numGoroutines)
	b.Logf("allocated tasks: %v", allocTasks)

	b.ResetTimer()

	for ig := 0; ig < numGoroutines; ig++ {
		ig := ig
		eg.Go(func() error {
			numIncr := allocTasks[ig]
			for ii := 0; ii < numIncr; ii++ {
				err := db.Update(func(tx kv.RWTransaction) error {
					_, err := incrementCounter(tx, counterKey)

					return err
				})
				if err != nil {
					return err
				}
			}

			return nil
		})
	}

	err := eg.Wait()
	if err != nil {
		b.Fatalf("increments: %v", err)
	}

	err = db.View(func(tx kv.ReadTransaction) error {
		counterValue, err := getCounter(tx, counterKey)
		if err != nil {
			return err
		}

		exp := uint64(b.N)
		if exp != counterValue {
			b.Fatalf("%d != %d", exp, counterValue)
		}

		return nil
	})
	if err != nil {
		b.Fatalf("check: %v", err)
	}
}

func (s *benchmarkSuite) benchRandomReads(b *testing.B, keySize, valSize, numRecordsInDB int) {
	db, cleanup := s.mkDB()
	defer cleanup()

	kvs := make([]keyValB, 0, numRecordsInDB)
	maxPerTransaction := 1000

	for i := 0; i < numRecordsInDB; i++ {
		kvs = append(kvs, keyValB{randomBytes(keySize), randomBytes(valSize)})
	}

	chunks := lo.Chunk(kvs, maxPerTransaction)

	b.Logf("filling db...")
	for _, chunk := range chunks {
		err := db.Update(func(tx kv.RWTransaction) error {
			for _, x := range chunk {
				err := tx.Set(kv.NewEntry(x.k, x.v))
				if err != nil {
					return err
				}

			}

			return nil
		})
		if err != nil {
			b.Fatalf("insert: %v", err)
		}
	}
	b.Logf("done filling db...")

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		err := db.View(func(tx kv.ReadTransaction) error {
			kvx := kvs[rand.Intn(len(kvs))]
			_, err := tx.Get(kvx.k)
			return err
		})
		if err != nil {
			b.Fatalf("update: %v", err)
		}
	}
}

func (s *benchmarkSuite) benchDeletes(b *testing.B, keySize, valSize, numRecordsInDB int) {
	db, cleanup := s.mkDB()
	defer cleanup()

	kvs := make([]keyValB, 0, numRecordsInDB)
	maxPerTransaction := 1000

	for i := 0; i < numRecordsInDB; i++ {
		kvs = append(kvs, keyValB{randomBytes(keySize), randomBytes(valSize)})
	}

	chunks := lo.Chunk(kvs, maxPerTransaction)

	b.Logf("filling db...")
	for _, chunk := range chunks {
		err := db.Update(func(tx kv.RWTransaction) error {
			for _, x := range chunk {
				err := tx.Set(kv.NewEntry(x.k, x.v))
				if err != nil {
					return err
				}

			}

			return nil
		})
		if err != nil {
			b.Fatalf("insert: %v", err)
		}
	}
	b.Logf("done filling db...")

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		err := db.Update(func(tx kv.RWTransaction) error {
			kvx := kvs[rand.Intn(len(kvs))]
			err := tx.Delete(kvx.k)
			return err
		})
		if err != nil {
			b.Fatalf("delete: %v", err)
		}
	}
}

func randomBytes(len int) []byte {
	res := make([]byte, len)
	_, err := rand.Read(res)
	if err != nil {
		panic(err)
	}

	return res
}

func allocateTasks(numTasks, numWorkes int) []int {
	part := int(math.Ceil(float64(numTasks) / float64(numWorkes)))
	res := []int{}

	rem := numTasks
	for i := 0; i < numWorkes; i++ {
		alloc := min(part, rem)
		res = append(res, alloc)
		rem -= alloc
	}

	if lo.Sum(res) != numTasks {
		panic("bug in allocate tasks")
	}

	return res
}

func min(x, y int) int {
	if x < y {
		return x
	}
	return y
}
