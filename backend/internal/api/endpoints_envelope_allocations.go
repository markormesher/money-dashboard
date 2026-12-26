package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetEnvelopeAllocationById(ctx context.Context, req *mdv4.GetEnvelopeAllocationByIdRequest) (*mdv4.GetEnvelopeAllocationByIdResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	account, ok, err := s.core.GetEnvelopeAllocationById(ctx, *user.ActiveProfile, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetEnvelopeAllocationByIdResponse{
		EnvelopeAllocation: conversion.EnvelopeAllocationFromCore(account),
	}
	return res, nil
}

func (s *apiServer) GetAllEnvelopeAllocations(ctx context.Context, req *mdv4.GetAllEnvelopeAllocationsRequest) (*mdv4.GetAllEnvelopeAllocationsResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	accounts, err := s.core.GetAllEnvelopeAllocations(ctx, *user.ActiveProfile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetAllEnvelopeAllocationsResponse{
		EnvelopeAllocations: conversiontools.ConvertSlice(accounts, conversion.EnvelopeAllocationFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertEnvelopeAllocation(ctx context.Context, req *mdv4.UpsertEnvelopeAllocationRequest) (*mdv4.UpsertEnvelopeAllocationResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	account := conversion.EnvelopeAllocationToCore(req.EnvelopeAllocation)
	err = s.core.UpsertEnvelopeAllocation(ctx, *user.ActiveProfile, account)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertEnvelopeAllocationResponse{}
	return res, nil
}
