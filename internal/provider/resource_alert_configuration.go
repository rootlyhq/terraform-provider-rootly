package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	supertypes "github.com/orange-cloudavenue/terraform-plugin-framework-supertypes"
	"github.com/rootlyhq/jsonapi"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/apiclient"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/diagutils"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/fwtypes"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/jsonapitypes"
)

var _ resource.Resource = &AlertConfigurationResource{}
var _ resource.ResourceWithImportState = &AlertConfigurationResource{}
var _ resource.ResourceWithModifyPlan = &AlertConfigurationResource{}

func NewAlertConfigurationResource() resource.Resource {
	return &AlertConfigurationResource{}
}

type AlertConfigurationResource struct {
	baseResource
}

func (r *AlertConfigurationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_alert_configuration"
}

func alertConfigurationContactTypesAttribute(ctx context.Context, desc string) schema.ListAttribute {
	return schema.ListAttribute{
		MarkdownDescription: desc + " Possible values: `email`, `sms`, `call`, `device`. At least one value is required.",
		CustomType:          supertypes.NewListTypeOf[string](ctx),
		Optional:            true,
		Computed:            true,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
			listvalidator.ValueStringsAre(stringvalidator.OneOf("email", "sms", "call", "device")),
		},
		PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
	}
}

func (r *AlertConfigurationResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the organization's alert configuration. There is one per organization: creating this resource adopts the existing record, and destroying it only removes it from Terraform state without resetting anything in Rootly.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The ID of the alert configuration.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"default_user_notification_settings": schema.SingleNestedAttribute{
				MarkdownDescription: "Channel defaults for new users, per urgency level. Omitted levels keep the built-in defaults; existing users are never changed. Only available to organizations with organization-wide default notification settings enabled; for other organizations, requests that set this attribute are rejected with 403. Contact support if you need it enabled.",
				CustomType:          supertypes.NewSingleNestedObjectTypeOf[AlertConfigurationResourceDefaultUserNotificationSettingsModel](ctx),
				Optional:            true,
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"audible_contact_types": alertConfigurationContactTypesAttribute(ctx, "Channels enabled on a newly created user's audible notification rule. At least one channel is required."),
					"quiet_contact_types":   alertConfigurationContactTypesAttribute(ctx, "Channels enabled on a newly created user's quiet notification rule. At least one channel is required."),
				},
			},
			"alert_acknowledgment": schema.SingleNestedAttribute{
				MarkdownDescription: "Re-trigger behaviour for acknowledged alerts. Replaces the stored object as a whole.",
				CustomType:          supertypes.NewSingleNestedObjectTypeOf[AlertConfigurationResourceAlertAcknowledgmentModel](ctx),
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
				Attributes: map[string]schema.Attribute{
					"timeout_enabled": schema.BoolAttribute{
						MarkdownDescription: "Re-trigger an acknowledged alert after the timeout.",
						Optional:            true,
						Computed:            true,
						PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
					},
					"timeout_minutes": schema.Int64Attribute{
						MarkdownDescription: "Minutes before an acknowledged alert re-triggers. Possible values: `10`, `20`, `30`, `40`, `50`, `60`, `90`, `120`, `180`, `240`, `300`, `360`, `720`, `1440`.",
						Optional:            true,
						Computed:            true,
						Validators:          []validator.Int64{int64validator.OneOf(10, 20, 30, 40, 50, 60, 90, 120, 180, 240, 300, 360, 720, 1440)},
						PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
					},
					"retrigger_manual_alerts": schema.BoolAttribute{
						MarkdownDescription: "Whether alerts created from a manual page also re-trigger. Changing it is rejected with 422 until the manual page re-trigger opt-out is enabled for the team.",
						Optional:            true,
						Computed:            true,
						PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
					},
				},
			},
			"manual_paging_form_settings": schema.ListAttribute{
				MarkdownDescription: "Stored entity types for the manual paging form, as configured; at least one is required. The form itself may hide a type the team cannot use yet, such as functionality. Possible values: `escalation_policy`, `functionality`, `service`, `team`, `user`.",
				CustomType:          supertypes.NewListTypeOf[string](ctx),
				Optional:            true,
				Computed:            true,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.ValueStringsAre(stringvalidator.OneOf("escalation_policy", "functionality", "service", "team", "user")),
				},
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"manual_paging_urgency_ids": schema.ListAttribute{
				MarkdownDescription: "Alert urgency ids allowed when manually paging. Empty means all; deleted urgencies are left out. Only available to organizations with the manual paging urgency allowlist enabled; for other organizations, requests that set this attribute are rejected with 403. Contact support if you need it enabled.",
				CustomType:          supertypes.NewListTypeOf[string](ctx),
				Optional:            true,
				Computed:            true,
			},
		},
	}
}

// ModifyPlan keeps the plan clean for feature-gated attributes. When the feature is not enabled the API omits them, so they
// stay null in state; UseStateForUnknown does not carry a null forward, which would leave them "known after
// apply" on every plan.
func (r *AlertConfigurationResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var plan, state AlertConfigurationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only preserve null when the user left the attribute out; an unknown config value is a real (pending) value.
	var configSettings, configUrgencyIds attr.Value
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("default_user_notification_settings"), &configSettings)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("manual_paging_urgency_ids"), &configUrgencyIds)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.DefaultUserNotificationSettings.IsUnknown() && state.DefaultUserNotificationSettings.IsNull() && configSettings.IsNull() {
		plan.DefaultUserNotificationSettings = supertypes.NewSingleNestedObjectValueOfNull[AlertConfigurationResourceDefaultUserNotificationSettingsModel](ctx)
	}
	if plan.ManualPagingUrgencyIds.IsUnknown() && state.ManualPagingUrgencyIds.IsNull() && configUrgencyIds.IsNull() {
		plan.ManualPagingUrgencyIds = supertypes.NewListValueOfNull[string](ctx)
	}
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *AlertConfigurationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data AlertConfigurationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.apply(ctx, &data, &resp.Diagnostics, &resp.State, "Unable to create alert configuration")
}

func (r *AlertConfigurationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data AlertConfigurationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item, err := r.client.GetAlertConfiguration(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read alert configuration", err.Error())
		return
	}

	resp.Diagnostics.Append(data.FromApi(ctx, *item)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *AlertConfigurationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data AlertConfigurationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.apply(ctx, &data, &resp.Diagnostics, &resp.State, "Unable to update alert configuration")
}

// apply PUTs the known planned values and stores the API's response. Unknown (unset, computed) attributes are
// left out of the body.
func (r *AlertConfigurationResource) apply(ctx context.Context, data *AlertConfigurationResourceModel, diags *diag.Diagnostics, state interface {
	Set(context.Context, interface{}) diag.Diagnostics
}, errSummary string) {
	body, d := data.ToApi(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return
	}

	item, err := r.client.UpdateAlertConfiguration(ctx, *body)
	if err != nil {
		diags.AddError(errSummary, err.Error())
		return
	}

	diags.Append(data.FromApi(ctx, *item)...)
	if diags.HasError() {
		return
	}
	diags.Append(state.Set(ctx, data)...)
}

func (r *AlertConfigurationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Intentionally empty: the org's settings are left untouched, only the state entry is removed.
}

// ImportState does not use the import ID: an organization has exactly one alert configuration, so Read fetches it
// without an ID and overwrites this placeholder with the real one. The framework requires some state to be set.
func (r *AlertConfigurationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

type AlertConfigurationResourceModel struct {
	ID                              types.String                                                                                         `tfsdk:"id"`
	DefaultUserNotificationSettings supertypes.SingleNestedObjectValueOf[AlertConfigurationResourceDefaultUserNotificationSettingsModel] `tfsdk:"default_user_notification_settings"`
	AlertAcknowledgment             supertypes.SingleNestedObjectValueOf[AlertConfigurationResourceAlertAcknowledgmentModel]             `tfsdk:"alert_acknowledgment"`
	ManualPagingFormSettings        supertypes.ListValueOf[string]                                                                       `tfsdk:"manual_paging_form_settings"`
	ManualPagingUrgencyIds          supertypes.ListValueOf[string]                                                                       `tfsdk:"manual_paging_urgency_ids"`
}

type AlertConfigurationResourceDefaultUserNotificationSettingsModel struct {
	AudibleContactTypes supertypes.ListValueOf[string] `tfsdk:"audible_contact_types"`
	QuietContactTypes   supertypes.ListValueOf[string] `tfsdk:"quiet_contact_types"`
}

type AlertConfigurationResourceAlertAcknowledgmentModel struct {
	TimeoutEnabled        types.Bool  `tfsdk:"timeout_enabled"`
	TimeoutMinutes        types.Int64 `tfsdk:"timeout_minutes"`
	RetriggerManualAlerts types.Bool  `tfsdk:"retrigger_manual_alerts"`
}

func (m *AlertConfigurationResourceModel) FromApi(ctx context.Context, data apiclient.AlertConfiguration) (diags diag.Diagnostics) {
	m.ID = types.StringValue(data.ID)

	m.DefaultUserNotificationSettings = diagutils.MergeDiagnostics(jsonapitypes.ConvertToSingleModel(ctx, data.DefaultUserNotificationSettings, func(ctx context.Context, m *AlertConfigurationResourceDefaultUserNotificationSettingsModel, v apiclient.DefaultUserNotificationSettings) (diags diag.Diagnostics) {
		m.AudibleContactTypes = jsonapitypes.NullableListValueOfSlice(ctx, v.AudibleContactTypes)
		m.QuietContactTypes = jsonapitypes.NullableListValueOfSlice(ctx, v.QuietContactTypes)
		return
	}))(&diags)

	m.AlertAcknowledgment = diagutils.MergeDiagnostics(jsonapitypes.ConvertToSingleModel(ctx, data.AlertAcknowledgment, func(ctx context.Context, m *AlertConfigurationResourceAlertAcknowledgmentModel, v apiclient.AlertAcknowledgment) (diags diag.Diagnostics) {
		m.TimeoutEnabled = jsonapitypes.NullableBoolValue(v.TimeoutEnabled)
		m.TimeoutMinutes = jsonapitypes.NullableInt64Value(v.TimeoutMinutes)
		m.RetriggerManualAlerts = jsonapitypes.NullableBoolValue(v.RetriggerManualAlerts)
		return
	}))(&diags)

	m.ManualPagingFormSettings = jsonapitypes.NullableListValueOfSlice(ctx, data.ManualPagingFormSettings)
	m.ManualPagingUrgencyIds = jsonapitypes.NullableListValueOfSlice(ctx, data.ManualPagingUrgencyIds)

	return
}

// ToApi only sets attributes that are known and non-null. Unset attributes must stay unspecified, not null, or
// the API rejects the request in orgs where the feature is not enabled.
func (m *AlertConfigurationResourceModel) ToApi(ctx context.Context) (*apiclient.AlertConfiguration, diag.Diagnostics) {
	var data apiclient.AlertConfiguration
	var diags diag.Diagnostics

	list := func(v supertypes.ListValueOf[string]) (out jsonapi.NullableAttr[[]string]) {
		if fwtypes.IsKnown(v) {
			out = diagutils.MergeDiagnostics(jsonapitypes.NewNullableFromListOf(ctx, v))(&diags)
			// A nil slice marshals as null; an empty list must be sent as [] (e.g. "allow all urgencies").
			if s, err := out.Get(); err == nil && s == nil {
				out.Set([]string{})
			}
		}
		return
	}

	if fwtypes.IsKnown(m.DefaultUserNotificationSettings) {
		v, d := m.DefaultUserNotificationSettings.Get(ctx)
		diags.Append(d...)
		if v != nil {
			data.DefaultUserNotificationSettings.Set(apiclient.DefaultUserNotificationSettings{
				AudibleContactTypes: list(v.AudibleContactTypes),
				QuietContactTypes:   list(v.QuietContactTypes),
			})
		}
	}

	if fwtypes.IsKnown(m.AlertAcknowledgment) {
		v, d := m.AlertAcknowledgment.Get(ctx)
		diags.Append(d...)
		if v != nil {
			a := apiclient.AlertAcknowledgment{}
			if fwtypes.IsKnown(v.TimeoutEnabled) {
				a.TimeoutEnabled = jsonapitypes.NewNullableFromBool(v.TimeoutEnabled)
			}
			if fwtypes.IsKnown(v.TimeoutMinutes) {
				a.TimeoutMinutes = jsonapitypes.NewNullableFromInt64(v.TimeoutMinutes)
			}
			if fwtypes.IsKnown(v.RetriggerManualAlerts) {
				a.RetriggerManualAlerts = jsonapitypes.NewNullableFromBool(v.RetriggerManualAlerts)
			}
			data.AlertAcknowledgment.Set(a)
		}
	}

	data.ManualPagingFormSettings = list(m.ManualPagingFormSettings)
	data.ManualPagingUrgencyIds = list(m.ManualPagingUrgencyIds)

	return &data, diags
}
