package unofficial

import (
	"adoe.dev/schenker-mcp/internal/api"
	"adoe.dev/schenker-mcp/internal/util"
)

type API struct {
}

func NewUnofficialApi() *API {
	return &API{}
}

func (a *API) GetPackageDetails(referenceNumber string) (api.DetailsResponse, error) {
	queryPuzzle, err := GetPuzzleForQuery(referenceNumber)
	if err != nil {
		return api.DetailsResponse{}, err
	}

	queryPuzzleSolution, err := SolveCaptcha(queryPuzzle)
	if err != nil {
		return api.DetailsResponse{}, err
	}

	sttNumber, err := QuerySttNumber(referenceNumber, queryPuzzleSolution)
	if err != nil {
		return api.DetailsResponse{}, err
	}

	detailsPuzzle, err := GetPuzzleForDetails(sttNumber)
	if err != nil {
		return api.DetailsResponse{}, err
	}

	detailsPuzzleSolution, err := SolveCaptcha(detailsPuzzle)
	if err != nil {
		return api.DetailsResponse{}, err
	}

	details, err := GetPackageDetails(sttNumber, detailsPuzzleSolution)
	if err != nil {
		return api.DetailsResponse{}, err
	}

	return a.convertDetails(details), nil
}

// convertMeasurement converts a Schenker MeasuredVal to a Measurement or nil if the value is nil
func (a *API) convertMeasurement(m *MeasuredVal) *api.Measurement {
	if m == nil {
		return nil
	}

	return &api.Measurement{
		Value: m.Value,
		Unit:  m.Unit,
	}
}

// convertShipmentEvent converts a Schenker ShipmentEvent to a ShipmentEvent or nil if the value is nil
func (a *API) convertShipmentEvent(e ShipmentEvent) api.ShipmentEvent {
	return api.ShipmentEvent{
		Code:        e.Code,
		Date:        e.Date.Format("2006-01-02T15:04:05Z"),
		CountryCode: e.Location.CountryCode,
		Location:    e.Location.Name,
	}
}

// convertPackageEvent converts a Schenker PackageEvent to a PackageEvent
func (a *API) convertPackageEvent(e PackageEvent) api.PackageEvent {
	return api.PackageEvent{
		Code:     e.Code,
		Date:     e.Date.Format("2006-01-02T15:04:05Z"),
		Location: e.Location,
	}
}

// convertPackage converts a Schenker Package to a Package
func (a *API) convertPackage(p Package) api.Package {
	return api.Package{
		ID:     p.ID,
		Events: util.SliceMap(p.Events, a.convertPackageEvent),
	}
}

// convertDetails converts a full Schenker details response to our DetailsResponse
func (a *API) convertDetails(d TrackingResponse) api.DetailsResponse {
	return api.DetailsResponse{
		STTNumber: d.STTNumber,
		Sender: api.Party{
			Name:     util.SliceIndexOrNil(d.References.Shipper, 0),
			Country:  d.Location.ShipperPlace.Country,
			Location: d.Location.ShipperPlace.City,
			ZipCode:  &d.Location.ShipperPlace.PostCode,
		},
		Receiver: api.Party{
			Name:     util.SliceIndexOrNil(d.References.Consignee, 0),
			Country:  d.Location.DeliverTo.Country,
			Location: d.Location.DeliverTo.City,
			ZipCode:  &d.Location.DeliverTo.PostCode,
		},
		Measurements: api.Measurements{
			Pieces: d.Goods.Pieces,
			Weight: a.convertMeasurement(d.Goods.Weight),
			Volume: a.convertMeasurement(d.Goods.Volume),
		},
		Events:   util.SliceMap(d.Events, a.convertShipmentEvent),
		Packages: util.SliceMap(d.Packages, a.convertPackage),
	}
}
