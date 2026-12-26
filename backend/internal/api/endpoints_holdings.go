package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetHoldingById(ctx context.Context, req *mdv4.GetHoldingByIdRequest) (*mdv4.GetHoldingByIdResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	holding, ok, err := s.core.GetHoldingById(ctx, *user.ActiveProfile, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetHoldingByIdResponse{
		Holding: conversion.HoldingFromCore(holding),
	}
	return res, nil
}

func (s *apiServer) GetAllHoldings(ctx context.Context, req *mdv4.GetAllHoldingsRequest) (*mdv4.GetAllHoldingsResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	holdings, err := s.core.GetAllHoldings(ctx, *user.ActiveProfile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetAllHoldingsResponse{
		Holdings: conversiontools.ConvertSlice(holdings, conversion.HoldingFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertHolding(ctx context.Context, req *mdv4.UpsertHoldingRequest) (*mdv4.UpsertHoldingResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	holding := conversion.HoldingToCore(req.Holding)
	err = s.core.UpsertHolding(ctx, *user.ActiveProfile, holding)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertHoldingResponse{}
	return res, nil
}
