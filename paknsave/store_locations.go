package scrapers

import (
	"math"
)

// StoreLocation represents a physical store with coordinates
type StoreLocation struct {
	Name      string
	Address   string
	Latitude  float64
	Longitude float64
	Distance  float64 // Will be calculated based on user location
}

// Haversine calculates the distance between two GPS coordinates in kilometers
func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Earth's radius in kilometers

	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0

	lat1 = lat1 * math.Pi / 180.0
	lat2 = lat2 * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1)*math.Cos(lat2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

// GetPakNSaveStores returns top 4 closest PakNSave stores to the given coordinates
func GetPakNSaveStores(lat, lon float64) []StoreLocation {
	// Hardcoded PakNSave locations across NZ
	allStores := []StoreLocation{
		// Auckland
		{Name: "PAK'nSAVE Sylvia Park", Address: "286 Mt Wellington Hwy, Mt Wellington, Auckland", Latitude: -36.9144, Longitude: 174.8397},
		{Name: "PAK'nSAVE Lincoln Road", Address: "20 Alderman Drive, Henderson, Auckland", Latitude: -36.8689, Longitude: 174.6394},
		{Name: "PAK'nSAVE Manukau", Address: "Cnr Great South & Lambie Drive, Manukau, Auckland", Latitude: -37.0082, Longitude: 174.8789},
		{Name: "PAK'nSAVE Royal Oak", Address: "582 Manukau Road, Royal Oak, Auckland", Latitude: -36.9042, Longitude: 174.7803},
		{Name: "PAK'nSAVE Westgate", Address: "Westgate Drive, Massey, Auckland", Latitude: -36.8100, Longitude: 174.6186},
		
		// Wellington
		{Name: "PAK'nSAVE Petone", Address: "Petone Avenue, Lower Hutt, Wellington", Latitude: -41.2270, Longitude: 174.8850},
		{Name: "PAK'nSAVE Porirua", Address: "Kenepuru Drive, Porirua, Wellington", Latitude: -41.1340, Longitude: 174.8425},
		{Name: "PAK'nSAVE Lower Hutt", Address: "Queens Drive, Lower Hutt, Wellington", Latitude: -41.2098, Longitude: 174.9088},
		
		// Christchurch
		{Name: "PAK'nSAVE Moorhouse", Address: "Moorhouse Avenue, Christchurch", Latitude: -43.5421, Longitude: 172.6306},
		{Name: "PAK'nSAVE Northlands", Address: "Main North Road, Christchurch", Latitude: -43.4729, Longitude: 172.6080},
		{Name: "PAK'nSAVE Riccarton", Address: "Riccarton Road, Christchurch", Latitude: -43.5320, Longitude: 172.6020},
		
		// Hamilton
		{Name: "PAK'nSAVE Te Rapa", Address: "Te Rapa Road, Hamilton", Latitude: -37.7367, Longitude: 175.2419},
		{Name: "PAK'nSAVE Clarence Street", Address: "Clarence Street, Hamilton", Latitude: -37.7870, Longitude: 175.2794},
	}

	// Calculate distances
	for i := range allStores {
		allStores[i].Distance = Haversine(lat, lon, allStores[i].Latitude, allStores[i].Longitude)
	}

	// Sort by distance and return top 4
	return getClosest4(allStores)
}

// GetCountdownStores returns top 4 closest Countdown stores
func GetCountdownStores(lat, lon float64) []StoreLocation {
	allStores := []StoreLocation{
		// Auckland
		{Name: "Countdown Sylvia Park", Address: "286 Mt Wellington Hwy, Auckland", Latitude: -36.9150, Longitude: 174.8400},
		{Name: "Countdown St Lukes", Address: "80 St Lukes Road, Auckland", Latitude: -36.8708, Longitude: 174.7364},
		{Name: "Countdown Manukau", Address: "Manukau City Centre, Auckland", Latitude: -37.0000, Longitude: 174.8800},
		{Name: "Countdown Botany", Address: "Botany Town Centre, Auckland", Latitude: -36.9339, Longitude: 174.9128},
		{Name: "Countdown Northwest", Address: "Northwest Shopping Centre, Auckland", Latitude: -36.8400, Longitude: 174.6500},
		
		// Wellington
		{Name: "Countdown Queensgate", Address: "Queensgate, Lower Hutt", Latitude: -41.2100, Longitude: 174.9100},
		{Name: "Countdown Thorndon", Address: "Thorndon, Wellington", Latitude: -41.2700, Longitude: 174.7800},
		{Name: "Countdown Kilbirnie", Address: "Kilbirnie, Wellington", Latitude: -41.3200, Longitude: 174.7900},
		
		// Christchurch
		{Name: "Countdown Northlands", Address: "Northlands, Christchurch", Latitude: -43.4700, Longitude: 172.6100},
		{Name: "Countdown Barrington", Address: "Barrington, Christchurch", Latitude: -43.5500, Longitude: 172.6100},
		{Name: "Countdown Riccarton", Address: "Riccarton, Christchurch", Latitude: -43.5300, Longitude: 172.6000},
		
		// Hamilton
		{Name: "Countdown Te Rapa", Address: "Te Rapa, Hamilton", Latitude: -37.7400, Longitude: 175.2400},
		{Name: "Countdown Chartwell", Address: "Chartwell, Hamilton", Latitude: -37.7700, Longitude: 175.2900},
	}

	for i := range allStores {
		allStores[i].Distance = Haversine(lat, lon, allStores[i].Latitude, allStores[i].Longitude)
	}

	return getClosest4(allStores)
}

// GetNewWorldStores returns top 4 closest New World stores
func GetNewWorldStores(lat, lon float64) []StoreLocation {
	allStores := []StoreLocation{
		// Auckland
		{Name: "New World Remuera", Address: "Remuera, Auckland", Latitude: -36.8800, Longitude: 174.8000},
		{Name: "New World St Heliers", Address: "St Heliers, Auckland", Latitude: -36.8500, Longitude: 174.8600},
		{Name: "New World Greenlane", Address: "Greenlane, Auckland", Latitude: -36.8900, Longitude: 174.7900},
		{Name: "New World Ponsonby", Address: "Ponsonby, Auckland", Latitude: -36.8600, Longitude: 174.7500},
		{Name: "New World Victoria Park", Address: "Victoria Park, Auckland", Latitude: -36.8500, Longitude: 174.7600},
		
		// Wellington
		{Name: "New World Thorndon", Address: "Thorndon, Wellington", Latitude: -41.2700, Longitude: 174.7800},
		{Name: "New World Chaffers", Address: "Chaffers, Wellington", Latitude: -41.2900, Longitude: 174.7900},
		{Name: "New World Khandallah", Address: "Khandallah, Wellington", Latitude: -41.2400, Longitude: 174.7700},
		
		// Christchurch
		{Name: "New World Bishopdale", Address: "Bishopdale, Christchurch", Latitude: -43.5000, Longitude: 172.5800},
		{Name: "New World Ilam", Address: "Ilam, Christchurch", Latitude: -43.5200, Longitude: 172.5700},
		{Name: "New World Ferrymead", Address: "Ferrymead, Christchurch", Latitude: -43.5500, Longitude: 172.7000},
		
		// Hamilton
		{Name: "New World Hamilton", Address: "Hamilton Central", Latitude: -37.7900, Longitude: 175.2800},
	}

	for i := range allStores {
		allStores[i].Distance = Haversine(lat, lon, allStores[i].Latitude, allStores[i].Longitude)
	}

	return getClosest4(allStores)
}

// getClosest4 returns the 4 closest stores
func getClosest4(stores []StoreLocation) []StoreLocation {
	// Simple bubble sort by distance
	for i := 0; i < len(stores); i++ {
		for j := i + 1; j < len(stores); j++ {
			if stores[j].Distance < stores[i].Distance {
				stores[i], stores[j] = stores[j], stores[i]
			}
		}
	}

	if len(stores) > 4 {
		return stores[:4]
	}
	return stores
}
