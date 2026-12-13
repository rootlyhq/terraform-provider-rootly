package provider

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/acctest"
	rootly "github.com/rootlyhq/terraform-provider-rootly/v5/schema"
)

func init() {
	resource.AddTestSweepers("rootly_workflow", &resource.Sweeper{
		Name: "rootly_workflow",
		F: func(region string) error {
			ctx := context.Background()

			params := &rootly.ListWorkflowsParams{
				PageNumber: new(1),
			}

			// Collect first, then delete: deleting while paging shifts later items onto pages already read.
			toDelete := map[string]string{}
			for {
				httpResp, err := acctest.SharedClient.ListWorkflowsWithResponse(ctx, params)
				if err != nil {
					return fmt.Errorf("Error getting workflows, got error: %s", err)
				} else if httpResp.StatusCode() != http.StatusOK {
					return fmt.Errorf("Error getting workflows, got status code: %d", httpResp.StatusCode())
				} else if httpResp.ApplicationvndApiJSON200 == nil {
					return fmt.Errorf("Error getting workflows, got empty response")
				}

				for _, workflow := range httpResp.ApplicationvndApiJSON200.Data {
					if strings.HasPrefix(workflow.Attributes.Name, "tf-") {
						toDelete[workflow.Id] = workflow.Attributes.Name
					}
				}

				if httpResp.ApplicationvndApiJSON200.Links.Next == nil {
					break
				}

				*params.PageNumber++
			}

			for id, name := range toDelete {
				httpResp, err := acctest.SharedClient.DeleteWorkflowWithResponse(ctx, id)
				if err != nil {
					return fmt.Errorf("Error deleting workflow: %s", err)
				} else if httpResp.StatusCode() != http.StatusOK {
					return fmt.Errorf("Error deleting workflow, got status code: %d", httpResp.StatusCode())
				}

				log.Printf("[INFO] Deleted workflow %s", name)
			}

			return nil
		},
	})
}
