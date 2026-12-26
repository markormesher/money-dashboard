package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetEnvelopeById(ctx context.Context, req *mdv4.GetEnvelopeByIdRequest) (*mdv4.GetEnvelopeByIdResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	envelope, ok, err := s.core.GetEnvelopeById(ctx, *user.ActiveProfile, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetEnvelopeByIdResponse{
		Envelope: conversion.EnvelopeFromCore(envelope),
	}
	return res, nil
}

func (s *apiServer) GetAllEnvelopes(ctx context.Context, req *mdv4.GetAllEnvelopesRequest) (*mdv4.GetAllEnvelopesResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	envelopes, err := s.core.GetAllEnvelopes(ctx, *user.ActiveProfile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetAllEnvelopesResponse{
		Envelopes: conversiontools.ConvertSlice(envelopes, conversion.EnvelopeFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertEnvelope(ctx context.Context, req *mdv4.UpsertEnvelopeRequest) (*mdv4.UpsertEnvelopeResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	envelope := conversion.EnvelopeToCore(req.Envelope)
	err = s.core.UpsertEnvelope(ctx, *user.ActiveProfile, envelope)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertEnvelopeResponse{}
	return res, nil
}
