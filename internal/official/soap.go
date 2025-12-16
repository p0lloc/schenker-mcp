package official

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
)

const soapEndpoint = "https://eschenker.dbschenker.com/webservice/trackingWebServiceV3"
const soapAction = "http://www.schenker.com/CustomerServices/eBusiness/ShipmentService/v3/getPublicShipmentDetails"

type SoapRequester interface {
	// GetPublicShipmentDetails fetches the raw XML SOAP response for given reference number
	GetPublicShipmentDetails(accessKey string, referenceNumber string) ([]byte, error)
}

// GetPublicShipmentDetails fetches the shipments for given reference number
func GetPublicShipmentDetails(soapRequester SoapRequester, accessKey string, referenceNumber string) ([]Shipment, error) {
	bz, err := soapRequester.GetPublicShipmentDetails(accessKey, referenceNumber)
	if err != nil {
		return nil, err
	}

	var response EnvelopeResponse
	err = xml.Unmarshal(bz, &response)
	if err != nil {
		return nil, err
	}

	return response.Body.GetPublicShipmentDetails.Output.Shipments, nil
}

type DummySoapRequester struct{}

// NewDummySoapRequester returns a new SoapRequester that uses dummy response from "example_soap_response.xml" in current directory
func NewDummySoapRequester() SoapRequester {
	return &DummySoapRequester{}
}

func (d DummySoapRequester) GetPublicShipmentDetails(accessKey string, referenceNumber string) ([]byte, error) {
	bz, err := os.ReadFile("example_soap_response.xml")
	if err != nil {
		return nil, err
	}

	return bz, nil
}

type DefaultSoapRequester struct{}

// NewDefaultSoapRequester returns a new SoapRequester that uses the official Schenker API
func NewDefaultSoapRequester() SoapRequester {
	return &DefaultSoapRequester{}
}

func (d DefaultSoapRequester) GetPublicShipmentDetails(accessKey string, referenceNumber string) ([]byte, error) {
	xmlData, err := marshalSoap(RequestEnvelope{
		SoapEnv: "http://schemas.xmlsoap.org/soap/envelope/",
		Tns:     "http://www.schenker.com/CustomerServices/eBusiness/ShipmentService/v3",
		Q1:      "http://www.schenker.com/SGI/v4_0",
		Body: RequestBody{
			GetPublicShipmentDetails: &GetPublicShipmentDetailsRequest{
				AccessKey: accessKey,
				Input: ShipmentDetailsRequest{
					ReferenceType:   "ff",
					ReferenceNumber: referenceNumber,
				},
			},
		},
	})

	if err != nil {
		return nil, err
	}

	req, _ := http.NewRequest(
		"POST",
		soapEndpoint,
		bytes.NewBuffer(xmlData),
	)

	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set(
		"SOAPAction",
		soapAction,
	)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	bz, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("soap request failed with status code: %d\n%s", resp.StatusCode, string(bz))
	}

	return bz, nil
}

// marshalSoap marshals a RequestEnvelope to XML
func marshalSoap(env RequestEnvelope) ([]byte, error) {
	output, err := xml.MarshalIndent(env, "", "  ")
	if err != nil {
		return nil, err
	}

	return append([]byte(xml.Header), output...), nil
}
