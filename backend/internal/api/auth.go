package api

import (
	"context"
	"fmt"

	"connectrpc.com/connect/v2"
	"github.com/markormesher/money-dashboard/internal/schema"
)

func (s *apiServer) getReqUser(ctx context.Context) (schema.User, error) {
	info, ok := connect.CallInfoForServerContext(ctx)
	if !ok {
		return schema.User{}, fmt.Errorf("no server call details")
	}

	extUsername := info.RequestHeader().Get("remote-user")
	extName := info.RequestHeader().Get("remote-name")

	if extUsername == "" || extName == "" {
		if s.core.Config.DevMode {
			extUsername = "demo-user"
			extName = "Demo User"
		} else {
			return schema.User{}, fmt.Errorf("no user details provided")
		}
	}

	user, err := s.core.GetOrCreateUser(ctx, extUsername, extName)
	if err != nil {
		return schema.User{}, err
	}

	return user, nil
}
