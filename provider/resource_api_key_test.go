package provider

import (
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccResourceApiKey(t *testing.T) {
	t.Skip("Skipping: CI uses a service account token which cannot create personal API keys")
	rName := acctest.RandomWithPrefix("tf-apikey")
	expiresAt := time.Now().AddDate(1, 0, 0).UTC().Format(time.RFC3339)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceApiKeyConfig(rName, expiresAt),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_api_key.test", "name", rName),
				),
			},
		},
	})
}

func TestAccResourceApiKeyTeamScoped(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-apikey")
	expiresAt := time.Now().AddDate(1, 0, 0).UTC().Format(time.RFC3339)
	var firstID, firstToken string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceApiKeyTeamScopedConfig(rName, expiresAt, "first"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_api_key.test", "name", rName),
					resource.TestCheckResourceAttr("rootly_api_key.test", "kind", "team"),
					resource.TestCheckResourceAttrPair("rootly_api_key.test", "group_id", "rootly_team.first", "id"),
					resource.TestCheckResourceAttrSet("rootly_api_key.test", "token"),
					testAccCaptureResourceID("rootly_api_key.test", &firstID),
					testAccCaptureAttr("rootly_api_key.test", "token", &firstToken),
				),
			},
			{
				ResourceName:      "rootly_api_key.test",
				ImportState:       true,
				ImportStateVerify: true,
				// The token is only returned on create, never on read.
				ImportStateVerifyIgnore: []string{"token"},
			},
			{
				// In-place update must keep the token captured on create.
				Config: testAccResourceApiKeyTeamScopedConfig(rName+"-renamed", expiresAt, "first"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_api_key.test", "name", rName+"-renamed"),
					testAccCheckResourceIDUnchanged("rootly_api_key.test", &firstID),
					testAccCheckAttrEquals("rootly_api_key.test", "token", &firstToken),
				),
			},
			{
				Config: testAccResourceApiKeyTeamScopedConfig(rName, expiresAt, "second"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("rootly_api_key.test", "group_id", "rootly_team.second", "id"),
					testAccCheckResourceIDChanged("rootly_api_key.test", &firstID),
				),
			},
		},
	})
}

func testAccCaptureResourceID(name string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource %s not found in state", name)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func testAccCaptureAttr(name, attr string, value *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource %s not found in state", name)
		}
		*value = rs.Primary.Attributes[attr]
		return nil
	}
}

func testAccCheckAttrEquals(name, attr string, expected *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource %s not found in state", name)
		}
		if *expected == "" {
			return fmt.Errorf("expected value for %s was not captured", attr)
		}
		if rs.Primary.Attributes[attr] != *expected {
			return fmt.Errorf("expected %s.%s to be unchanged, but it differs", name, attr)
		}
		return nil
	}
}

func testAccCheckResourceIDUnchanged(name string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource %s not found in state", name)
		}
		if rs.Primary.ID != *previous {
			return fmt.Errorf("expected %s to be updated in place, but ID changed from %s to %s", name, *previous, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckResourceIDChanged(name string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource %s not found in state", name)
		}
		if rs.Primary.ID == *previous {
			return fmt.Errorf("expected %s to be replaced, but ID %s is unchanged", name, rs.Primary.ID)
		}
		return nil
	}
}

func testAccResourceApiKeyConfig(name, expiresAt string) string {
	return fmt.Sprintf(`
resource "rootly_api_key" "test" {
	name       = "%s"
	expires_at = "%s"
}
`, name, expiresAt)
}

func testAccResourceApiKeyTeamScopedConfig(name, expiresAt, team string) string {
	return fmt.Sprintf(`
resource "rootly_team" "first" {
	name = "%[1]s-first"
}

resource "rootly_team" "second" {
	name = "%[1]s-second"
}

resource "rootly_api_key" "test" {
	name       = "%[1]s"
	expires_at = "%[2]s"
	kind       = "team"
	group_id   = rootly_team.%[3]s.id
}
`, name, expiresAt, team)
}
