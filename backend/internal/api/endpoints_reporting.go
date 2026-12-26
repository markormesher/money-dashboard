package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
	"github.com/markormesher/money-dashboard/internal/schema"
)

func (s *apiServer) GetHoldingBalances(ctx context.Context, req *mdv4.GetHoldingBalancesRequest) (*mdv4.GetHoldingBalancesResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	balances, err := s.core.GetHoldingBalances(ctx, *user.ActiveProfile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetHoldingBalancesResponse{
		Balances: conversiontools.ConvertSlice(balances, conversion.SummaryBalanceFromCore),
	}
	return res, nil
}

func (s *apiServer) GetNonZeroMemoBalances(ctx context.Context, req *mdv4.GetNonZeroMemoBalancesRequest) (*mdv4.GetNonZeroMemoBalancesResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	balances, err := s.core.GetNonZeroMemoBalances(ctx, *user.ActiveProfile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetNonZeroMemoBalancesResponse{
		Balances: conversiontools.ConvertSlice(balances, conversion.SummaryBalanceFromCore),
	}
	return res, nil
}

func (s *apiServer) GetEnvelopeBalances(ctx context.Context, req *mdv4.GetEnvelopeBalancesRequest) (*mdv4.GetEnvelopeBalancesResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	balances, err := s.core.GetEnvelopeBalances(ctx, *user.ActiveProfile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetEnvelopeBalancesResponse{
		Balances: conversiontools.ConvertSlice(balances, conversion.EnvelopeBalanceFromCore),
	}
	return res, nil
}

func (s *apiServer) GetBalanceHistory(ctx context.Context, req *mdv4.GetBalanceHistoryRequest) (*mdv4.GetBalanceHistoryResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	startDate := conversion.ConvertIntToTime(req.StartDate)
	if err := schema.ValidateDate(startDate); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	endDate := conversion.ConvertIntToTime(req.EndDate)
	if err := schema.ValidateDate(endDate); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	balances, err := s.core.GetBalanceHistory(ctx, *user.ActiveProfile, startDate, endDate)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetBalanceHistoryResponse{
		Entries: conversiontools.ConvertSlice(balances, conversion.BalanceHistoryEntryFromCore),
	}
	return res, nil
}

func (s *apiServer) GetTaxReport(ctx context.Context, req *mdv4.GetTaxReportRequest) (*mdv4.GetTaxReportResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	report, err := s.core.GetTaxReport(ctx, *user.ActiveProfile, int(req.GetTaxYear()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetTaxReportResponse{
		TaxReport: conversion.TaxReportFromCore(report),
	}
	return res, nil
}
