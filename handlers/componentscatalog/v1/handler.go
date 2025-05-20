package componentscatalogv1handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"strings"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs/components"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/database"
	componentscatalogv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentscatalog/v1"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentscatalog/v1/componentscatalogv1connect"
	repositoryv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/repository/v1"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/api"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine/componentinput"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/modules"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/modules/actions"
	"bitbucket.org/bakingthecookie/sdui-iam-api-go/client"
	"buf.build/go/protovalidate"
	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/structpb"
)

var handler componentscatalogv1connect.ComponentsCatalogServiceHandler = &handlerImpl{}

type handlerImpl struct{}

func (h *handlerImpl) CreateCustomComponent(ctx context.Context, req *connect.Request[componentscatalogv1.CreateCustomComponentRequest]) (*connect.Response[componentscatalogv1.CreateCustomComponentResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	generalParams, err := api.GeneralParamsFromConnectRequest(req)
	if err != nil {
		return nil, err
	}
	orgId := req.Msg.GetOrganizationId()
	if err := iam.CheckAction(generalParams, orgId, modules.ModuleKeys.CustomComponents, actions.CustomComponents.Create); err != nil {
		return nil, err
	}
	repo := repositoryv1.NewSQLCustomComponentsRepository(database.Instance())
	inputSchemaJson, err := req.Msg.InputSchema.MarshalJSON()
	if err != nil {
		return nil, err
	}
	templateDataJson, err := req.Msg.TemplateData.MarshalJSON()
	if err != nil {
		return nil, err
	}
	data := repositoryv1.CreateCustomComponentData{
		ComponentKey: strings.TrimPrefix(req.Msg.ComponentKey, catalogs.CustomComponentsKeyPrefix),
		Name:         req.Msg.Name,
		Description:  req.Msg.Description,
	}
	if err := json.Unmarshal(inputSchemaJson, &data.InputData); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(templateDataJson, &data.TemplateData); err != nil {
		return nil, err
	}
	component, err := repo.CreateCustomComponent(orgId, data)
	if err != nil {
		return nil, api.UpdateResponseInfoErrorMessage(err, req.Header())
	}
	response := &componentscatalogv1.CreateCustomComponentResponse{
		Component: component.ToProtoMessage(false),
	}
	return connect.NewResponse(response), nil
}

func (h *handlerImpl) DeleteCustomComponent(ctx context.Context, req *connect.Request[componentscatalogv1.DeleteCustomComponentRequest]) (*connect.Response[componentscatalogv1.DeleteCustomComponentResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	generalParams, err := api.GeneralParamsFromConnectRequest(req)
	if err != nil {
		return nil, err
	}
	orgId := req.Msg.GetOrganizationId()
	if err := iam.CheckAction(generalParams, orgId, modules.ModuleKeys.CustomComponents, actions.CustomComponents.Delete); err != nil {
		return nil, err
	}
	repo := repositoryv1.NewSQLCustomComponentsRepository(database.Instance())
	key := strings.TrimPrefix(req.Msg.ComponentKey, catalogs.CustomComponentsKeyPrefix)
	component, err := repo.GetCustomComponent(orgId, key)
	if err != nil {
		return nil, api.UpdateResponseInfoErrorMessage(err, req.Header())
	}
	if component == nil {
		err := api.UpdateResponseInfoErrorMessage(fmt.Errorf(`component "%s" not found`, key), req.Header())
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	if _, err := repo.DeleteCustomComponent(orgId, key); err != nil {
		return nil, err
	}
	response := &componentscatalogv1.DeleteCustomComponentResponse{
		Component: component.ToProtoMessage(false),
	}
	return connect.NewResponse(response), nil
}

func (h *handlerImpl) GetComponent(ctx context.Context, req *connect.Request[componentscatalogv1.GetComponentRequest]) (*connect.Response[componentscatalogv1.GetComponentResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	generalParams, err := api.GeneralParamsFromConnectRequest(req)
	if err != nil {
		return nil, err
	}
	orgId := req.Msg.GetOrganizationId()
	if err := iam.CheckAction(generalParams, orgId, modules.ModuleKeys.Flows, actions.Flows.View, actions.Flows.RenderPages); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(req.Msg.ComponentKey, catalogs.CustomComponentsKeyPrefix) {
		components, _ := components.Repository.GetComponents(ctx, []string{req.Msg.ComponentKey})
		if v, ok := components[req.Msg.ComponentKey]; ok && v.Options.Editor.Visible {
			template, _ := structpb.NewStruct(v.Template)
			var input componentinput.ComponentInputSchema
			if v.InputSchema != nil {
				input = *v.InputSchema
			}
			inputMap, _ := dynpages.ToMap(input)
			inputSchema, _ := structpb.NewStruct(inputMap)
			name := v.Options.Editor.Name
			if name == "" {
				name = v.Key
			}
			component := &componentscatalogv1.Component{
				Active:         true,
				OrganizationId: orgId,
				ComponentKey:   v.Key,
				TemplateData:   template,
				InputSchema:    inputSchema,
				Name:           name,
			}
			response := &componentscatalogv1.GetComponentResponse{
				Component: component,
			}
			return connect.NewResponse(response), nil
		}
	}
	key := strings.TrimPrefix(req.Msg.ComponentKey, catalogs.CustomComponentsKeyPrefix)
	repo := repositoryv1.NewSQLCustomComponentsRepository(database.Instance())
	component, err := repo.GetCustomComponent(orgId, key)
	if err != nil {
		return nil, api.UpdateResponseInfoErrorMessage(err, req.Header())
	}
	if component == nil {
		err := api.UpdateResponseInfoErrorMessage(fmt.Errorf(`component "%s" not found`, key), req.Header())
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	response := &componentscatalogv1.GetComponentResponse{
		Component: component.ToProtoMessage(true),
	}
	return connect.NewResponse(response), nil
}

func (h *handlerImpl) GetComponentsList(ctx context.Context, req *connect.Request[componentscatalogv1.GetComponentsListRequest]) (*connect.Response[componentscatalogv1.GetComponentsListResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	generalParams, err := api.GeneralParamsFromConnectRequest(req)
	if err != nil {
		return nil, err
	}
	orgId := req.Msg.GetOrganizationId()
	if err := iam.CheckAction(generalParams, orgId, modules.ModuleKeys.Flows, actions.Flows.View, actions.Flows.RenderPages); err != nil {
		return nil, err
	}
	repo := repositoryv1.NewSQLCustomComponentsRepository(database.Instance())
	componentsRecords, err := repo.ListCustomComponentsByOrganization(orgId)
	if err != nil {
		return nil, api.UpdateResponseInfoErrorMessage(err, req.Header())
	}
	response := &componentscatalogv1.GetComponentsListResponse{}
	for _, component := range componentsRecords {
		if !component.Active {
			continue
		}
		response.Components = append(response.Components, component.ToSlimProtoMessage(true))
	}
	baseComponentsKeys, err := components.Repository.GetComponentKeys(ctx)
	if err != nil {
		return nil, err
	}
	log.Println(baseComponentsKeys)
	componentsMap, _ := components.Repository.GetComponents(ctx, baseComponentsKeys)
	for _, key := range baseComponentsKeys {
		if v, ok := componentsMap[key]; ok && v.Options.Editor.Visible {
			name := v.Options.Editor.Name
			if name == "" {
				name = v.Key
			}
			component := &componentscatalogv1.SlimComponent{
				Active:         true,
				OrganizationId: orgId,
				ComponentKey:   v.Key,
				Name:           name,
			}
			response.Components = append(response.Components, component)
		}
	}
	slices.SortFunc(response.Components, func(a, b *componentscatalogv1.SlimComponent) int {
		return strings.Compare(a.Name, b.Name)
	})
	return connect.NewResponse(response), nil
}

func (h *handlerImpl) GetCustomComponent(ctx context.Context, req *connect.Request[componentscatalogv1.GetCustomComponentRequest]) (*connect.Response[componentscatalogv1.GetCustomComponentResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	generalParams, err := api.GeneralParamsFromConnectRequest(req)
	if err != nil {
		return nil, err
	}
	orgId := req.Msg.GetOrganizationId()
	if err := iam.CheckAction(generalParams, orgId, modules.ModuleKeys.CustomComponents, actions.CustomComponents.View); err != nil {
		return nil, err
	}
	key := strings.TrimPrefix(req.Msg.ComponentKey, catalogs.CustomComponentsKeyPrefix)
	repo := repositoryv1.NewSQLCustomComponentsRepository(database.Instance())
	component, err := repo.GetCustomComponent(orgId, key)
	if err != nil {
		return nil, api.UpdateResponseInfoErrorMessage(err, req.Header())
	}
	if component == nil {
		err := api.UpdateResponseInfoErrorMessage(fmt.Errorf(`component "%s" not found`, key), req.Header())
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	response := &componentscatalogv1.GetCustomComponentResponse{
		Component: component.ToProtoMessage(false),
	}
	return connect.NewResponse(response), nil
}

func (h *handlerImpl) GetCustomComponentsList(ctx context.Context, req *connect.Request[componentscatalogv1.GetCustomComponentsListRequest]) (*connect.Response[componentscatalogv1.GetCustomComponentsListResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	generalParams, err := api.GeneralParamsFromConnectRequest(req)
	if err != nil {
		return nil, err
	}
	orgId := req.Msg.GetOrganizationId()
	if err := iam.CheckAction(generalParams, orgId, modules.ModuleKeys.CustomComponents, actions.CustomComponents.View); err != nil {
		return nil, err
	}
	repo := repositoryv1.NewSQLCustomComponentsRepository(database.Instance())
	componentsRecords, err := repo.ListCustomComponentsByOrganization(orgId)
	if err != nil {
		return nil, api.UpdateResponseInfoErrorMessage(err, req.Header())
	}
	var components []*componentscatalogv1.SlimComponent
	for _, component := range componentsRecords {
		components = append(components, component.ToSlimProtoMessage(false))
	}
	response := &componentscatalogv1.GetCustomComponentsListResponse{
		Components: components,
	}
	return connect.NewResponse(response), nil
}

func (h *handlerImpl) UpdateCustomComponent(ctx context.Context, req *connect.Request[componentscatalogv1.UpdateCustomComponentRequest]) (*connect.Response[componentscatalogv1.UpdateCustomComponentResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	generalParams, err := api.GeneralParamsFromConnectRequest(req)
	if err != nil {
		return nil, err
	}
	orgId := req.Msg.GetOrganizationId()
	if err := iam.CheckAction(generalParams, orgId, modules.ModuleKeys.CustomComponents, actions.CustomComponents.Update); err != nil {
		return nil, err
	}
	repo := repositoryv1.NewSQLCustomComponentsRepository(database.Instance())
	inputSchemaJson, err := req.Msg.InputSchema.MarshalJSON()
	if err != nil {
		return nil, err
	}
	templateDataJson, err := req.Msg.TemplateData.MarshalJSON()
	if err != nil {
		return nil, err
	}
	data := repositoryv1.UpdateCustomComponentData{
		ComponentKey: strings.TrimPrefix(req.Msg.ComponentKey, catalogs.CustomComponentsKeyPrefix),
		Name:         req.Msg.Name,
		Description:  req.Msg.Description,
		Active:       req.Msg.Active,
	}
	if err := json.Unmarshal(inputSchemaJson, &data.InputData); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(templateDataJson, &data.TemplateData); err != nil {
		return nil, err
	}
	component, err := repo.UpdateCustomComponent(orgId, data)
	if err != nil {
		return nil, api.UpdateResponseInfoErrorMessage(err, req.Header())
	}
	response := &componentscatalogv1.UpdateCustomComponentResponse{
		Component: component.ToProtoMessage(false),
	}
	return connect.NewResponse(response), nil
}
