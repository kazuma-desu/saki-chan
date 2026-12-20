package feature_test

import (
	"fmt"
	"testing"

	"app/library"
	"app/tests"
)

func BenchmarkRepeatedScan(b *testing.B) {
	for _, count := range []int{1000, 10000, 50000} {
		b.Run(fmt.Sprintf("%dk", count/1000), func(b *testing.B) {
			client := tests.New(b)
			archive := tests.CBZ(b, map[string][]byte{"1.jpg": []byte("page")})
			files := make(map[string][]byte, count)
			for i := range count {
				files[fmt.Sprintf("Series %04d/Book c%03d.cbz", i/100, i%100+1)] = archive
			}
			lib := tests.Library(b, client, files)
			if first := tests.Scan(b, client, &lib); first.Added != count {
				b.Fatalf("initial scan: %+v", first)
			}
			ctx := client.Context()
			quiet := func(int, int, string) error { return nil }
			b.ReportAllocs()
			for b.Loop() {
				result, err := library.Scan(ctx, &lib, quiet)
				if err != nil || result != (library.ScanResult{Found: count}) {
					b.Fatalf("repeat scan: %+v, %v", result, err)
				}
			}
		})
	}
}
