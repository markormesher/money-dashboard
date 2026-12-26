package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetEnvelopeTransferById(ctx context.Context, req *mdv4.GetEnvelopeTransferByIdRequest) (*mdv4.GetEnvelopeTransferByIdResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	envelopeTransfer, ok, err := s.core.GetEnvelopeTransferById(ctx, *user.ActiveProfile, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetEnvelopeTransferByIdResponse{
		EnvelopeTransfer: conversion.EnvelopeTransferFromCore(envelopeTransfer),
	}
	return res, nil
}

func (s *apiServer) GetEnvelopeTransferPage(ctx context.Context, req *mdv4.GetEnvelopeTransferPageRequest) (*mdv4.GetEnvelopeTransferPageResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	page, err := s.core.GetEnvelopeTransferPage(ctx, *user.ActiveProfile, req.Page, req.PerPage, req.SearchPattern)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetEnvelopeTransferPageResponse{
		Total:            page.Total,
		FilteredTotal:    page.FilteredTotal,
		FilteredEntities: conversiontools.ConvertSlice(page.FilteredEntities, conversion.EnvelopeTransferFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertEnvelopeTransfer(ctx context.Context, req *mdv4.UpsertEnvelopeTransferRequest) (*mdv4.UpsertEnvelopeTransferResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	envelopeTransfer := conversion.EnvelopeTransferToCore(req.EnvelopeTransfer)
	err = s.core.UpsertEnvelopeTransfer(ctx, *user.ActiveProfile, envelopeTransfer)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertEnvelopeTransferResponse{}
	return res, nil
}

func (s *apiServer) DeleteEnvelopeTransfer(ctx context.Context, req *mdv4.DeleteEnvelopeTransferRequest) (*mdv4.DeleteEnvelopeTransferResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	err = s.core.DeleteEnvelopeTransfer(ctx, *user.ActiveProfile, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.DeleteEnvelopeTransferResponse{}
	return res, nil
}

func (s *apiServer) CloneEnvelopeTransfers(ctx context.Context, req *mdv4.CloneEnvelopeTransfersRequest) (*mdv4.CloneEnvelopeTransfersResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	ids := []uuid.UUID{}

	for _, rawId := range req.Ids {
		id, err := uuid.Parse(rawId)
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
		}

		ids = append(ids, id)
	}

	err = s.core.CloneEnvelopeTransfers(ctx, *user.ActiveProfile, ids, conversion.ConvertIntToTime(req.Date))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.CloneEnvelopeTransfersResponse{}
	return res, nil
}
