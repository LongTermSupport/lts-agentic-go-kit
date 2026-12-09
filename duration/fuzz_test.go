package duration

import (
	"errors"
	"math"
	"math/big"
	"testing"
	"time"
)

func FuzzTimesIsExactOrTooLong(f *testing.F) {
	f.Add(3, int64(time.Second))
	f.Add(0, int64(math.MaxInt64))
	f.Add(1, int64(math.MaxInt64))
	f.Add(2, int64(math.MaxInt64))
	f.Add(-1, int64(time.Second))
	f.Add(5, int64(-1))
	f.Add(math.MaxInt, int64(2))
	f.Fuzz(func(t *testing.T, n int, unit int64) {
		got, err := Times(n, time.Duration(unit))
		product := new(big.Int).Mul(big.NewInt(int64(n)), big.NewInt(unit))
		fits := n >= 0 && unit >= 0 && product.IsInt64()
		switch {
		case fits && (err != nil || int64(got) != product.Int64()):
			t.Fatalf("Times(%d, %d) = %v, %v; want %v", n, unit, got, err, product)
		case !fits && !errors.Is(err, ErrTooLong):
			t.Fatalf("Times(%d, %d) = %v, %v; want ErrTooLong", n, unit, got, err)
		}
	})
}
