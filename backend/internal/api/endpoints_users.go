package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
)

func (s *apiServer) GetUser(ctx context.Context, req *mdv4.GetUserRequest) (*mdv4.GetUserResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	res := &mdv4.GetUserResponse{
		User: conversion.UserFromCore(user),
	}
	return res, nil
}

func (s *apiServer) SetActiveProfile(ctx context.Context, req *mdv4.SetActiveProfileRequest) (*mdv4.SetActiveProfileResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	profile := conversion.ProfileToCore(req.Profile)
	err = s.core.SetActiveProfile(ctx, user, profile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	return &mdv4.SetActiveProfileResponse{}, nil
}
