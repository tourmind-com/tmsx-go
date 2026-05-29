package hotel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Service wraps a pre-configured http.Client (with auth middleware) and a base URL.
// It exposes one method per TMSX hotel operation.
type Service struct {
	httpClient *http.Client
	baseURL    string
}

// NewService is called by the top-level tmsx.NewClient — callers do not construct this directly.
func NewService(httpClient *http.Client, baseURL string) *Service {
	return &Service{httpClient: httpClient, baseURL: baseURL}
}

// --- StaticData --------------------------------------------------------------

func (s *Service) ListRegions(ctx context.Context, req *ListRegionsRequest) (*ListRegionsResponse, error) {
	var out ListRegionsResponse
	if err := s.do(ctx, "/v2/RegionList", req, &out); err != nil {
		return nil, err
	}
	if err := envelopeErr(out.Error, out.ResponseHeader); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Service) ListHotels(ctx context.Context, req *ListHotelsRequest) (*ListHotelsResponse, error) {
	var out ListHotelsResponse
	if err := s.do(ctx, "/v2/HotelStaticList", req, &out); err != nil {
		return nil, err
	}
	if err := envelopeErr(out.Error, out.ResponseHeader); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Service) ListRoomTypes(ctx context.Context, req *ListRoomTypesRequest) (*ListRoomTypesResponse, error) {
	var out ListRoomTypesResponse
	if err := s.do(ctx, "/v2/RoomStaticList", req, &out); err != nil {
		return nil, err
	}
	if err := envelopeErr(out.Error, out.ResponseHeader); err != nil {
		return nil, err
	}
	return &out, nil
}

// --- Availability & Booking --------------------------------------------------

func (s *Service) SearchHotel(ctx context.Context, req *SearchHotelRequest) (*SearchHotelResponse, error) {
	var out SearchHotelResponse
	if err := s.do(ctx, "/v2/HotelDetail", req, &out); err != nil {
		return nil, err
	}
	if err := envelopeErr(out.Error, out.ResponseHeader); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Service) CheckRoomRate(ctx context.Context, req *CheckRoomRateRequest) (*CheckRoomRateResponse, error) {
	var out CheckRoomRateResponse
	if err := s.do(ctx, "/v2/CheckRoomRate", req, &out); err != nil {
		return nil, err
	}
	if err := envelopeErr(out.Error, out.ResponseHeader); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Service) CreateOrder(ctx context.Context, req *CreateOrderRequest) (*CreateOrderResponse, error) {
	var out CreateOrderResponse
	if err := s.do(ctx, "/v2/CreateOrder", req, &out); err != nil {
		return nil, err
	}
	if err := envelopeErr(out.Error, out.ResponseHeader); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Service) SearchOrder(ctx context.Context, req *SearchOrderRequest) (*SearchOrderResponse, error) {
	var out SearchOrderResponse
	if err := s.do(ctx, "/v2/SearchOrder", req, &out); err != nil {
		return nil, err
	}
	if err := envelopeErr(out.Error, out.ResponseHeader); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Service) QueryBookings(ctx context.Context, req *QueryBookingsRequest) (*QueryBookingsResponse, error) {
	var out QueryBookingsResponse
	if err := s.do(ctx, "/v2/QueryBookings", req, &out); err != nil {
		return nil, err
	}
	if err := envelopeErr(out.Error, out.ResponseHeader); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Service) CancelOrder(ctx context.Context, req *CancelOrderRequest) (*CancelOrderResponse, error) {
	var out CancelOrderResponse
	if err := s.do(ctx, "/v2/CancelOrder", req, &out); err != nil {
		return nil, err
	}
	if err := envelopeErr(out.Error, out.ResponseHeader); err != nil {
		return nil, err
	}
	return &out, nil
}

// --- Internals --------------------------------------------------------------

func (s *Service) do(ctx context.Context, path string, req, out any) error {
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}
	url := s.baseURL + path
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if len(respBytes) == 0 {
		return fmt.Errorf("empty response body (HTTP %d)", resp.StatusCode)
	}
	if err := json.Unmarshal(respBytes, out); err != nil {
		return fmt.Errorf("unmarshal response: %w (body: %s)", err, truncate(string(respBytes), 200))
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// envelopeErr is exposed by package hotel but the typed exception types live in the
// top-level tmsx package. Service methods call this; if it returns non-nil, the
// caller already has a *tmsx.Error / *tmsx.AuthError / etc. behind the error
// interface. It's wired up via a callback set by the top-level Client during init —
// for now we lift the construction into a tiny local type that mirrors *tmsx.Error.
//
// (Avoids an import cycle between tmsx and tmsx/hotel.)
func envelopeErr(env *ErrorEnvelope, hdr *ResponseHeader) error {
	if env == nil || env.ErrorCode == "" {
		return nil
	}
	txn := ""
	if hdr != nil {
		txn = hdr.TransactionID
	}
	return &APIError{Code: env.ErrorCode, Message: env.ErrorMessage, TransactionID: txn}
}

// APIError is the hotel package's error type. The top-level tmsx package wraps
// it in tmsx.Error / AuthError / ValidationError when callers go through tmsx.NewClient.
type APIError struct {
	Code          string
	Message       string
	TransactionID string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("tmsx/hotel: [ErrorCode=%s] %s (TransactionID=%s)", e.Code, e.Message, e.TransactionID)
}
