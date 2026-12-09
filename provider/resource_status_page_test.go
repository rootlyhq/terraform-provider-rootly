package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceStatusPage(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-status-page")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceStatusPageConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_status_page.test", "title", rName),
					resource.TestCheckResourceAttrSet("rootly_status_page.test", "slug"),
				),
			},
			{
				Config: testAccResourceStatusPageUpdatedConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_status_page.test", "title", rName+"-updated"),
					resource.TestCheckResourceAttr("rootly_status_page.test", "description", "A description"),
				),
			},
		},
	})
}

func TestAccResourceStatusPage_sectionOrderDefault(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-status-page")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceStatusPageConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_status_page.test", "title", rName),
					resource.TestCheckResourceAttrSet("rootly_status_page.test", "section_order.#"),
				),
			},
			{
				Config:   testAccResourceStatusPageConfig(rName),
				PlanOnly: true,
			},
		},
	})
}

func TestAccResourceStatusPage_sectionOrderExplicit(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-status-page")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceStatusPageSectionOrderConfig(rName, `["incidents", "maintenance", "system_status"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_status_page.test", "title", rName),
					resource.TestCheckResourceAttr("rootly_status_page.test", "section_order.#", "3"),
					resource.TestCheckResourceAttr("rootly_status_page.test", "section_order.0", "incidents"),
					resource.TestCheckResourceAttr("rootly_status_page.test", "section_order.1", "maintenance"),
					resource.TestCheckResourceAttr("rootly_status_page.test", "section_order.2", "system_status"),
				),
			},
			{
				Config:   testAccResourceStatusPageSectionOrderConfig(rName, `["incidents", "maintenance", "system_status"]`),
				PlanOnly: true,
			},
			{
				Config: testAccResourceStatusPageSectionOrderConfig(rName, `["system_status", "incidents", "maintenance"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_status_page.test", "section_order.0", "system_status"),
					resource.TestCheckResourceAttr("rootly_status_page.test", "section_order.1", "incidents"),
					resource.TestCheckResourceAttr("rootly_status_page.test", "section_order.2", "maintenance"),
				),
			},
		},
	})
}

func testAccResourceStatusPageConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_status_page" "test" {
  title = "%s"
}
`, name)
}

func testAccResourceStatusPageUpdatedConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_status_page" "test" {
  title       = "%s-updated"
  description = "A description"
}
`, name)
}

func testAccResourceStatusPageSectionOrderConfig(name, sectionOrder string) string {
	return fmt.Sprintf(`
resource "rootly_status_page" "test" {
  title         = "%s"
  section_order = %s
}
`, name, sectionOrder)
}

func TestAccResourceStatusPage_subscriberSettings(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-status-page")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceStatusPageSubscriberSettingsConfig(rName, true, false, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_status_page.test", "allow_email_subscribers", "true"),
					resource.TestCheckResourceAttr("rootly_status_page.test", "allow_sms_subscribers", "false"),
					resource.TestCheckResourceAttr("rootly_status_page.test", "allow_rss_atom_feeds", "true"),
				),
			},
			{
				Config: testAccResourceStatusPageSubscriberSettingsConfig(rName, false, true, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_status_page.test", "allow_email_subscribers", "false"),
					resource.TestCheckResourceAttr("rootly_status_page.test", "allow_sms_subscribers", "true"),
					resource.TestCheckResourceAttr("rootly_status_page.test", "allow_rss_atom_feeds", "false"),
				),
			},
		},
	})
}

// RSS/Atom feeds are only honored on public pages.
func testAccResourceStatusPageSubscriberSettingsConfig(name string, email, sms, rss bool) string {
	return fmt.Sprintf(`
resource "rootly_status_page" "test" {
  title                   = "%s"
  public                  = true
  allow_email_subscribers = %t
  allow_sms_subscribers   = %t
  allow_rss_atom_feeds    = %t
}
`, name, email, sms, rss)
}

func TestAccResourceStatusPage_publicationAndHistorySettings(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-status-page")
	address := "rootly_status_page.test"

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceStatusPagePublicationConfig(rName, "draft", 0),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "allow_page_subscriptions", "false"),
					resource.TestCheckResourceAttr(address, "allow_incident_subscriptions", "true"),
					resource.TestCheckResourceAttr(address, "incident_history_window", "last_30_days"),
					resource.TestCheckResourceAttr(address, "resolved_incident_banner_hours", "0"),
					resource.TestCheckResourceAttr(address, "publication_status", "draft"),
					resource.TestCheckResourceAttr(address, "enabled", "false"),
				),
			},
			{
				Config:   testAccResourceStatusPagePublicationConfig(rName, "draft", 0),
				PlanOnly: true,
			},
			{
				Config: testAccResourceStatusPagePublicationConfig(rName, "active", 24),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "publication_status", "active"),
					resource.TestCheckResourceAttr(address, "enabled", "true"),
					resource.TestCheckResourceAttr(address, "resolved_incident_banner_hours", "24"),
				),
			},
			{
				Config:   testAccResourceStatusPagePublicationConfig(rName, "active", 24),
				PlanOnly: true,
			},
			{
				Config:      testAccResourceStatusPagePublicationConfig(rName, "draft", 24),
				ExpectError: regexp.MustCompile(`can't return to draft`),
			},
			{
				Config: testAccResourceStatusPagePublicationConfig(rName, "active", 24),
				Check:  resource.TestCheckResourceAttr(address, "publication_status", "active"),
			},
		},
	})
}

func testAccResourceStatusPagePublicationConfig(name, publicationStatus string, bannerHours int) string {
	return fmt.Sprintf(`
resource "rootly_status_page" "test" {
  title                          = "%s"
  allow_page_subscriptions       = false
  allow_incident_subscriptions   = true
  incident_history_window        = "last_30_days"
  resolved_incident_banner_hours = %d
  publication_status             = "%s"
}
`, name, bannerHours, publicationStatus)
}
