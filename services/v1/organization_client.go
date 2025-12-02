package servicesv1

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/api"
)

type OrganizationAIConfigClient interface {
	GetAIConfig(ctx context.Context, generalParams api.GeneralParams, organizationID string, configID string) (OrganizationAIConfig, error)
}
