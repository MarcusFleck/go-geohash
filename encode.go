package go_geohash

import (
	"errors"
	"math"
)

var alphabet = []byte{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'j', 'k', 'm', 'n', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z'}

func Encode(latitude float64, longitude float64, geohashLength int) (string, error) {
	if !validateLatitude(latitude) {
		return "", errors.New("latitude not valid")
	}

	if !validateLongitude(longitude) {
		return "", errors.New("longitude not valid")
	}

	if !validateGeohashLength(geohashLength) {
		return "", errors.New("geohash length not valid")
	}

	//Geohashes are encoded in four steps:

	// 1. Convert Latitude and Longitude Ranges to Latitude and Longitude Lengths.
	latitudeLength, longitudeLength := calcLengths(geohashLength)
	// 2. Convert Latitude and Longitude to their respective Latitude and Longitude Codes.
	latitudeQstep := 180 / math.Pow(2.0, latitudeLength)
	latitudeCode := math.Floor((latitude + 90) / latitudeQstep)

	longitudeQstep := 360 / math.Pow(2.0, longitudeLength)
	longitudeCode := math.Floor((longitude + 180) / longitudeQstep)
	// 3. Combine Latitude and Longitude codes into a single Binary Geohash.

	var binaryGeohash uint64
	if latitudeLength == longitudeLength {
		binaryGeohash = interleave(longitudeCode, latitudeCode)
	} else {
		binaryGeohash = interleave(latitudeCode, longitudeCode)
	}

	// 4. Encode the Binary Geohash as a string
	if geohashLength <= 0 {
		geohashLength = int(longitudeLength / 2.5)
	}

	geohash := make([]byte, geohashLength)

	for i := 0; i < geohashLength; i++ {
		geohashN := binaryGeohash >> (5 * i) & 0x1F
		geohash[(geohashLength-i)-1] = alphabet[geohashN]
	}

	return string(geohash), nil
}

func calcLengths(geohashLength int) (latitudeLength, longitudeLength float64) {
	//TODO check which int size to use, probably int8

	const temp = float64(2.5)

	if geohashLength > 0 {
		latitudeLength = math.Floor(temp * float64(geohashLength))
		longitudeLength = math.Ceil(temp * float64(geohashLength))
	} else {
		//TODO this can later be used for precision based geohashing
		// This represents the ranges for geohashLength of 9
		latitudeRange := 0.000042915344
		longitudeRange := 0.000042915344

		initialLatitudeLenght := math.Floor(math.Log2(180.0 / latitudeRange))
		initialLatitudeLenght2 := math.Floor(temp * (math.Floor((initialLatitudeLenght + 0.5) / temp)))

		initialLongitudeLength := math.Floor(math.Log2(360.0 / longitudeRange))
		initialLongitudeLength2 := math.Ceil(temp * (math.Floor((initialLongitudeLength) / temp)))

		latitudeLength = math.Floor(temp * math.Min(math.Floor((initialLatitudeLenght2+0.5)/temp), math.Floor(initialLongitudeLength2/temp)))
		longitudeLength = math.Ceil(temp * math.Min(math.Floor((initialLatitudeLenght2+0.5)/temp), math.Floor(initialLongitudeLength2/temp)))
	}

	return
}

func interleave(a, b float64) uint64 {
	//A: 1 0 1 1 0
	//B:   1 1 0 0 1
	//Combined:  1 1 0 1 1 0 1 0 0 1

	var result uint64
	aBits := uint64(a)
	bBits := uint64(b)

	maxBits := max(aBits, bBits)

	position := 0

	for i := range maxBits {
		if i < bBits {
			bit := (bBits >> i) & 1
			result |= bit << position
			position++
		}

		if i < aBits {
			bit := (aBits >> i) & 1
			result |= bit << position
			position++
		}
	}

	return result
}
