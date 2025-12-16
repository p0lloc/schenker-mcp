package api

// DetailsResponse contains information about a shipment and related events and packages
type DetailsResponse struct {
	STTNumber    string          `json:"sttNumber"`
	Sender       Party           `json:"sender"`
	Receiver     Party           `json:"receiver"`
	Measurements Measurements    `json:"measurements"`
	Events       []ShipmentEvent `json:"events"`
	Packages     []Package       `json:"packages"`
}

// ShipmentEvent contains information about an event that happened during a shipment
type ShipmentEvent struct {
	// Code is Schenker's internal code of the event
	Code string `json:"code"`
	// Date contains the date and time of the event (in RFC3339 format)
	Date string `json:"date"`
	// CountryCode is the code of the country where the event happened
	CountryCode string `json:"countryCode"`
	// Location is the name of the location where the event happened
	Location string `json:"location"`
}

// Package contains information about a package that was shipped
type Package struct {
	// Schenker's internal ID of the package
	ID string `json:"id"`
	// Events about the package
	Events []PackageEvent `json:"events"`
}

// PackageEvent contains information about an event that happened during shipment of a Package
type PackageEvent struct {
	// Code is Schenker's internal code of the event
	Code string `json:"code"`
	// Date contains the date and time of the event (in RFC3339 format)
	Date string `json:"date"`
	// Location is the name of the location where the event happened
	Location string `json:"location"`
}

type Party struct {
	// Location is the name of the location where the event happened
	Location string `json:"location"`
	// Country is the name of the country where the event happened
	Country string `json:"country"`

	Name    *string `json:"name"`    // Optional
	ZipCode *string `json:"zipCode"` // Optional
}

type Measurements struct {
	// Pieces is the number of pieces that were shipped
	Pieces int `json:"pieces"`
	// Weight is the weight of the shipment (optional)
	Weight *Measurement `json:"weight"`
	// Volume is the volume of the shipment (optional)
	Volume *Measurement `json:"volume"`
}

// Measurement contains information about a measurement and its unit
type Measurement struct {
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

// SchenkerApi is an interface for accessing Schenker's API
type SchenkerApi interface {
	// GetPackageDetails returns details about a shipment with the given reference number
	GetPackageDetails(referenceNumber string) (DetailsResponse, error)
}
