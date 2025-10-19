package componentsrendererv1handler

import (
	"context"
	"strings"
	"sync"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs/components"
	componentsrendererv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentsrenderer/v1"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentsrenderer/v1/componentsrendererv1connect"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/api"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine/runtimes/vm"
	// "bitbucket.org/bakingthecookie/sdui-core-go/pkg/modules"
	// "bitbucket.org/bakingthecookie/sdui-core-go/pkg/modules/actions"
	// iam "bitbucket.org/bakingthecookie/sdui-iam-api-go/client"
	"buf.build/go/protovalidate"
	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/structpb"
)

var (
	engineOptions []engine.RenderEngineOption
	handler       componentsrendererv1connect.ComponentsRendererServiceHandler
)

func init() {
	engineOptions = append(engineOptions,
		engine.WithComponentHandlers(components.ComponentsHandlersMap),
		engine.WithComponentsRepository(componentsRepo),
	)
	handler = &handlerImpl{
		engine: engine.NewRenderEngine(engineOptions...),
	}
}

type handlerImpl struct {
	engine *engine.RenderEngine
}

func (h *handlerImpl) ComponentExecutor(ctx context.Context, req *connect.Request[componentsrendererv1.ComponentExecutorRequest]) (*connect.Response[componentsrendererv1.ComponentExecutorResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	generalParams, err := api.GeneralParamsFromConnectRequest(req)
	if err != nil {
		return nil, err
	}
	ctx = context.WithValue(ctx, dynpages.GeneralParamsRenderContextKey, generalParams)

	orgId := req.Msg.GetOrganizationId()

	vm, err := vm.NewVMRuntime(h.engine.GoSymbols)
	if err != nil {
		return nil, err
	}

	var componentCache sync.Map
	var resultCache sync.Map

	helpers := dynpages.HandlerHelpers{
		CurrentRuntime: func() dynpages.RuntimeMode {
			return dynpages.RuntimeUnknown
		},
		RenderComponent: func(componentKey string, meta map[string]any, conditional ...string) (any, error) {
			componentSources, err := h.engine.PreloadComponents(ctx, []string{componentKey}, &componentCache, vm, false)
			if err != nil {
				return nil, err
			}
			componentSource := componentSources[componentKey]
			ctx := context.WithValue(ctx, "__runtime__", vm)
			return h.engine.RenderComponentFromSource(ctx, vm, componentSource, meta)
		},
	}
	ctx = context.WithValue(ctx, dynpages.HandlerHelpersContextKey, &helpers)
	ctx = context.WithValue(ctx, dynpages.ComponentCollectionRepositoryContextKey, req.Msg.Collection)
	ctx = context.WithValue(ctx, "organization_id", req.Msg.OrganizationId)

	// var valid bool
	var componentsToRender []engine.RenderComponentRequest
	for _, item := range req.Msg.GetBatch() {
		meta := item.GetMeta().AsMap()
		componentKey := item.GetComponent()
		if v, ok := strings.CutPrefix(componentKey, catalogs.CustomComponentsKeyPrefix); ok {
			// if !valid {
			// 		if err := iam.CheckAction(generalParams, orgId, modules.ModuleKeys.Flows, actions.Flows.View, actions.Flows.RenderPages); err != nil {
			// 			return nil, err
			// 		} else {
			// 			valid = true
			// 	}
			// }
			componentKey = "custom"
			meta = map[string]any{
				"organizationId": orgId,
				"key":            v,
				"data":           meta,
			}
		}
		componentsToRender = append(componentsToRender, engine.RenderComponentRequest{
			ID: item.Id,
			PageComponent: dynpages.PageComponent{
				Component: componentKey,
				Meta:      meta,
			},
		})
	}

	componentsResults, err := engine.LocalComponentExecutor(ctx, componentsToRender, engine.ComponentExecutorOptions{
		Engine:             h.engine,
		Runtime:            vm,
		ComponentsCache:    &componentCache,
		ResultCache:        &resultCache,
		RefreshGlobalCache: true,
	})
	if err != nil {
		return nil, err
	}
	var responseBatch []*componentsrendererv1.RenderedComponent
	for id, result := range componentsResults {
		resultMap, err := dynpages.ToMap(result)
		if err != nil {
			return nil, err
		}
		serialized, err := structpb.NewStruct(resultMap)
		if err != nil {
			return nil, err
		}
		responseBatch = append(responseBatch, &componentsrendererv1.RenderedComponent{
			Id:   id,
			Data: serialized,
		})
	}

	response := &componentsrendererv1.ComponentExecutorResponse{
		Batch: responseBatch,
	}

	return connect.NewResponse(response), nil
}
