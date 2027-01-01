// Copyright SnapSoft 2027
// SPDX-License-Identifier: MIT

package ctxmodel

type ContextProviderConfigModel struct {
	MapperFunctions         *[]ContextMapperFunctionModel
	Vars                    map[string]string
	IdCasing                string
	IdPrefix                string
	IncludeResourceTypeInId bool
}
