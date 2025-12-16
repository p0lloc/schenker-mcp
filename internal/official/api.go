package official

import (
	"errors"

	"adoe.dev/schenker-mcp/internal/api"
	"adoe.dev/schenker-mcp/internal/util"
)

type API struct {
	accessToken string
}

const departureLocationType = "DEP"
const arrivalLocationType = "DES"

const pieceMeasurementType = "Piece"
const weightMeasurementType = "G"
const volumeMeasurementType = "ABJ"

func NewOfficialApi(accessToken string) *API {
	return &API{
		accessToken: accessToken,
	}
}

var defaultSoapRequester = NewDefaultSoapRequester()

// extractLocationByType returns the first location with the given type
func (a *API) extractLocationByType(locations []Location, typeName string) *Location {
	return util.SliceFind(locations, func(l Location) bool {
		return l.Type == typeName
	})
}

// convertLocationToParty converts a Schenker Location to a Party
func (a *API) convertLocationToParty(location Location) (api.Party, error) {
	if len(location.LocationIDs) == 0 {
		return api.Party{}, errors.New("location has no location id")
	}

	first := location.LocationIDs[0]
	return api.Party{
		Location: location.LocationName,
		Country:  first.IsoCountry,
	}, nil
}

// convertConsigmentMeasurement converts a Schenker Measure to a Measurement or nil if the value is nil
func (a *API) convertConsigmentMeasurement(m *Measure) *api.Measurement {
	if m == nil {
		return nil
	}

	return &api.Measurement{
		Value: m.MeasureValue.Value,
		Unit:  m.MeasureValue.Unit,
	}
}

// convertShipmentEvent converts a Schenker StatusEvent to a ShipmentEvent
func (a *API) convertShipmentEvent(e StatusEvent) api.ShipmentEvent {
	return api.ShipmentEvent{
		Code:        e.Status,
		Date:        e.Date,
		CountryCode: e.OccurredAt.LocationID.IsoCountry,
		Location:    e.OccurredAt.LocationName,
	}
}

// findMeasurementByType returns the first measurement with the given type
func (a *API) findMeasurementByType(measurements []Measure, typeName string) *Measure {
	return util.SliceFind(measurements, func(m Measure) bool {
		return m.Type == typeName
	})
}

func (a *API) GetPackageDetails(referenceNumber string) (api.DetailsResponse, error) {

	shipments, err := GetPublicShipmentDetails(defaultSoapRequester, a.accessToken, referenceNumber)
	if err != nil {
		return api.DetailsResponse{}, err
	}

	if len(shipments) == 0 {
		return api.DetailsResponse{}, errors.New("no shipments found")
	}

	shipment := shipments[0]

	departure := a.extractLocationByType(shipment.ShipmentInfo.ShipmentBasicInfo.Locations, departureLocationType)
	arrival := a.extractLocationByType(shipment.ShipmentInfo.ShipmentBasicInfo.Locations, arrivalLocationType)

	if departure == nil || arrival == nil {
		return api.DetailsResponse{}, errors.New("no departure or arrival location found")
	}

	pieces := a.findMeasurementByType(shipment.ShipmentInfo.ShipmentBasicInfo.ConsignmentMeasurements, pieceMeasurementType)
	weight := a.findMeasurementByType(shipment.ShipmentInfo.ShipmentBasicInfo.ConsignmentMeasurements, weightMeasurementType)
	volume := a.findMeasurementByType(shipment.ShipmentInfo.ShipmentBasicInfo.ConsignmentMeasurements, volumeMeasurementType)

	sender, err := a.convertLocationToParty(*departure)
	if err != nil {
		return api.DetailsResponse{}, err
	}

	receiver, err := a.convertLocationToParty(*arrival)
	if err != nil {
		return api.DetailsResponse{}, err
	}

	return api.DetailsResponse{
		STTNumber: shipment.ShipmentInfo.ShipmentBasicInfo.UniqueID,
		Sender:    sender,
		Receiver:  receiver,
		Measurements: api.Measurements{
			Pieces: util.MapOrDefault(pieces, func(m Measure) int {
				return int(m.MeasureValue.Value)
			}, 1),
			Weight: a.convertConsigmentMeasurement(weight),
			Volume: a.convertConsigmentMeasurement(volume),
		},
		Events:   util.SliceMap(shipment.ShipmentInfo.ShipmentBasicInfo.StatusEventList.StatusEvents, a.convertShipmentEvent),
		Packages: make([]api.Package, 0),
	}, nil
}
