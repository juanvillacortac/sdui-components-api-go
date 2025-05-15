package componentscatalogv1handler

import (
	"context"

	componentscatalogv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentscatalog/v1"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentscatalog/v1/componentscatalogv1connect"
	"buf.build/go/protovalidate"
	"connectrpc.com/connect"
)

var handler componentscatalogv1connect.ComponentsCatalogServiceHandler = &handlerImpl{}

type handlerImpl struct{}

func (h *handlerImpl) Ping(ctx context.Context, req *connect.Request[componentscatalogv1.PingRequest]) (*connect.Response[componentscatalogv1.PingResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	response := &componentscatalogv1.PingResponse{
		Pong: req.Msg.GetText(),
	}

	return connect.NewResponse(response), nil
}
