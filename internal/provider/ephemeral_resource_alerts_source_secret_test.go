package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/echoprovider"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/acctest"
)

func TestAccEphemeralResourceAlertsSourceSecret(t *testing.T) {
	teamName := acctest.RandomWithPrefix("tf-team")
	alertUrgencyName := acctest.RandomWithPrefix("tf-alert-urgency")
	alertsSourceName := acctest.RandomWithPrefix("tf-alerts-source")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() { testAccPreCheck(t) },
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_10_0),
		},
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"rootly": testAccProtoV6ProviderFactories["rootly"],
			"echo":   echoprovider.NewProviderServer(),
		},
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAlertsSourceConfig(teamName, alertUrgencyName, alertsSourceName, `source_type = "generic_webhook"`) + `
ephemeral "rootly_alerts_source_secret" "test" {
	id = rootly_alerts_source.test.id
}

provider "echo" {
	data = ephemeral.rootly_alerts_source_secret.test.secret
}

resource "echo" "test" {}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("echo.test", tfjsonpath.New("data"), knownvalue.StringRegexp(regexp.MustCompile(`^.+$`))),
					statecheck.CompareValuePairs(
						"echo.test", tfjsonpath.New("data"),
						"rootly_alerts_source.test", tfjsonpath.New("secret"),
						compare.ValuesSame(),
					),
				},
			},
		},
	})
}
