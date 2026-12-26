package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetProfileById(ctx context.Context, req *mdv4.GetProfileByIdRequest) (*mdv4.GetProfileByIdResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	profile, ok, err := s.core.GetProfileById(ctx, user, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetProfileByIdResponse{
		Profile: conversion.ProfileFromCore(profile),
	}
	return res, nil
}

func (s *apiServer) GetAllProfiles(ctx context.Context, req *mdv4.GetAllProfilesRequest) (*mdv4.GetAllProfilesResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	profiles, err := s.core.GetAllProfiles(ctx, user)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	return &mdv4.GetAllProfilesResponse{
		Profiles: conversiontools.ConvertSlice(profiles, conversion.ProfileFromCore),
	}, nil
}

func (s *apiServer) UpsertProfile(ctx context.Context, req *mdv4.UpsertProfileRequest) (*mdv4.UpsertProfileResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	holding := conversion.ProfileToCore(req.Profile)
	err = s.core.UpsertProfile(ctx, user, holding)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertProfileResponse{}
	return res, nil
}
