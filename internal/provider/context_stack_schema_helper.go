// Copyright SnapSoft 2027
// SPDX-License-Identifier: MIT

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxvalidator"
)

// Descriptions of the mapper attributes, shared by the provider and data source schemas.
const (
	mapperNameDescription         = "Human-readable name for the mapper, used in error messages."
	mapperRunConditionDescription = "JQ expression that receives `{context, stack, vars}` and must return a boolean. The mapper runs only when this evaluates to `true`."
	mapperFunctionDescription     = "JQ expression that receives `{context, stack, vars}` and must return a new `context` object."
)

// contextStackElementAttributes returns the shared schema attributes for context stack elements.
// Used consistently across all data sources that accept a context stack.
func contextStackElementAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{
			MarkdownDescription: "The name of this stack element.",
			Required:            true,
		},
		"type": schema.StringAttribute{
			MarkdownDescription: "The context type of this stack element. Must be `ns` (namespace) or `lb` (label).",
			Required:            true,
			Validators: []validator.String{
				ctxvalidator.ContextTypeValueValidator(),
			},
		},
		"vars": schema.MapAttribute{
			MarkdownDescription: "Variables attached to this stack element.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"mappers": schema.ListNestedAttribute{
			MarkdownDescription: "Mapper functions attached to this stack element.",
			Optional:            true,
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
		"id_casing": schema.StringAttribute{
			MarkdownDescription: "Casing style override for this stack element. One of: `kebab-case`, `snake_case`, `camelCase`, `PascalCase`.",
			Optional:            true,
			Validators: []validator.String{
				stringvalidator.OneOf(ctxvalidator.ValidIdCasingValues...),
			},
		},
		"id_prefix": schema.StringAttribute{
			MarkdownDescription: "ID prefix override for this stack element.",
			Optional:            true,
		},
		"include_resource_type_in_id": schema.BoolAttribute{
			MarkdownDescription: "Whether to include the resource type in the ID for this stack element.",
			Optional:            true,
		},
	}
}
