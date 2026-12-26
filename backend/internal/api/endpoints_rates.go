package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetLatestRates(ctx context.Context, req *mdv4.GetLatestRatesRequest) (*mdv4.GetLatestRatesResponse, error) {
	_, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	rates, err := s.core.GetLatestRates(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetLatestRatesResponse{
		Rates: conversiontools.ConvertSlice(rates, conversion.RateFromCore),
	}
	return res, nil
}

func (s *apiServer) GetHistoricAverageRates(ctx context.Context, req *mdv4.GetHistoricAverageRatesRequest) (*mdv4.GetHistoricAverageRatesResponse, error) {
	_, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	rates, err := s.core.GetHistoricAverageRates(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetHistoricAverageRatesResponse{
		Rates: conversiontools.ConvertSlice(rates, conversion.RateFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertRate(ctx context.Context, req *mdv4.UpsertRateRequest) (*mdv4.UpsertRateResponse, error) {
	info, _ := connect.CallInfoForServerContext(ctx)
	secret := info.RequestHeader().Get("x-api-key")
	if secret != s.core.Config.ExternalDataSecret {
		return nil, connect.NewError(connect.CodeUnauthenticated, "")
	}

	rate := conversion.RateToCore(req.Rate)
	err := s.core.UpsertRate(ctx, rate)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertRateResponse{}
	return res, nil
}
