package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	"github.com/markormesher/money-dashboard/internal/api/conversion"
	mdv4 "github.com/markormesher/money-dashboard/internal/api_gen/moneydashboard/v4"
	"github.com/markormesher/money-dashboard/internal/conversiontools"
)

func (s *apiServer) GetCategoryById(ctx context.Context, req *mdv4.GetCategoryByIdRequest) (*mdv4.GetCategoryByIdResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	category, ok, err := s.core.GetCategoryById(ctx, *user.ActiveProfile, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, "")
	}

	res := &mdv4.GetCategoryByIdResponse{
		Category: conversion.CategoryFromCore(category),
	}
	return res, nil
}

func (s *apiServer) GetAllCategories(ctx context.Context, req *mdv4.GetAllCategoriesRequest) (*mdv4.GetAllCategoriesResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	categories, err := s.core.GetAllCategories(ctx, *user.ActiveProfile)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.GetAllCategoriesResponse{
		Categories: conversiontools.ConvertSlice(categories, conversion.CategoryFromCore),
	}
	return res, nil
}

func (s *apiServer) UpsertCategory(ctx context.Context, req *mdv4.UpsertCategoryRequest) (*mdv4.UpsertCategoryResponse, error) {
	user, err := s.getReqUser(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err.Error()).WithCause(err)
	}

	category := conversion.CategoryToCore(req.Category)
	err = s.core.UpsertCategory(ctx, *user.ActiveProfile, category)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	res := &mdv4.UpsertCategoryResponse{}
	return res, nil
}
