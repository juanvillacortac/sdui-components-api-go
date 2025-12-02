package componentscatalogv1handler

import (
	"context"
	"embed"
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs/components"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/database"
	componentscatalogv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentscatalog/v1"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentscatalog/v1/componentscatalogv1connect"
	repositoryv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/repository/v1"
	servicesv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/services/v1"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/api"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/config"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine/componentinput"
	ai "bitbucket.org/bakingthecookie/sdui-core-go/pkg/genai"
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
			if v.InputSchema != nil {
				inputSchemaMap, _ := dynpages.ToMap(v.InputSchema)
				exampleMetaMap := v.InputSchema.ToMeta(true)
				component.InputSchema, _ = structpb.NewStruct(inputSchemaMap)
				component.ExampleMeta, _ = structpb.NewStruct(exampleMetaMap)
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
	data := repositoryv1.UpdateCustomComponentData{
		ComponentKey: strings.TrimPrefix(req.Msg.ComponentKey, catalogs.CustomComponentsKeyPrefix),
		Name:         req.Msg.Name,
		Description:  req.Msg.Description,
		Active:       req.Msg.Active,
	}
	if req.Msg.InputSchema != nil {
		dataJson, err := req.Msg.InputSchema.MarshalJSON()
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(dataJson, &data.InputData); err != nil {
			return nil, err
		}
	}
	if req.Msg.TemplateData != nil {
		dataJson, err := req.Msg.TemplateData.MarshalJSON()
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(dataJson, &data.TemplateData); err != nil {
			return nil, err
		}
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

//go:embed prompts
var promptsFs embed.FS

func (h *handlerImpl) GenerateNativeCustomComponent(ctx context.Context, req *connect.Request[componentscatalogv1.GenerateNativeCustomComponentRequest]) (*connect.Response[componentscatalogv1.GenerateNativeCustomComponentResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	generalParams, err := api.GeneralParamsFromConnectRequest(req)
	if err != nil {
		return nil, err
	}
	orgId := req.Msg.GetOrganizationId()
	if err := iam.CheckAction(generalParams, orgId, modules.ModuleKeys.CustomComponents, actions.CustomComponents.Create, actions.CustomComponents.Update); err != nil {
		return nil, err
	}
	key := strings.TrimPrefix(req.Msg.GetComponentKey(), catalogs.CustomComponentsKeyPrefix)
	template := repositoryv1.CustomComponentTemplate{
		HTMLCode: req.Msg.GetTemplate().GetHtml(),
		CSSCode:  req.Msg.GetTemplate().GetCss(),
	}
	if key != "" {
		repo := repositoryv1.NewSQLCustomComponentsRepository(database.Instance())
		component, err := repo.GetCustomComponent(orgId, key)
		if err != nil {
			return nil, err
		}
		if component == nil {
			err := api.UpdateResponseInfoErrorMessage(fmt.Errorf(`component "%s" not found`, key), req.Header())
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		template = component.TemplateData
	}

	client, err := ai.NewGenAIClient(config.GetString("genai.models.components"))
	if err != nil {
		return nil, err
	}

	if template.CSSCode == "" {
		template.CSSCode = "N/A - No se proporcionó archivo CSS. El modelo debe basarse en las clases de Tailwind del HTML si existen."
	}

	lang := "inglés"
	if generalParams.Lang == "es" {
		lang = "español"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	prompt, err := promptsFs.ReadFile(fmt.Sprintf("prompts/export/%s.txt", req.Msg.GetTarget()))
	if err != nil {
		api.UpdateResponseInfoMessage("Unknown platform", req.Header())
		return nil, err
	}

	fullPrompt := strings.Replace(string(prompt), "{{USER_HTML}}", template.HTMLCode, 1)
	fullPrompt = strings.Replace(fullPrompt, "{{USER_CSS}}", template.CSSCode, 1)
	fullPrompt = strings.ReplaceAll(fullPrompt, "{{LANGUAGE}}", lang)

	rawGeneratedOutput, err := client.GenerateTextContent(ctx, fullPrompt)
	if err != nil {
		return nil, err
	}

	code, explanations := ai.ExtractTextContent(rawGeneratedOutput, "--- CODE START ---", "--- CODE END ---")

	explanations = strings.TrimSpace(regexp.MustCompile(`\n{3,}`).ReplaceAllString(explanations, "\n\n"))

	response := &componentscatalogv1.GenerateNativeCustomComponentResponse{
		Source:         code,
		Considerations: explanations,
	}
	return connect.NewResponse(response), nil
}

func (h *handlerImpl) SuggestCustomComponent(ctx context.Context, req *connect.Request[componentscatalogv1.SuggestCustomComponentRequest]) (*connect.Response[componentscatalogv1.SuggestCustomComponentResponse], error) {
	// Validate request
	if err := protovalidate.Validate(req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	generalParams, err := api.GeneralParamsFromConnectRequest(req)
	if err != nil {
		return nil, err
	}
	orgId := req.Msg.GetOrganizationId()
	if err := iam.CheckAction(generalParams, orgId, modules.ModuleKeys.CustomComponents, actions.CustomComponents.Create, actions.CustomComponents.Update); err != nil {
		return nil, err
	}

	service := servicesv1.NewGrpcOrganizationAIConfigClient()
	orgAiConfig, err := service.GetAIConfig(ctx, generalParams, orgId, req.Msg.GetOrganizationAiConfigurationsKey())
	if err != nil {
		return nil, err
	}
	if !orgAiConfig.IsActive {
		err = connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("the ia config %s is not active", orgAiConfig.ID))
		return nil, api.UpdateResponseInfoErrorMessage(err, req.Header())
	}
	if !orgAiConfig.SupportsModel(req.Msg.GetModelId()) {
		err = connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("the model %s is not configured in the ia config %s", req.Msg.GetModelId(), orgAiConfig.ID))
		return nil, api.UpdateResponseInfoErrorMessage(err, req.Header())
	}

	aiClientFactory := ai.NewAIClientFactory()
	aiClient, err := aiClientFactory.ClientFor(ai.AIProvider(orgAiConfig.Type))
	if err != nil {
		return nil, err
	}

	prompt, err := promptsFs.ReadFile("prompts/suggest_component.txt")
	if err != nil {
		return nil, err
	}

	fullPrompt := strings.Replace(string(prompt), "{{USER_REQUIREMENT}}", req.Msg.GetRequirement(), 1)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	rawGeneratedOutput, err := aiClient.GenerateTextContent(ctx, ai.AIGenerateTextContentInput{
		Prompt: fullPrompt,
		Model:  req.Msg.GetModelId(),
		ApiKey: orgAiConfig.ApiKey,
	})
	if err != nil {
		return nil, api.UpdateResponseInfoErrorMessage(err, req.Header())
	}

	htmlCode, tempOutput := ai.ExtractTextContent(rawGeneratedOutput, "--- HTML_COMPONENT_START ---", "--- HTML_COMPONENT_END ---")
	cssCode, tempOutput := ai.ExtractTextContent(tempOutput, "--- CUSTOM_CSS_START ---", "--- CUSTOM_CSS_END ---")
	metaCode, explanations := ai.ExtractTextContent(tempOutput, "--- MOCK_PAYLOAD_START ---", "--- MOCK_PAYLOAD_END ---")

	if strings.EqualFold(strings.TrimSpace(cssCode), "N/A") {
		cssCode = ""
	}

	explanations = strings.TrimSpace(regexp.MustCompile(`\n{3,}`).ReplaceAllString(explanations, "\n\n"))

	response := &componentscatalogv1.SuggestCustomComponentResponse{
		Html:           htmlCode,
		Css:            cssCode,
		Meta:           metaCode,
		Considerations: explanations,
	}
	return connect.NewResponse(response), nil
}
