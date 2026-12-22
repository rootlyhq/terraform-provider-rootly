# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Essential Commands

### Build and Development
- `make build` - Complete build process: generates code from OpenAPI schema, compiles provider, and regenerates docs
- `make generate` - Downloads Rootly OpenAPI schema and auto-generates client code and provider resources
- `make docs` - Regenerates Terraform documentation from provider schemas
- `make test` - Run unit tests
- `make testacc` - Run acceptance tests (requires `TF_ACC=1` environment variable)
- `go build -o terraform-provider-rootly` - Quick local build without code generation

### Local Testing Setup
```bash
# Build and install locally for testing
make build
mkdir -p ~/.terraform.d/plugins/terraform.local/local/rootly/1.0.0/darwin_arm64/
cp terraform-provider-rootly ~/.terraform.d/plugins/terraform.local/local/rootly/1.0.0/darwin_arm64/terraform-provider-rootly_v1.0.0
```

Configure `~/.terraform.rc` for local testing:
```
provider_installation {
  filesystem_mirror {
    path    = "~/.terraform.d/plugins"
  }
  direct {
    exclude = ["terraform.local/*/*"]
  }
}
```

## Architecture Overview

### Code Generation System
This provider is heavily auto-generated from Rootly's OpenAPI schema:

1. **Schema Download**: `make generate` fetches the latest OpenAPI spec from Rootly's S3 bucket
2. **Schema Processing**: `tools/clean-swagger.js` cleans the schema, `tools/generate.js` orchestrates generation
3. **Client Generation**: Uses `oapi-codegen` to generate Go client code in `schema/` directory
4. **Provider Generation**: Auto-generates data sources and resources in `provider/` directory
5. **Documentation**: Auto-generates Terraform docs in `docs/` directory

### Key Generation Templates
- `tools/generate-provider-tpl.js` - Main provider configuration
- `tools/generate-resource-tpl.js` - Terraform resource implementations
- `tools/generate-data-source-tpl.js` - Terraform data source implementations
- `tools/generate-client-tpl.js` - Client method implementations
- `tools/generate-workflow-tpl.js` - Workflow-specific resources
- `tools/generate-tasks.js` - Workflow task resources

### Resource Exclusion
Resources can be excluded from generation by adding them to the `excluded` object in `tools/generate.js`. This is useful for resources that need manual implementation or aren't ready for Terraform.

### File Structure Patterns
- **Client Layer**: `client/*.go` - HTTP client implementations for each API resource
- **Provider Layer**: `provider/resource_*.go` and `provider/data_source_*.go` - Terraform resource/data source implementations
- **Schema Layer**: `schema/*.gen.go` - Auto-generated Go structs from OpenAPI schema
- **Tests**: `provider/*_test.go` - Acceptance tests for resources

### Authentication & Configuration
Provider supports:
- `api_host` - Defaults to `https://api.rootly.com`, configurable via `ROOTLY_API_URL`
- `api_token` - Required, configurable via `ROOTLY_API_TOKEN`

### Workflow Tasks Architecture
Workflow tasks are special resources with dynamic generation based on OpenAPI schema task definitions. They follow a pattern of `workflow_task_<action>_<integration>` and are automatically generated from the API schema.

### Terraform Schema Flags
The provider uses custom OpenAPI schema annotations to control Terraform resource generation behavior. These flags are processed in the JavaScript template files during code generation:

- **`tf_diff_suppress_func`** - A custom diff suppressor function. Diff functions should be implemented in the `github.com/rootlyhq/terraform-provider-rootly/v5/internal/diffsuppressfunc` package.
- **`tf_skip_diff`** - Prevents Terraform from detecting differences on a field. Adds a `DiffSuppressFunc` that suppresses diffs when an old value exists. Used for sensitive fields like secrets or computed status fields. Deprecated. Use `tf_diff_suppress_func` instead with `diffsuppressfunc.Skip`.
- **`tf_sensitive`** - Ensures that the attribute's value does not get displayed in logs or regular output.
- **`tf_force_new`** - Indicates that any change in this field requires the resource to be destroyed and recreated.
- **`tf_write_only`** - Used for arguments that handle secret values that do not need to be persisted in Terraform plan or state, such as passwords, API keys, etc. Write-only argument values are not sent to Terraform and do not persist in the Terraform plan or state artifact.
- **`tf_computed`** - Controls whether a field is computed by Terraform (`true`) or must be explicitly set (`false`). Affects JSON serialization and whether the field gets the `omitempty` tag.
- **`tf_include_unchanged`** - Forces a field to be included in update operations even if it hasn't changed. Bypasses the normal `d.HasChange()` check. Used for fields the API requires in every update request.
- **`tf_use_default`** - Workflow task params only. Emits a boolean property's OpenAPI `default` as its Terraform `Default`. Task params are sent as a whole map, so without it an unset boolean is sent as `false`. Set in `tools/clean-swagger.js` for fields whose API default is `true`.
- **`tf_create_response_only`** - For attributes the API returns only in the create response (e.g. an API key token, shown once). The value is stored in state right after create and is never set by Read, so it stays empty after import. Combine with `tf_computed: true` and `tf_sensitive: true`.

These flags are added to OpenAPI schema properties and processed by `tools/generate-resource-tpl.js` to customize Terraform field behavior.

## Development Workflow

1. **Adding New Resources**: Most resources are auto-generated. Add exclusions in `tools/generate.js` only if manual implementation is needed.
2. **Schema Updates**: Run `make generate` to pull latest OpenAPI schema and regenerate all code.
3. **Documentation Updates**: Run `make docs` after any provider schema changes.
4. **Testing**: Always run `make testacc` before submitting changes. Tests require valid Rootly API credentials.
5. **Local Testing**: Use the local installation process above to test provider changes against real Terraform configurations.

## Version Management

The project uses semantic versioning with git tags and GoReleaser:

### Version Commands
```bash
make version-show      # Show current and next versions
make version-patch     # Bump patch version (1.2.3 → 1.2.4)
make version-minor     # Bump minor version (1.2.3 → 1.3.0)  
make version-major     # Bump major version (1.2.3 → 2.0.0)
make release-patch     # Bump patch + create release
make release-minor     # Bump minor + create release
make release-major     # Bump major + create release
```

### Version Flow
1. **Version Bumping**: `make version-*` commands create and push git tags
2. **Release Building**: GoReleaser detects new tags and builds releases
3. **Version Injection**: GoReleaser sets the version in `meta/version.go` during build
4. **UserAgent**: The provider dynamically uses the version for HTTP UserAgent headers

The version flows through: `git tag` → `GoReleaser` → `meta.GetVersion()` → `provider.New()` → `RootlyUserAgent()` → `client.UserAgent`

## Acceptance Test Naming

**All acceptance tests MUST use randomized resource names** via `acctest.RandomWithPrefix("tf-...")` or `acctest.RandString()`. Never use hardcoded names like `name = "test"` in test HCL configs — concurrent CI runs share the same API and hardcoded names cause `422 Name has already been taken` failures.

Use `resource.ParallelTest` for tests that are safe to run concurrently (randomized names, no shared singleton), `resource.Test` otherwise. Both require `TF_ACC=1`. Reserve `resource.UnitTest` for tests backed by an `httptest` mock server, never the live API; never also call `t.Parallel()` alongside `ParallelTest`.

Name resource tests `TestAccResource<Name>_<scenario>` and data source tests `TestAccDataSource<Name>_<scenario>`, where the lowerCamelCase scenario says what the test covers, e.g. `TestAccResourceRetrospectiveProcess_noMatchingCriteria`, `TestAccResourceTeam_syncMembersWithSlackAliases`, `TestAccDataSourceSLA_bySlug`. Use plain `TestAccResource<Name>` or `TestAccDataSource<Name>` only for the basic test.

### Where to put tests

- If the resource or data source already has a test file in `provider/`, add to that file (it uses `terraform-plugin-sdk/v2/helper/resource`).
- Otherwise write the test in `internal/provider/` using `terraform-plugin-testing` and `ProtoV6ProviderFactories: testAccProtoV6ProviderFactories`. That factory muxes the SDKv2 provider in, so it works for SDKv2 resources too, and it gives access to newer features such as `statecheck` and `ImportStateKind: resource.ImportBlockWithID`.
- Never import both `terraform-plugin-sdk/v2/helper/resource` and `terraform-plugin-testing/helper/resource` in the same package: both register the `-sweep` flag and the test binary panics.
- Unit tests in `internal/provider/` reach an SDKv2 resource's schema through `sdkv2_provider.New(meta.GetVersion())().ResourcesMap["rootly_foo"]`.

Pattern to follow (`internal/provider/`):
```go
func TestAccResourceFoo(t *testing.T) {
    rName := acctest.RandomWithPrefix("tf-foo")
    resource.ParallelTest(t, resource.TestCase{
        PreCheck:                 func() { testAccPreCheck(t) },
        ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
        Steps: []resource.TestStep{{
            Config: testAccResourceFooConfig(rName),
        }},
    })
}

func testAccResourceFooConfig(name string) string {
    return fmt.Sprintf(`resource "rootly_foo" "test" { name = "%s" }`, name)
}
```

- Use `const` HCL strings only for data sources that read by slug/email (no create)
- Keep name prefixes starting with `tf-` (sweeper targets this prefix)
- Watch for API field constraints: some fields have max length (e.g. sub_status: 20 chars) or character restrictions (e.g. secret: alphanumeric + underscore only)

## Important Notes

- **Generated Files**: Files marked with "DO NOT MODIFY" headers are auto-generated. Changes should be made to templates in `tools/` directory.
- **Schema Configuration**: `schema/oapi-config.yml` controls OpenAPI code generation, including schema exclusions.
- **Release Process**: New releases are triggered by Git tags and automatically published to Terraform Registry.
- **Node.js Dependency**: Code generation requires Node.js for JavaScript-based template processing.
- **Version Management**: Use `make version-*` commands instead of manually creating git tags.