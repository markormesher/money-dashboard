package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetTransactionById(ctx context.Context, req *mdv4.GetTransactionByIdRequest) (*mdv4.GetTransactionByIdResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	transaction, ok, err := s.core.GetTransactionById(ctx, *user.ActiveProfile, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetTransactionByIdResponse{
		Transaction: conversion.TransactionFromCore(transaction),
	}
	return res, nil
}

func (s *apiServer) GetTransactionPage(ctx context.Context, req *mdv4.GetTransactionPageRequest) (*mdv4.GetTransactionPageResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	page, err := s.core.GetTransactionPage(ctx, *user.ActiveProfile, req.Page, req.PerPage, req.SearchPattern)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetTransactionPageResponse{
		Total:            page.Total,
		FilteredTotal:    page.FilteredTotal,
		FilteredEntities: conversiontools.ConvertSlice(page.FilteredEntities, conversion.TransactionFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertTransaction(ctx context.Context, req *mdv4.UpsertTransactionRequest) (*mdv4.UpsertTransactionResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	transaction := conversion.TransactionToCore(req.Transaction)
	err = s.core.UpsertTransaction(ctx, *user.ActiveProfile, transaction)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertTransactionResponse{}
	return res, nil
}

func (s *apiServer) DeleteTransaction(ctx context.Context, req *mdv4.DeleteTransactionRequest) (*mdv4.DeleteTransactionResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	err = s.core.DeleteTransaction(ctx, *user.ActiveProfile, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.DeleteTransactionResponse{}
	return res, nil
}

func (s *apiServer) GetPayees(ctx context.Context, req *mdv4.GetPayeesRequest) (*mdv4.GetPayeesResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	payees, err := s.core.GetPayees(ctx, *user.ActiveProfile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetPayeesResponse{
		Payees: payees,
	}
	return res, nil
}
