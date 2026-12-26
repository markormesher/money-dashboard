package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetAssetById(ctx context.Context, req *mdv4.GetAssetByIdRequest) (*mdv4.GetAssetByIdResponse, error) {
	_, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	asset, ok, err := s.core.GetAssetById(ctx, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetAssetByIdResponse{
		Asset: conversion.AssetFromCore(asset),
	}
	return res, nil
}

func (s *apiServer) GetAllAssets(ctx context.Context, req *mdv4.GetAllAssetsRequest) (*mdv4.GetAllAssetsResponse, error) {
	_, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	assets, err := s.core.GetAllAssets(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetAllAssetsResponse{
		Assets: conversiontools.ConvertSlice(assets, conversion.AssetFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertAsset(ctx context.Context, req *mdv4.UpsertAssetRequest) (*mdv4.UpsertAssetResponse, error) {
	_, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	asset := conversion.AssetToCore(req.Asset)
	err = s.core.UpsertAsset(ctx, asset)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertAssetResponse{}
	return res, nil
}
