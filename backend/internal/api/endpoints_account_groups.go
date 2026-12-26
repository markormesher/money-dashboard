package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetAccountGroupById(ctx context.Context, req *mdv4.GetAccountGroupByIdRequest) (*mdv4.GetAccountGroupByIdResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	accountGroup, ok, err := s.core.GetAccountGroupById(ctx, *user.ActiveProfile, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetAccountGroupByIdResponse{
		AccountGroup: conversion.AccountGroupFromCore(accountGroup),
	}
	return res, nil
}

func (s *apiServer) GetAllAccountGroups(ctx context.Context, req *mdv4.GetAllAccountGroupsRequest) (*mdv4.GetAllAccountGroupsResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	accountGroups, err := s.core.GetAllAccountGroups(ctx, *user.ActiveProfile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetAllAccountGroupsResponse{
		AccountGroups: conversiontools.ConvertSlice(accountGroups, conversion.AccountGroupFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertAccountGroup(ctx context.Context, req *mdv4.UpsertAccountGroupRequest) (*mdv4.UpsertAccountGroupResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	accountGroup := conversion.AccountGroupToCore(req.AccountGroup)
	err = s.core.UpsertAccountGroup(ctx, *user.ActiveProfile, accountGroup)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertAccountGroupResponse{}
	return res, nil
}
