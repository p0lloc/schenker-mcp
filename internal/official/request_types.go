package official

import "encoding/xml"

type RequestEnvelope struct {
	XMLName xml.Name `xml:"soapenv:Envelope"`
	SoapEnv string   `xml:"xmlns:soapenv,attr"`
	Tns     string   `xml:"xmlns:tns,attr"`
	Q1      string   `xml:"xmlns:Q1,attr"`

	Body RequestBody `xml:"soapenv:Body"`
}

type RequestBody struct {
	GetPublicShipmentDetails *GetPublicShipmentDetailsRequest `xml:"tns:getPublicServiceShipmentDetails"`
}

type GetPublicShipmentDetailsRequest struct {
	AccessKey string                 `xml:"AccessKey"`
	Input     ShipmentDetailsRequest `xml:"in"`
}

type ShipmentDetailsRequest struct {
	ReferenceType   string `xml:"Q1:referenceType"`
	ReferenceNumber string `xml:"Q1:referenceNumber"`
}
