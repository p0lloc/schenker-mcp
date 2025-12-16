package unofficial

import "time"

type ReferenceQueryResponse struct {
	Result []ReferenceQueryData `json:"result"`
}

type ReferenceQueryData struct {
	Id string `json:"id"`
}

type TrackingResponse struct {
	STTNumber  string          `json:"sttNumber"`
	References References      `json:"references"`
	Goods      Goods           `json:"goods"`
	Events     []ShipmentEvent `json:"events"`
	Packages   []Package       `json:"packages"`
	Location   LocationBlock   `json:"location"`
}

type References struct {
	Shipper   []string `json:"shipper"`
	Consignee []string `json:"consignee"`
}

type Goods struct {
	Pieces int          `json:"pieces"`
	Volume *MeasuredVal `json:"volume"`
	Weight *MeasuredVal `json:"weight"`
}

type MeasuredVal struct {
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

type ShipmentEvent struct {
	Code     string        `json:"code"`
	Date     time.Time     `json:"date"`
	Location EventLocation `json:"location"`
}

type EventLocation struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	CountryCode string `json:"countryCode"`
}

type Package struct {
	ID     string         `json:"id"`
	Events []PackageEvent `json:"events"`
}

type PackageEvent struct {
	Code     string    `json:"code"`
	Date     time.Time `json:"date"`
	Location string    `json:"location"`
}

type LocationBlock struct {
	DeliverTo    Place `json:"deliverTo"`
	ShipperPlace Place `json:"shipperPlace"`
}

type Place struct {
	Country  string `json:"country"`
	City     string `json:"city"`
	PostCode string `json:"postCode"`
}
