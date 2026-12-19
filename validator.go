package go_geohash

func validateLatitude(latitude float64) bool {
	return latitude >= -90.0 && latitude < 90.0
}

func validateLongitude(longitude float64) bool {
	return longitude >= -180.0 && longitude < 180.0
}

func validateGeohashLength(length int) bool {
	return length >= 0 && length <= 9
}
