// Package hotel exposes typed request/response shapes and a Service that drives
// the TMSX hotel API operations.
//
// Request shapes capture the fields the spec marks as required + the most
// commonly-needed optional fields. To pass less-common fields, embed the typed
// struct in a map[string]any (Go SDK doesn't currently mirror the full long-tail
// of optional spec fields).
//
// Response shapes use json.RawMessage for sub-trees that have many optional
// nested fields; callers that need deep typing can unmarshal into their own
// structs from the RawMessage.
package hotel

import "encoding/json"

// RequestHeader is auto-injected by the SDK auth transport; callers do NOT set this.
// It's included on these structs only for symmetry with the wire format.
type RequestHeader struct {
	AgentCode     string `json:"AgentCode,omitempty"`
	UserName      string `json:"UserName,omitempty"`
	Password      string `json:"Password,omitempty"`
	RequestTime   string `json:"RequestTime,omitempty"`
	TransactionID string `json:"TransactionID,omitempty"`
}

// ResponseHeader echoes the request's TransactionID + adds the server's ResponseTime.
type ResponseHeader struct {
	ResponseTime  string `json:"ResponseTime,omitempty"`
	TransactionID string `json:"TransactionID,omitempty"`
}

// ErrorEnvelope is the application-level error returned inside an HTTP 200 body.
type ErrorEnvelope struct {
	ErrorCode    string `json:"ErrorCode,omitempty"`
	ErrorMessage string `json:"ErrorMessage,omitempty"`
}

// --- StaticData --------------------------------------------------------------

type ListRegionsRequest struct {
	CountryCode   string         `json:"CountryCode,omitempty"`
	RequestHeader *RequestHeader `json:"RequestHeader,omitempty"`
}

type Region struct {
	RegionID         string `json:"RegionID,omitempty"`
	Name             string `json:"Name,omitempty"`
	NameCN           string `json:"NameCN,omitempty"`
	RegionNameLong   string `json:"RegionNameLong,omitempty"`
	RegionNameLongCN string `json:"RegionNameLongCN,omitempty"`
	CountryCode      string `json:"CountryCode,omitempty"`
}

type ListRegionsResponse struct {
	ResponseHeader   *ResponseHeader  `json:"ResponseHeader,omitempty"`
	Error            *ErrorEnvelope   `json:"Error,omitempty"`
	RegionListResult *RegionListResult `json:"RegionListResult,omitempty"`
}

type RegionListResult struct {
	Regions []Region `json:"Regions,omitempty"`
}

type ListHotelsRequest struct {
	HotelCodes    []int          `json:"HotelCodes,omitempty"`
	Page          int            `json:"Page,omitempty"`
	PageSize      int            `json:"PageSize,omitempty"`
	RequestHeader *RequestHeader `json:"RequestHeader,omitempty"`
}

type ListHotelsResponse struct {
	ResponseHeader        *ResponseHeader `json:"ResponseHeader,omitempty"`
	Error                 *ErrorEnvelope  `json:"Error,omitempty"`
	HotelStaticListResult json.RawMessage `json:"HotelStaticListResult,omitempty"`
}

type ListRoomTypesRequest struct {
	HotelCodes    []int          `json:"HotelCodes,omitempty"`
	RequestHeader *RequestHeader `json:"RequestHeader,omitempty"`
}

type ListRoomTypesResponse struct {
	ResponseHeader *ResponseHeader `json:"ResponseHeader,omitempty"`
	Error          *ErrorEnvelope  `json:"Error,omitempty"`
	RoomList       json.RawMessage `json:"RoomList,omitempty"`
}

// --- Availability & Booking --------------------------------------------------

type PaxRoom struct {
	Adults       int   `json:"Adults"`
	Children     int   `json:"Children,omitempty"`
	ChildrenAges []int `json:"ChildrenAges,omitempty"`
	RoomCount    int   `json:"RoomCount,omitempty"`
}

type SearchHotelRequest struct {
	CheckIn       string         `json:"CheckIn"`
	CheckOut      string         `json:"CheckOut"`
	HotelCodes    []int          `json:"HotelCodes"`
	PaxRooms      []PaxRoom      `json:"PaxRooms"`
	IsDailyPrice  bool           `json:"IsDailyPrice,omitempty"`
	Nationality   string         `json:"Nationality,omitempty"`
	Timeout       int            `json:"Timeout,omitempty"`
	RequestHeader *RequestHeader `json:"RequestHeader,omitempty"`
}

type SearchHotelResponse struct {
	ResponseHeader *ResponseHeader   `json:"ResponseHeader,omitempty"`
	Error          *ErrorEnvelope    `json:"Error,omitempty"`
	Hotels         []json.RawMessage `json:"Hotels,omitempty"`
}

type CheckRoomRateRequest struct {
	CheckIn       string         `json:"CheckIn"`
	CheckOut      string         `json:"CheckOut"`
	HotelCodes    []int          `json:"HotelCodes"`
	PaxRooms      []PaxRoom      `json:"PaxRooms"`
	RateCode      string         `json:"RateCode"`
	Nationality   string         `json:"Nationality,omitempty"`
	RequestHeader *RequestHeader `json:"RequestHeader,omitempty"`
}

type CheckRoomRateResponse struct {
	ResponseHeader *ResponseHeader `json:"ResponseHeader,omitempty"`
	Error          *ErrorEnvelope  `json:"Error,omitempty"`
	Hotel          json.RawMessage `json:"Hotel,omitempty"`
}

type CreateOrderRequest struct {
	AgentRefID    string          `json:"AgentRefID"`
	CheckIn       string          `json:"CheckIn"`
	CheckOut      string          `json:"CheckOut"`
	HotelCode     int             `json:"HotelCode"`
	RateCode      string          `json:"RateCode"`
	CurrencyCode  string          `json:"CurrencyCode,omitempty"`
	PaxRooms      []PaxRoom       `json:"PaxRooms,omitempty"`
	ContactInfo   json.RawMessage `json:"ContactInfo,omitempty"`
	RequestHeader *RequestHeader  `json:"RequestHeader,omitempty"`
}

type CreateOrderResponse struct {
	ResponseHeader *ResponseHeader `json:"ResponseHeader,omitempty"`
	Error          *ErrorEnvelope  `json:"Error,omitempty"`
	OrderInfo      json.RawMessage `json:"OrderInfo,omitempty"`
}

type SearchOrderRequest struct {
	AgentRefID    string         `json:"AgentRefID,omitempty"`
	OrderID       string         `json:"OrderID,omitempty"`
	RequestHeader *RequestHeader `json:"RequestHeader,omitempty"`
}

type SearchOrderResponse struct {
	ResponseHeader *ResponseHeader `json:"ResponseHeader,omitempty"`
	Error          *ErrorEnvelope  `json:"Error,omitempty"`
	OrderInfo      json.RawMessage `json:"OrderInfo,omitempty"`
}

type QueryBookingsRequest struct {
	From          string         `json:"From"`
	To            string         `json:"To"`
	DateType      string         `json:"DateType"`
	Page          int            `json:"Page"`
	PageSize      int            `json:"PageSize"`
	RequestHeader *RequestHeader `json:"RequestHeader,omitempty"`
}

type QueryBookingsResponse struct {
	ResponseHeader *ResponseHeader `json:"ResponseHeader,omitempty"`
	Error          *ErrorEnvelope  `json:"Error,omitempty"`
	OrderList      json.RawMessage `json:"OrderList,omitempty"`
}

type CancelOrderRequest struct {
	AgentRefID    string         `json:"AgentRefID"`
	RequestHeader *RequestHeader `json:"RequestHeader,omitempty"`
}

type CancelOrderResponse struct {
	ResponseHeader *ResponseHeader `json:"ResponseHeader,omitempty"`
	Error          *ErrorEnvelope  `json:"Error,omitempty"`
	CancelResult   json.RawMessage `json:"CancelResult,omitempty"`
}
