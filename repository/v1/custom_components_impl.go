package repositoryv1

import (
	"database/sql"
	"encoding/json" // Para manejar JSONB

	dbpq "bitbucket.org/bakingthecookie/sdui-core-go/pkg/db/postgres" // Asegúrate que la ruta sea correcta
	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	// "github.com/lib/pq" // Descomentar si se necesitan errores específicos de pq
)

type SQLCustomComponentsRepository struct {
	db *sqlx.DB
}

func NewSQLCustomComponentsRepository(db *sqlx.DB) CustomComponentsRepository {
	return &SQLCustomComponentsRepository{
		db: db,
	}
}

// CreateCustomComponent
func (r *SQLCustomComponentsRepository) CreateCustomComponent(orgId string, data CreateCustomComponentData) (*CustomComponent, error) {
	inputDataJSON, err := json.Marshal(data.InputData)
	if err != nil {
		return nil, err
	}
	templateDataJSON, err := json.Marshal(data.TemplateData)
	if err != nil {
		return nil, err
	}

	component := &CustomComponent{
		OrganizationID: orgId,
		ComponentKey:   data.ComponentKey,
		Name:           data.Name,
		Description:    data.Description,
		Active:         true,
		InputData:      data.InputData,
		TemplateData:   data.TemplateData,
	}

	insertMap := map[string]any{
		"organization_id": orgId,
		"component_key":   data.ComponentKey,
		"name":            data.Name,
		"description":     data.Description,
		"active":          component.Active,
		"input_data":      inputDataJSON,
		"template_data":   templateDataJSON,
		"created_at":      sq.Expr("NOW()"),
		"updated_at":      sq.Expr("NOW()"),
	}

	query := dbpq.QueryBuilder().
		Insert("custom_components").
		SetMap(insertMap).
		Suffix("RETURNING created_at, updated_at")

	err = query.RunWith(r.db).QueryRow().Scan(&component.CreatedAt, &component.UpdatedAt)
	if err != nil {
		// Considerar manejo de errores de constraints UNIQUE (e.g., pq.ErrorCode("23505"))
		return nil, err
	}

	return component, nil
}

// GetCustomComponent
func (r *SQLCustomComponentsRepository) GetCustomComponent(orgId, componentKey string) (*CustomComponent, error) {
	component := &CustomComponent{}
	var inputDataRaw, templateDataRaw json.RawMessage

	query := dbpq.QueryBuilder().
		Select("organization_id", "component_key", "name", "description", "active", "input_data", "template_data", "created_at", "updated_at").
		From("custom_components").
		Where(sq.Eq{
			"organization_id": orgId,
			"component_key":   componentKey,
		})

	err := query.RunWith(r.db).QueryRow().Scan(
		&component.OrganizationID,
		&component.ComponentKey,
		&component.Name,
		&component.Description,
		&component.Active,
		&inputDataRaw,
		&templateDataRaw,
		&component.CreatedAt,
		&component.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Indica que no se encontró el componente
		}
		return nil, err
	}

	if err := json.Unmarshal(inputDataRaw, &component.InputData); err != nil {
		return nil, err // Error al deserializar InputData
	}
	if err := json.Unmarshal(templateDataRaw, &component.TemplateData); err != nil {
		return nil, err // Error al deserializar TemplateData
	}

	return component, nil
}

// ListCustomComponentsByOrganization
func (r *SQLCustomComponentsRepository) ListCustomComponentsByOrganization(orgId string) ([]CustomComponent, error) {
	query := dbpq.QueryBuilder().
		Select("organization_id", "component_key", "name", "description", "active", "input_data", "template_data", "created_at", "updated_at").
		From("custom_components").
		Where(sq.Eq{
			"organization_id": orgId,
		}).
		OrderBy("name ASC") // Opcional: ordenar para consistencia

	rows, err := query.RunWith(r.db).Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var components []CustomComponent
	for rows.Next() {
		var c CustomComponent
		var inputDataRaw, templateDataRaw json.RawMessage
		if err := rows.Scan(
			&c.OrganizationID,
			&c.ComponentKey,
			&c.Name,
			&c.Description,
			&c.Active,
			&inputDataRaw,
			&templateDataRaw,
			&c.CreatedAt,
			&c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(inputDataRaw, &c.InputData); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(templateDataRaw, &c.TemplateData); err != nil {
			return nil, err
		}
		components = append(components, c)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return components, nil
}

// UpdateCustomComponent
func (r *SQLCustomComponentsRepository) UpdateCustomComponent(orgId string, data UpdateCustomComponentData) (*CustomComponent, error) {
	setMap := map[string]any{
		"updated_at": sq.Expr("NOW()"),
	}

	if data.Name != nil {
		setMap["name"] = *data.Name
	}

	if data.Description != nil {
		setMap["description"] = *data.Description
	}

	if data.Active != nil {
		setMap["active"] = *data.Active
	}

	if data.InputData != nil {
		jsonData, err := json.Marshal(data.InputData)
		if err != nil {
			return nil, err
		}
		setMap["input_data"] = jsonData
	}

	if data.TemplateData != nil {
		jsonData, err := json.Marshal(data.TemplateData)
		if err != nil {
			return nil, err
		}
		setMap["template_data"] = jsonData
	}

	query := dbpq.QueryBuilder().
		Update("custom_components").
		SetMap(setMap).
		Where(sq.Eq{
			"organization_id": orgId,
			"component_key":   data.ComponentKey, // ComponentKey de UpdateCustomComponentData identifica el recurso
		}).
		Suffix("RETURNING organization_id, component_key, name, description, active, input_data, template_data, created_at, updated_at")

	component := &CustomComponent{}
	var inputDataRaw, templateDataRaw json.RawMessage

	if err := query.RunWith(r.db).QueryRow().Scan(
		&component.OrganizationID,
		&component.ComponentKey,
		&component.Name,
		&component.Description,
		&component.Active,
		&inputDataRaw,
		&templateDataRaw,
		&component.CreatedAt,
		&component.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // O un error específico de "no encontrado"
		}
		return nil, err
	}

	if err := json.Unmarshal(inputDataRaw, &component.InputData); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(templateDataRaw, &component.TemplateData); err != nil {
		return nil, err
	}

	return component, nil
}

// DeleteCustomComponent
func (r *SQLCustomComponentsRepository) DeleteCustomComponent(orgId, componentKey string) (bool, error) {
	query := dbpq.QueryBuilder().
		Delete("custom_components").
		Where(sq.Eq{
			"organization_id": orgId,
			"component_key":   componentKey,
		})

	res, err := query.RunWith(r.db).Exec()
	if err != nil {
		return false, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}
