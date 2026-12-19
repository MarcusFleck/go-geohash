package go_geohash

import (
	"fmt"
	"testing"
)

func Test_CalcLength(t *testing.T) {
	//lat := -29.6788889
	//long := -51.115
	length := -1
	latL, longL := calcLengths(length)

	fmt.Println(latL, longL)
}

func Test_Interleave(t *testing.T) {
	a := float64(22)
	b := float64(23)

	interleave(a, b)
}

func Test_Encode(t *testing.T) {
	latitude := 32.449247755342455
	longitude := -99.73357454336144
	geohashLength := 9
	expected := "9vc0de0nx"

	actual, _ := Encode(latitude, longitude, geohashLength)
	if actual != expected {
		t.Errorf("Wrong geohash! expected: %s, got: %s", expected, actual)
	}
}

func Benchmark_Encode(b *testing.B) {
	latitude := 32.449247755342455
	longitude := -99.73357454336144
	geohashLength := 9

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Encode(latitude, longitude, geohashLength)
	}
}
