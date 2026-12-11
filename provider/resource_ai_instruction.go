package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
)

func resourceAiInstruction() *schema.Resource {
	return &schema.Resource{
		Description:   "Manages the team-wide AI instruction for one surface. Requires a personal or organization API key (team API keys get a 404) and AI instructions enabled for the team; the `sre` surface also needs AI SRE enabled. Import with the surface as the ID: `global` or `sre`.",
		CreateContext: resourceAiInstructionWrite,
		ReadContext:   resourceAiInstructionRead,
		UpdateContext: resourceAiInstructionWrite,
		DeleteContext: resourceAiInstructionDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceAiInstructionImport,
		},
		Schema: map[string]*schema.Schema{
			"surface": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"global", "sre"}, false),
				Description:  "Which instruction to manage. Value must be one of `global`, `sre`.",
			},
			"body": {
				Type:             schema.TypeString,
				Required:         true,
				ValidateFunc:     validation.All(validation.StringIsNotWhiteSpace, validation.StringLenBetween(1, 20000)),
				DiffSuppressFunc: equalIgnoringSurroundingWhitespace,
				Description:      "The instruction text, at most 20,000 characters. Rootly trims leading and trailing whitespace, so a trailing newline from `file()` does not cause a diff.",
			},
			"source": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The active source: `custom` while this resource manages it.",
			},
			"updated_at": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func equalIgnoringSurroundingWhitespace(_, oldValue, newValue string, _ *schema.ResourceData) bool {
	return strings.TrimSpace(oldValue) == strings.TrimSpace(newValue)
}

func resourceAiInstructionWrite(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	surface := d.Get("surface").(string)
	tflog.Trace(ctx, fmt.Sprintf("Writing AiInstruction: %s", surface))

	if _, err := c.PutAiInstruction(surface, d.Get("body").(string)); err != nil {
		return diag.Errorf("Error writing ai_instruction %s: %s", surface, err.Error())
	}

	d.SetId(surface)
	return resourceAiInstructionRead(ctx, d, meta)
}

func resourceAiInstructionRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading AiInstruction: %s", d.Id()))

	item, err := c.GetAiInstruction(d.Id())
	if err != nil {
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("AiInstruction (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error reading ai_instruction %s: %s", d.Id(), err.Error())
	}

	if item.Source == "best_practice" && !d.IsNewResource() {
		tflog.Warn(ctx, fmt.Sprintf("AiInstruction (%s) is back on Rootly's default, removing from state", d.Id()))
		d.SetId("")
		return nil
	}

	d.Set("surface", d.Id())
	d.Set("body", item.Body)
	d.Set("source", item.Source)
	d.Set("updated_at", item.UpdatedAt)
	return nil
}

func resourceAiInstructionDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Deleting AiInstruction: %s", d.Id()))

	if err := c.DeleteAiInstruction(d.Id()); err != nil && !errors.Is(err, client.NewNotFoundError("")) {
		return diag.Errorf("Error deleting ai_instruction %s: %s", d.Id(), err.Error())
	}

	d.SetId("")
	return nil
}

func resourceAiInstructionImport(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	if d.Id() != "global" && d.Id() != "sre" {
		return nil, fmt.Errorf("import ID must be the surface, `global` or `sre`; got %q", d.Id())
	}
	return []*schema.ResourceData{d}, nil
}
