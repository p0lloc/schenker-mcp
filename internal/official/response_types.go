package official

import "encoding/xml"

type EnvelopeResponse struct {
	XMLName xml.Name     `xml:"Envelope"`
	Body    ResponseBody `xml:"Body"`
}

type ResponseBody struct {
	GetPublicShipmentDetails *GetPublicShipmentDetailsResponse `xml:"http://www.schenker.com/CustomerServices/eBusiness/ShipmentService/v3 getPublicShipmentDetailsResponse,omitempty"`
	Fault                    *SOAPFault                        `xml:"Fault,omitempty"`
}

type GetPublicShipmentDetailsResponse struct {
	Output ShipmentDetailsPublicViewType `xml:"out"`
}

type ShipmentDetailsPublicViewType struct {
	Shipments []Shipment `xml:"http://www.schenker.com/SGI/v4_0 Shipment"`
}

type Shipment struct {
	ShipmentInfo ShipmentExtended `xml:"http://www.schenker.com/SGI/v4_0 ShipmentInfo"`
}

type ShipmentExtended struct {
	ShipmentBasicInfo *ShipmentBasic `xml:"http://www.schenker.com/SGI/v4_0 ShipmentBasicInfo"`
}

type ShipmentBasic struct {
	UniqueID                string           `xml:"http://www.schenker.com/SGI/v4_0 UniqueID"`
	Locations               []Location       `xml:"http://www.schenker.com/SGI/v4_0 Location,omitempty"`
	StatusEventList         *StatusEventList `xml:"http://www.schenker.com/SGI/v4_0 StatusEventList,omitempty"`
	ConsignmentMeasurements []Measure        `xml:"http://www.schenker.com/SGI/v4_0 ConsignmentMeasurements,omitempty"`
}

type Measure struct {
	MeasureValue MeasureValue `xml:"MeasureValue"`
	Type         string       `xml:"type,attr"` // required
}

type MeasureValue struct {
	Value float64 `xml:",chardata"`
	Unit  string  `xml:"unit,attr"` // required
}

type LocationID struct {
	Value      string `xml:",chardata"`
	CodeType   string `xml:"codeType,attr"` // required
	IsoCountry string `xml:"isoCountry,attr,omitempty"`
}

type Location struct {
	LocationIDs  []LocationID `xml:"LocationID,omitempty"`
	LocationName string       `xml:"LocationName,omitempty"`
	Type         string       `xml:"type,attr"` // required
}

type StatusEventList struct {
	StatusEvents []StatusEvent `xml:"http://www.schenker.com/SGI/v4_0 StatusEvent,omitempty"`
}

type StatusEvent struct {
	Status     string             `xml:"Status"`
	Date       string             `xml:"Date"`
	Time       string             `xml:"Time,omitempty"`
	OccurredAt *QualifiedLocation `xml:"http://www.schenker.com/SGI/v4_0 OccurredAt,omitempty"`
}

type QualifiedLocation struct {
	XMLName      xml.Name    `xml:"http://www.schenker.com/SGI/v4_0 OccurredAt"`
	LocationID   *LocationID `xml:"LocationID,omitempty"`
	LocationName string      `xml:"LocationName,omitempty"`
}

type SOAPFault struct {
	FaultCode   string `xml:"faultcode"`
	FaultString string `xml:"faultstring"`
	Detail      string `xml:"detail,omitempty"`
}
