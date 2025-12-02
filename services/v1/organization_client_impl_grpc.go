package servicesv1

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/api"
	organizationsv1 "bitbucket.org/bakingthecookie/sdui-organizations-api-go/proto/generated/services/organizations/v1"
	organizationsv1client "bitbucket.org/bakingthecookie/sdui-organizations-api-go/proto/generated/services/organizations/v1/client"
)

type grpcOrganizationAIConfigClient struct {
}

func NewGrpcOrganizationAIConfigClient() OrganizationAIConfigClient {
	return &grpcOrganizationAIConfigClient{}
}

func (g *grpcOrganizationAIConfigClient) GetAIConfig(ctx context.Context, generalParams api.GeneralParams, organizationID string, configID string) (OrganizationAIConfig, error) {
	resp, err := organizationsv1client.GetAiConfigForExecute(ctx, generalParams, &organizationsv1.GetAiConfigForExecutionRequest{
		OrganizationId: organizationID,
		AiConfigId:     configID,
	})
	if err != nil {
		return OrganizationAIConfig{}, err
	}
	var models []Model
	for _, model := range resp.GetModels() {
		models = append(models, Model{
			ID:   model.GetId(),
			Name: model.GetName(),
		})
	}
	return OrganizationAIConfig{
		ID:             resp.GetOrganizationAiConfigurationsKey(),
		OrganizationID: resp.GetOrganizationId(),
		Name:           resp.Name,
		Models:         models,
		Type:           resp.GetType(),
		ApiKey:         resp.GetApiKey(),
		IsActive:       resp.GetIsActive(),
	}, nil
}
