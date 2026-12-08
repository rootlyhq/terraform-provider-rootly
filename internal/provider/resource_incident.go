package provider

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	supertypes "github.com/orange-cloudavenue/terraform-plugin-framework-supertypes"
	"github.com/rootlyhq/jsonapi"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/apiclient"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/diagutils"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/jsonapitypes"
)

var _ resource.Resource = &IncidentResource{}
var _ resource.ResourceWithImportState = &IncidentResource{}

func NewIncidentResource() resource.Resource {
	return &IncidentResource{}
}

type IncidentResource struct {
	baseResource
}

func (r *IncidentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_incident"
}

func (r *IncidentResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an incident. Set `kind = \"scheduled\"` with `scheduled_for`, `scheduled_until` and `muted_service_ids` to model a maintenance window that mutes paging for the given services.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The ID of this resource.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"title": schema.StringAttribute{
				MarkdownDescription: "The title of the incident. Rootly autogenerates one if unset.",
				Optional:            true,
				Computed:            true,
			},
			"kind": schema.StringAttribute{
				MarkdownDescription: "The kind of the incident. Value must be one of `test`, `test_sub`, `example`, `example_sub`, `normal`, `normal_sub`, `backfilled`, `scheduled`, `scheduled_sub`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("test", "test_sub", "example", "example_sub", "normal", "normal_sub", "backfilled", "scheduled", "scheduled_sub"),
				},
			},
			"summary": schema.StringAttribute{
				MarkdownDescription: "The summary of the incident.",
				Optional:            true,
				Computed:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "The status of the incident. Value must be one of `in_triage`, `started`, `detected`, `acknowledged`, `mitigated`, `resolved`, `closed`, `cancelled`, `scheduled`, `in_progress`, `completed`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("in_triage", "started", "detected", "acknowledged", "mitigated", "resolved", "closed", "cancelled", "scheduled", "in_progress", "completed"),
				},
			},
			"private": schema.BoolAttribute{
				MarkdownDescription: "Whether the incident is private. Once an incident is private it cannot be made public again, so changing this from `true` to `false` is an error. Value must be one of true or false.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{incidentPrivateIsOneWay{}},
			},
			"public_title": schema.StringAttribute{
				MarkdownDescription: "The public title of the incident.",
				Optional:            true,
				Computed:            true,
			},
			"muted_service_ids": schema.SetAttribute{
				CustomType:          supertypes.NewSetTypeOf[string](ctx),
				ElementType:         types.StringType,
				MarkdownDescription: "The service IDs to mute alerts for during maintenance. Alerts for these services are still triggered and attached to the incident, but won't page responders.",
				Optional:            true,
				Computed:            true,
			},
			"labels": schema.MapAttribute{
				CustomType:          supertypes.NewMapTypeOf[string](ctx),
				ElementType:         types.StringType,
				MarkdownDescription: "Labels to attach to the incident.",
				Optional:            true,
				Computed:            true,
			},
			"scheduled_for": schema.StringAttribute{
				MarkdownDescription: "Date of when the maintenance begins, in RFC 3339 format.",
				Optional:            true,
				Computed:            true,
			},
			"scheduled_until": schema.StringAttribute{
				MarkdownDescription: "Date of when the maintenance ends, in RFC 3339 format.",
				Optional:            true,
				Computed:            true,
			},
			"started_at": schema.StringAttribute{
				MarkdownDescription: "Date of start, in RFC 3339 format.",
				Optional:            true,
				Computed:            true,
			},
		},
	}
}

func (r *IncidentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data IncidentResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item := diagutils.MergeDiagnostics(data.ToApi(ctx))(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.CreateIncident(ctx, *item)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create incident", err.Error())
		return
	}

	data.Id = types.StringValue(res.ID)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), res.ID)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item, err = r.client.GetIncident(ctx, data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read incident", err.Error())
		return
	}

	resp.Diagnostics.Append(data.FromApi(ctx, *item)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *IncidentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data IncidentResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item, err := r.client.GetIncident(ctx, data.Id.ValueString())
	if err != nil {
		if errors.Is(err, client.NotFoundError{}) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Unable to read incident", err.Error())
		return
	}

	resp.Diagnostics.Append(data.FromApi(ctx, *item)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *IncidentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data IncidentResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item := diagutils.MergeDiagnostics(data.ToApi(ctx))(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.UpdateIncident(ctx, *item); err != nil {
		resp.Diagnostics.AddError("Unable to update incident", err.Error())
		return
	}

	item, err := r.client.GetIncident(ctx, data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read incident", err.Error())
		return
	}

	resp.Diagnostics.Append(data.FromApi(ctx, *item)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *IncidentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data IncidentResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteIncident(ctx, data.Id.ValueString()); err != nil {
		if errors.Is(err, client.NotFoundError{}) {
			return
		}
		resp.Diagnostics.AddError("Unable to delete incident", err.Error())
	}
}

func (r *IncidentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// incidentPrivateIsOneWay rejects private = true -> false, which the API cannot undo.
type incidentPrivateIsOneWay struct{}

func (incidentPrivateIsOneWay) Description(context.Context) string {
	return "Rejects changing private from true to false."
}

func (m incidentPrivateIsOneWay) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (incidentPrivateIsOneWay) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	if req.StateValue.ValueBool() && !req.PlanValue.IsUnknown() && !req.PlanValue.ValueBool() {
		resp.Diagnostics.AddAttributeError(req.Path, "Private incident cannot be made public",
			"Once an incident is private it cannot be made public again. Set private = true, or remove the attribute from the configuration.")
	}
}

type IncidentResourceModel struct {
	Id              types.String                  `tfsdk:"id"`
	Title           types.String                  `tfsdk:"title"`
	Kind            types.String                  `tfsdk:"kind"`
	Summary         types.String                  `tfsdk:"summary"`
	Status          types.String                  `tfsdk:"status"`
	Private         types.Bool                    `tfsdk:"private"`
	PublicTitle     types.String                  `tfsdk:"public_title"`
	MutedServiceIds supertypes.SetValueOf[string] `tfsdk:"muted_service_ids"`
	Labels          supertypes.MapValueOf[string] `tfsdk:"labels"`
	ScheduledFor    types.String                  `tfsdk:"scheduled_for"`
	ScheduledUntil  types.String                  `tfsdk:"scheduled_until"`
	StartedAt       types.String                  `tfsdk:"started_at"`
}

func (m *IncidentResourceModel) FromApi(ctx context.Context, data apiclient.Incident) (diags diag.Diagnostics) {
	m.Id = types.StringValue(data.ID)
	m.Title = jsonapitypes.NullableStringValue(data.Title)
	m.Kind = jsonapitypes.NullableStringValue(data.Kind)
	m.Summary = jsonapitypes.NullableStringValue(data.Summary)
	m.Status = jsonapitypes.NullableStringValue(data.Status)
	m.Private = jsonapitypes.NullableBoolValue(data.Private)
	m.PublicTitle = jsonapitypes.NullableStringValue(data.PublicTitle)
	m.MutedServiceIds = jsonapitypes.NullableSetValueOfSlice(ctx, data.MutedServiceIds)
	if v, err := data.Labels.Get(); err == nil {
		labels := make(map[string]string, len(v))
		for k, x := range v {
			labels[k] = fmt.Sprint(x)
		}
		var d diag.Diagnostics
		m.Labels, d = supertypes.NewMapValueOfMap(ctx, labels)
		diags.Append(d...)
	} else {
		m.Labels = supertypes.NewMapValueOfNull[string](ctx)
	}
	m.ScheduledFor = incidentTime(m.ScheduledFor, data.ScheduledFor)
	m.ScheduledUntil = incidentTime(m.ScheduledUntil, data.ScheduledUntil)
	m.StartedAt = incidentTime(m.StartedAt, data.StartedAt)
	return
}

// incidentTime keeps the configured string when the API echoes the same instant in another RFC 3339 format.
func incidentTime(prior types.String, api jsonapi.NullableAttr[string]) types.String {
	got := jsonapitypes.NullableStringValue(api)
	if prior.IsNull() || prior.IsUnknown() || got.IsNull() {
		return got
	}
	a, errA := time.Parse(time.RFC3339, prior.ValueString())
	b, errB := time.Parse(time.RFC3339, got.ValueString())
	if errA == nil && errB == nil && a.Equal(b) {
		return prior
	}
	return got
}

func (m *IncidentResourceModel) ToApi(ctx context.Context) (*apiclient.Incident, diag.Diagnostics) {
	var diags diag.Diagnostics
	out := &apiclient.Incident{ID: m.Id.ValueString()}
	out.Title = jsonapitypes.NewNullableFromString(m.Title)
	out.Kind = jsonapitypes.NewNullableFromString(m.Kind)
	out.Summary = jsonapitypes.NewNullableFromString(m.Summary)
	out.Status = jsonapitypes.NewNullableFromString(m.Status)
	out.Private = jsonapitypes.NewNullableFromBool(m.Private)
	out.PublicTitle = jsonapitypes.NewNullableFromString(m.PublicTitle)
	out.ScheduledFor = jsonapitypes.NewNullableFromString(m.ScheduledFor)
	out.ScheduledUntil = jsonapitypes.NewNullableFromString(m.ScheduledUntil)
	out.StartedAt = jsonapitypes.NewNullableFromString(m.StartedAt)

	mutedServiceIds, d := jsonapitypes.NewNullableFromSetOf(ctx, m.MutedServiceIds)
	diags.Append(d...)
	out.MutedServiceIds = mutedServiceIds

	if !m.Labels.IsUnknown() {
		if m.Labels.IsNull() {
			out.Labels = jsonapi.NewNullNullableAttr[map[string]any]()
		} else {
			v, d := m.Labels.Get(ctx)
			diags.Append(d...)
			labels := make(map[string]any, len(v))
			for k, x := range v {
				labels[k] = x
			}
			out.Labels = jsonapi.NewNullableAttrWithValue(labels)
		}
	}
	return out, diags
}
