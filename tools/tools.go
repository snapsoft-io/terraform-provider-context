// Copyright SnapSoft 2027
// SPDX-License-Identifier: MIT

//go:build generate

package tools

import (
	_ "github.com/hashicorp/copywrite"
	_ "github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs"
)

// Format Terraform code for use in documentation.
// If you do not have Terraform installed, you can remove the formatting command, but it is suggested
// to ensure the documentation is formatted properly.
//go:generate tofu fmt -recursive ../examples/

// Generate documentation.
// The Terraform version is pinned, otherwise tfplugindocs uses any terraform on PATH or downloads the latest one.
//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-dir .. -provider-name context --tf-version 1.17.3
