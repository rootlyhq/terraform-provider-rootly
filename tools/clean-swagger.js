const fs = require("fs");
const swagger = require(require("path").resolve(
  __dirname,
  "..",
  process.argv[2]
));

// Find filter paramters with incorrect "string" type and change to "bool"
function fixFilterParameterTypes(obj) {
  if (obj["/v1/incidents"]) {
    obj["/v1/incidents"].get.parameters.forEach((paramSchema) => {
      if (paramSchema.name === "filter[private]") {
        paramSchema.schema.type = 'boolean'
      }
    })
  }
}

// Terraform doesn't support polymorphism and oapi-codegen doesn't support anyOf
function stripAnyOf(obj) {
  if (typeof obj === "object" && obj !== null) {
    if (
      obj.hasOwnProperty("anyOf") &&
      obj.anyOf[0].required &&
      !obj.properties
    ) {
      obj.properties = {};
      obj.anyOf.forEach((child) => {
        if (child.properties) {
          Object.keys(child.properties).forEach((child_property_key) => {
            if (obj.properties[child_property_key]) {
              if (obj.properties[child_property_key].type === "string" && obj.properties[child_property_key].enum) {
                obj.properties[child_property_key].enum = obj.properties[child_property_key].enum.concat(child.properties[child_property_key].enum)
              }
            } else {
              obj.properties[child_property_key] = child.properties[child_property_key]
            }
            obj.properties[child_property_key].anyOfChild = true
          })
        }
      })
      delete obj.anyOf;
    }
    Object.keys(obj).forEach(function (key) {
      stripAnyOf(obj[key]);
    });
  }
}

// Terraform doesn't support polymorphism and oapi-codegen doesn't support oneOf
// So we look for oneOf arrays of objects and merge them into a single object
function combineOneOf(obj) {
  if (typeof obj === "object" && obj !== null) {
    if (obj.hasOwnProperty("oneOf") && obj.oneOf[0] && obj.oneOf[0].properties) {
      obj.properties = obj.oneOf.reduce((accum, oneOfItem) => {
        if (oneOfItem.properties) {
          Object.keys(oneOfItem.properties).forEach((key) => {
            accum[key] = oneOfItem.properties[key]
          })
        }
        return accum
      }, {})
      delete obj.oneOf
    }
    Object.keys(obj).forEach(function (key) {
      combineOneOf(obj[key]);
    });
  }
}

function renameEscalationPolicyLevelSchemas(obj) {
  for (var key in obj) {
    if (key.match(/escalation_policy_level/)) {
      let newKey = key.replace(/escalation_policy_level/g, "escalation_level")
      obj[newKey] = obj[key]
      delete obj[key];
      key = newKey
    }
    if (typeof obj[key] === "string" && obj[key].match(/components\/schemas/)) {
      obj[key] = obj[key].replace(/escalation_policy_level/g, "escalation_level")
    } else if (typeof obj[key] === "object" && obj[key] !== null) {
      renameEscalationPolicyLevelSchemas(obj[key])
    }
  }
}

function renameEscalationPolicyPathSchemas(obj) {
  for (var key in obj) {
    let value = obj[key];

    // TODO: Ignore escalation_policy_(path|level) in codegen and define manually
    // All the naming for the escalation API resources is inconsistent
    if (key.match(/escalation_policy_path/) && !obj.delay) {
      let newKey = key.replace(/escalation_policy_path/g, "escalation_path")
      obj[newKey] = obj[key]
      delete obj[key];
      key = newKey
    }

    if (typeof obj[key] === "string" && obj[key].match(/components\/schemas/)) {
      obj[key] = obj[key].replace(/escalation_policy_path/g, "escalation_path")
    } else if (typeof obj[key] === "object" && obj[key] !== null) {
      renameEscalationPolicyPathSchemas(obj[key])
    }

    if (typeof value === "string" && value.match(/escalation_policy_path/)) {
      obj[key] = value.replace(/escalation_policy_path/, "escalation_path")
    }
  }
}

function stripParameterAnyOf(obj) {
  if (typeof obj === "object" && obj !== null) {
    if (obj.anyOf && obj.anyOf.every(item => item.type === "string")) {
      return {"type": "string"};
    }

    // Recursively process nested objects
    Object.keys(obj).forEach(function (key) {
      obj[key] = stripParameterAnyOf(obj[key]);
    });
  }
  return obj;
}

// Fix oapi-codegen duplicate type generation issues caused by anyOf path parameters
// oapi-codegen v2.4.1 generates separate types (Id0, Id1) for each anyOf variant,
// causing "redeclared in this block" errors when multiple operations share the same path.
// This function converts anyOf parameters with all string types to simple string type.
function processPathParametersAnyOf(paths) {
  if (typeof paths === "object" && paths !== null) {
    Object.keys(paths).forEach(path => {
      if (paths[path].parameters) {
        paths[path].parameters.forEach(param => {
          if (param.schema) {
            param.schema = stripParameterAnyOf(param.schema);
          }
        });
      }
    });
  }
}

// Add catalog_id to catalog_entity schema so codegen can use it for nested create route
function addNestedRouteParentIds(schemas) {
  if (schemas.catalog_entity && !schemas.catalog_entity.properties.catalog_id) {
    schemas.catalog_entity.properties.catalog_id = {
      type: "string",
      description: "The ID of the parent catalog",
      tf_force_new: true,
    };
  }
}

// The component→group relationship is cleared by updating the component with a
// blank status_page_component_group_id (the API casts "" to NULL). Mark the
// property tf_nullable so codegen emits a pointer field that is omitted from
// requests when unchanged but still serialized when explicitly cleared.
// TODO: emit tf_nullable from the API's swagger generator instead.
function annotateNullableRelationships(schemas) {
  if (schemas.status_page_component) {
    schemas.status_page_component.properties.status_page_component_group_id.tf_nullable = true;
  }
}

// The API only accepts resource_type when creating a form set and ignores it on
// update, so a change has to replace the form set.
function annotateFormSetResourceType(schemas) {
  const property = schemas.form_set?.properties?.resource_type;
  if (property) property.tf_force_new = true;
}

// AI SRE is disabled with a null provider, and the API casts "" to null.
function annotateAiSreProvider(schemas) {
  const property = schemas.alert_routing_rule?.properties?.ai_sre_provider;
  if (!property) return;
  const note = "Omit to preserve an existing value; set to an empty string to disable AI SRE";
  property.tf_nullable = true;
  property.tf_computed = true;
  if (!property.description?.includes(note)) {
    property.description = `${(property.description || "").replace(/\.$/, "")}. ${note}`.replace(/^\. /, "");
  }
}

// The API reports degraded_performance when synced_component_status is unset.
function annotatePublishIncidentSyncedComponentStatus(schemas) {
  const property = schemas.publish_incident_task_params?.properties?.synced_component_status;
  if (property) property.tf_computed = true;
}

// Permanent Terraform-side write validation. generateResource builds the
// resource schema from the response component (swagger.components.schemas[name]),
// which deliberately carries no enum for retrigger_timeout_minutes: the
// debug-short-retrigger-timeouts flag can legitimately emit 1/2/5, so the API
// only publishes the accepted-value enum on the request schemas
// (new_/update_alert_urgency, new_/update_escalation_policy_path). Annotate the
// response-side property here so codegen still emits validation.IntInSlice.
// Keep this list in sync with the request-side enum published by
// lib/api/v1/schemas/{alert_urgencies,escalation_policy_path}_schema.rb in the
// monolith.
// NOTE: runs after renameEscalationPolicyPathSchemas, so the escalation path
// schemas are keyed escalation_path / new_escalation_path / update_escalation_path.
const RETRIGGER_TIMEOUT_ENUM = [-1, 10, 20, 30, 40, 50, 60, 90, 120, 180, 240, 300, 360, 720, 1440];

function annotateRetriggerTimeout(schemas) {
  for (const name of ["alert_urgency", "escalation_path"]) {
    const schema = schemas[name];
    const property = schema && schema.properties && schema.properties.retrigger_timeout_minutes;
    if (property) {
      property.enum = RETRIGGER_TIMEOUT_ENUM;
    }
  }
}

// The Terraform schema feed can lag the Canvas API contract. Preserve the
// contract shipped in #479 so a full regeneration does not remove workspace
// selection, managed-section updates, or their plan-time validation.
function preserveCanvasTerraformContract(schemas) {
  const workspace = {
    type: "object",
    nullable: true,
    description: "Workspace containing the channel, used for Enterprise Grid. Omit this field on update to retain the saved workspace, or send null to clear it.",
    tf_nested_object: true,
    tf_description: "Slack workspace containing the channel, used for Enterprise Grid. Omit this block to use automatic workspace resolution; removing a configured block clears the saved workspace.",
    properties: {
      id: {
        type: "string",
        minLength: 1,
        pattern: "\\S",
        description: "Slack workspace ID. Enter a literal ID from Slack.",
      },
      name: {
        type: "string",
        minLength: 1,
        pattern: "\\S",
        description: "Workspace display name.",
      },
    },
    required: ["id", "name"],
    additionalProperties: false,
  };

  for (const action of ["create_slack_canvas", "update_slack_canvas"]) {
    const params = schemas[`${action}_task_params`];
    if (!params) continue;

    const channel = params.properties.channel;
    channel.tf_nested_object = true;
    channel.properties.workspace = structuredClone(workspace);
    params.properties.retry_count.minimum = 0;
    params.properties.retry_count.maximum = 4;
    params.properties.retry_wait_time.minimum = 1;
    params.properties.retry_wait_time.maximum = 15;
  }

  const update = schemas.update_slack_canvas_task_params;
  if (update) {
    update.properties.operation.enum = ["insert_at_end", "replace", "managed_sections"];
    update.properties.operation.description = "Append content, replace all content, or replace only registered tables in a canvas created by Rootly from a managed template while preserving content outside them. Matching labels do not register an existing canvas. Managed sections overwrite edits inside those tables and require Slack reauthorization with canvases:read and canvases:write.";
    delete update.properties.section_name;
  }
}

function annotateStatusPageAnnouncement(schemas) {
  const announcement = schemas.status_page_announcement;
  const createAttributes = schemas.new_status_page_announcement
    ?.properties.data.properties.attributes.properties;
  if (!announcement || !createAttributes?.notify_subscribers) return;

  announcement.properties.notify_subscribers = {
    ...structuredClone(createAttributes.notify_subscribers),
    default: true,
    tf_create_only: true,
  };
  announcement.properties.user_id.tf_computed = true;
  announcement.properties.published_at.tf_computed = true;
}

// Notion page exports include the timeline and follow-ups unless turned off.
// Workflow task params are sent as a whole map, so without a Terraform default
// an unset boolean is sent as false and drops those sections from the page.
function annotateNotionPageExportDefaults(schemas) {
  const descriptions = {
    include_timeline: "Include the incident timeline in the page. Defaults to true",
    include_follow_ups: "Include follow-up items in the page. Defaults to true",
  };
  for (const action of ["create_notion_page", "update_notion_page"]) {
    for (const [field, description] of Object.entries(descriptions)) {
      const property = schemas[`${action}_task_params`]?.properties?.[field];
      if (!property) continue;
      property.tf_use_default = true;
      property.description ??= description;
    }
  }
}

// The published schema currently lists incident_role_id as required without
// defining the property. Restore the field so generated clients and Terraform
// resources can satisfy the API contract.
function preserveWorkflowTaskContracts(schemas) {
  const autoAssignRole = schemas.auto_assign_role_rootly_task_params;
  if (autoAssignRole && !autoAssignRole.properties.incident_role_id) {
    autoAssignRole.properties.incident_role_id = {
      type: "string",
      description: "The role id",
    };
  }
}

// incident_post_mortem_condition_cause aliases incident_condition_cause in the API.
// Sending its default would overwrite the current field, so only send it when configured.
function annotateDeprecatedConditionCause(schemas) {
  for (const name of ["incident_trigger_params", "post_mortem_trigger_params"]) {
    const property = schemas[name]?.properties?.incident_post_mortem_condition_cause;
    if (!property) continue;
    delete property.default;
    property.deprecated = true;
    property.description = property.description?.replace(/^\[DEPRECATED\]\s*/, "");
    property.tf_computed = true;
  }
}

function annotateCatalogExternalIds(schemas) {
  const fields = [
    "backstage_id", "external_id", "pagerduty_id", "opsgenie_id",
    "opsgenie_team_id", "cortex_id", "opslevel_id", "service_now_ci_sys_id",
  ];
  const note = "Omit to preserve an existing value; set to an empty string to clear it.";
  for (const name of ["service", "functionality"]) {
    for (const field of fields) {
      const property = schemas[name]?.properties[field];
      if (!property) continue;
      property.tf_nullable = true;
      property.tf_computed = true;
      if (!property.description?.includes(note)) {
        property.description = `${(property.description || "").replace(/\.$/, "")}. ${note}`.replace(/^\. /, "");
      }
    }
  }
}

function annotateCanvasWorkspaces(schemas) {
  const note = "Typed Go requests omit a nil workspace; use a map or raw JSON to send null.";
  for (const action of ["create_slack_canvas", "update_slack_canvas"]) {
    const workspace = schemas[`${action}_task_params`]?.properties.channel.properties.workspace;
    if (workspace) {
      if (!workspace.description.includes(note)) {
        workspace.description += ` ${note}`;
      }
      // Workspace selection is resolved when the action is configured, so its
      // ID must not contain a Liquid expression evaluated at execution time.
      workspace.properties.id.tf_no_liquid = true;
    }
  }
}
// Bulk upsert/delete endpoints are not exposed via Terraform and their
// *_response schema names collide with oapi-codegen's generated operation
// response types (e.g. BulkUpsertServicesResponse redeclared).
function stripBulkOperations(swagger) {
  for (const url of Object.keys(swagger.paths)) {
    const operations = swagger.paths[url];
    for (const method of Object.keys(operations)) {
      const operationId = operations[method] && operations[method].operationId;
      if (operationId && /^bulk/i.test(operationId)) {
        delete operations[method];
      }
    }
    if (Object.keys(operations).length === 0) {
      delete swagger.paths[url];
    }
  }
  for (const name of Object.keys(swagger.components.schemas)) {
    if (/^bulk_/.test(name)) {
      delete swagger.components.schemas[name];
    }
  }
}

fixFilterParameterTypes(swagger.paths);
stripAnyOf(swagger.components.schemas);
combineOneOf(swagger.components.schemas);
processPathParametersAnyOf(swagger.paths);
renameEscalationPolicyLevelSchemas(swagger);
renameEscalationPolicyPathSchemas(swagger);
addNestedRouteParentIds(swagger.components.schemas);
annotateNullableRelationships(swagger.components.schemas);
annotateCatalogExternalIds(swagger.components.schemas);
annotateFormSetResourceType(swagger.components.schemas);
annotateAiSreProvider(swagger.components.schemas);
annotatePublishIncidentSyncedComponentStatus(swagger.components.schemas);
annotateNotionPageExportDefaults(swagger.components.schemas);
annotateRetriggerTimeout(swagger.components.schemas);
preserveCanvasTerraformContract(swagger.components.schemas);
annotateStatusPageAnnouncement(swagger.components.schemas);
preserveWorkflowTaskContracts(swagger.components.schemas);
annotateDeprecatedConditionCause(swagger.components.schemas);
annotateCanvasWorkspaces(swagger.components.schemas);
stripBulkOperations(swagger);
fs.writeFileSync(process.argv[2], JSON.stringify(swagger));
