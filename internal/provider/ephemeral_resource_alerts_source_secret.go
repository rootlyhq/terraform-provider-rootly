package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
)

var _ ephemeral.EphemeralResource = &AlertsSourceSecretEphemeralResource{}
var _ ephemeral.EphemeralResourceWithConfigure = &AlertsSourceSecretEphemeralResource{}

func NewAlertsSourceSecretEphemeralResource() ephemeral.EphemeralResource {
	return &AlertsSourceSecretEphemeralResource{}
}

type AlertsSourceSecretEphemeralResource struct {
	legacyClient *client.Client
}

type AlertsSourceSecretEphemeralResourceModel struct {
	Id     types.String `tfsdk:"id"`
	Secret types.String `tfsdk:"secret"`
}

func (r *AlertsSourceSecretEphemeralResource) Metadata(ctx context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_alerts_source_secret"
}

func (r *AlertsSourceSecretEphemeralResource) Schema(ctx context.Context, req ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads the secret of an alert source without storing it in Terraform state or plan.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The ID of the alert source.",
				Required:            true,
			},
			"secret": schema.StringAttribute{
				MarkdownDescription: "The secret used to authenticate non-email alert sources.",
				Computed:            true,
				Sensitive:           true,
			},
		},
	}
}

func (r *AlertsSourceSecretEphemeralResource) Configure(ctx context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	providerData, ok := req.ProviderData.(*RootlyProviderData)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Ephemeral Resource Configure Type",
			fmt.Sprintf("Expected *RootlyProviderData, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.legacyClient = providerData.LegacyClient
}

func (r *AlertsSourceSecretEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var data AlertsSourceSecretEphemeralResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item, err := r.legacyClient.GetAlertsSource(data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read alert source", err.Error())
		return
	}

	data.Secret = types.StringValue(item.Secret)
	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
