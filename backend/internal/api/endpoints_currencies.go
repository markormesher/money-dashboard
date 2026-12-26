package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetCurrencyById(ctx context.Context, req *mdv4.GetCurrencyByIdRequest) (*mdv4.GetCurrencyByIdResponse, error) {
	_, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	currency, ok, err := s.core.GetCurrencyById(ctx, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetCurrencyByIdResponse{
		Currency: conversion.CurrencyFromCore(currency),
	}
	return res, nil
}

func (s *apiServer) GetAllCurrencies(ctx context.Context, req *mdv4.GetAllCurrenciesRequest) (*mdv4.GetAllCurrenciesResponse, error) {
	_, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	currencies, err := s.core.GetAllCurrencies(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetAllCurrenciesResponse{
		Currencies: conversiontools.ConvertSlice(currencies, conversion.CurrencyFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertCurrency(ctx context.Context, req *mdv4.UpsertCurrencyRequest) (*mdv4.UpsertCurrencyResponse, error) {
	_, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	currency := conversion.CurrencyToCore(req.Currency)
	err = s.core.UpsertCurrency(ctx, currency)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertCurrencyResponse{}
	return res, nil
}
