// Copyright SnapSoft 2026
// SPDX-License-Identifier: MIT

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxmodel"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxschema"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxvalidator"
)

var _ provider.Provider = &contextProvider{}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &contextProvider{
			version: version,
		}
	}
}

type contextProvider struct {
	version string
}

type contextProviderSchema struct {
	Mappers                 *[]ctxschema.ContextMapperFunctionSchema `tfsdk:"mappers"`
	MappersFilePath         types.String                             `tfsdk:"mappers_file_path"`
	Vars                    types.Map                                `tfsdk:"vars"`
	IdCasing                types.String                             `tfsdk:"id_casing"`
	IdPrefix                types.String                             `tfsdk:"id_prefix"`
	IncludeResourceTypeInId types.Bool                               `tfsdk:"include_resource_type_in_id"`
}

func (p *contextProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "context"
	resp.Version = p.version
}

func (p *contextProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The context provider helps standardise resource naming and tagging across your Terraform configurations by building a composable context stack that propagates through modules and environments.",
		Attributes: map[string]schema.Attribute{
			"mappers": schema.ListNestedAttribute{
				MarkdownDescription: "Inline JQ-based mapper functions applied when `context_label` evaluates the stack. Mutually exclusive with `mappers_file_path`.",
				Optional:            true,
				Validators: []validator.List{
					ctxvalidator.JqSyntaxValidator(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							MarkdownDescription: mapperNameDescription,
							Required:            true,
						},
						"run_condition": schema.StringAttribute{
							MarkdownDescription: mapperRunConditionDescription,
							Optional:            true,
						},
						"function": schema.StringAttribute{
							MarkdownDescription: mapperFunctionDescription,
							Required:            true,
						},
					},
				},
			},
			"mappers_file_path": schema.StringAttribute{
				MarkdownDescription: "Path to a JSON file containing mapper function definitions. Mutually exclusive with `mappers`.",
				Optional:            true,
			},
			"vars": schema.MapAttribute{
				MarkdownDescription: "Provider-level variables available to all mappers. Namespace-level `vars` take precedence on key conflicts.",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"id_casing": schema.StringAttribute{
				MarkdownDescription: "Casing style applied to generated IDs. Accepted values: `kebab-case` (default), `snake_case`, `camelCase`, `PascalCase`. Can be overridden per `context_namespace` data source.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf(ctxvalidator.ValidIdCasingValues...),
				},
			},
			"id_prefix": schema.StringAttribute{
				MarkdownDescription: "Fixed string prepended to every generated ID. Can be overridden per `context_namespace` data source.",
				Optional:            true,
			},
			"include_resource_type_in_id": schema.BoolAttribute{
				MarkdownDescription: "When `true`, the `resource_type` value from `context_label` is appended to the generated ID. Can be overridden per `context_namespace` data source.",
				Optional:            true,
			},
		},
	}
}

func (p *contextProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config contextProviderSchema

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var mappers = make([]ctxmodel.ContextMapperFunctionModel, 0)
	if config.Mappers != nil {
		for _, mapper := range *config.Mappers {
			mappers = append(mappers, *mapper.ToModel())
		}
	} else if !config.MappersFilePath.IsNull() {
		mappersJson, err := ctxmodel.NewContextMapperFunctionModelListFromJson(config.MappersFilePath.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Failed to read the '%s' mappers JSON file", config.MappersFilePath.ValueString()), err.Error())
			return
		}

		mappers = *mappersJson
	}

	var vars = make(map[string]string)
	if !config.Vars.IsNull() {
		diag := config.Vars.ElementsAs(ctx, &vars, false)
		if diag.HasError() {
			resp.Diagnostics.AddError(fmt.Sprintf("conversion error: %v", diag.Errors()), "")
			return
		}
	}

	idCasing := "kebab-case"
	if !config.IdCasing.IsNull() {
		idCasing = config.IdCasing.ValueString()
	}

	idPrefix := ""
	if !config.IdPrefix.IsNull() {
		idPrefix = config.IdPrefix.ValueString()
	}

	includeResourceTypeInId := false
	if !config.IncludeResourceTypeInId.IsNull() {
		includeResourceTypeInId = config.IncludeResourceTypeInId.ValueBool()
	}

	resp.DataSourceData = &ctxmodel.ContextProviderConfigModel{
		MapperFunctions:         &mappers,
		Vars:                    vars,
		IdCasing:                idCasing,
		IdPrefix:                idPrefix,
		IncludeResourceTypeInId: includeResourceTypeInId,
	}
}

func (p *contextProvider) Resources(ctx context.Context) []func() resource.Resource {
	return nil
}

func (p *contextProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewNamespaceDataSource,
		NewLabelDataSource,
		NewVariableDataSource,
	}
}
