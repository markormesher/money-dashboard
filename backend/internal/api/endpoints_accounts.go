package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetAccountById(ctx context.Context, req *mdv4.GetAccountByIdRequest) (*mdv4.GetAccountByIdResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	account, ok, err := s.core.GetAccountById(ctx, *user.ActiveProfile, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetAccountByIdResponse{
		Account: conversion.AccountFromCore(account),
	}
	return res, nil
}

func (s *apiServer) GetAllAccounts(ctx context.Context, req *mdv4.GetAllAccountsRequest) (*mdv4.GetAllAccountsResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	accounts, err := s.core.GetAllAccounts(ctx, *user.ActiveProfile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetAllAccountsResponse{
		Accounts: conversiontools.ConvertSlice(accounts, conversion.AccountFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertAccount(ctx context.Context, req *mdv4.UpsertAccountRequest) (*mdv4.UpsertAccountResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	account := conversion.AccountToCore(req.Account)
	err = s.core.UpsertAccount(ctx, *user.ActiveProfile, account)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertAccountResponse{}
	return res, nil
}
