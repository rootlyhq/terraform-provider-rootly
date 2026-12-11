const fs = require("fs");
const path = require("path");

const HAND_MAINTAINED_HEADER = "// Hand-maintained";
const legacyClients = ["service"];

function safeWriteFile(filePath, code) {
  if (fs.existsSync(filePath)) {
    const existing = fs.readFileSync(filePath, "utf8");
    if (existing.startsWith(HAND_MAINTAINED_HEADER)) {
      console.warn(`SKIPPED ${path.basename(filePath)} (hand-maintained)`);
      return;
    }
  }
  fs.writeFileSync(filePath, code);
}
const swaggerPath = process.argv[2];
const filterResource = process.argv[3] || null;
const inflect = require("./inflect");
const providerTpl = require("./generate-provider-tpl");
const clientTpl = require("./generate-client-tpl");
const clientReadOnlyTpl = require("./generate-read-only-client-tpl");
const dataSourceTpl = require("./generate-data-source-tpl");
const resourceTpl = require("./generate-resource-tpl");
const workflowTpl = require("./generate-workflow-tpl");
const generateWorkflowTaskResources = require("./generate-tasks");
const v2MigrationUtils = require("./v2-migration-utils");
const swagger = v2MigrationUtils.SchemaMods.reduce((schema, mod) => mod(schema), require(path.resolve(swaggerPath)));

const excluded = {
  dataSources: [
    "investigation_rule", // hand-maintained as rootly_ai_investigation_rule: write schemas are not new_/update_, conditions are nested objects
    "alert",
    "alert_event",
    "alert_group",
    "alert_route",
    "alerts_source", // manual change: retry logic for eventual consistency on list queries
    "catalog", // manual change: retry logic for eventual consistency on list queries (Searchkick index)
    "catalog_entity", // manual change: retry logic for eventual consistency on list queries (Searchkick index)
    "catalog_field",
    "catalog_entity_checklist", // read-only API; Get uses UUID type, no create/update/delete
    "catalog_entity_property", // covered by catalog_entity properties field
    "communications_group",
    "custom_field_option",
    "custom_field",
    "dashboard",
    "audit", // Need to be manually handled due to pointer logic in the schema
    "incident", // Need to be manually handled due to pointer logic in the schema
    "incident_action_item",
    "incident_custom_field_selection",
    "incident_event_functionality",
    "incident_event_service",
    "incident_event",
    "incident_feedback",
    "incident_form_field_selection",
    "ip_ranges",
    "meeting_recording", // nested under incidents; list/create require incidentId
    "on_call_pay_report", // not exposed via Terraform
    "oncall",
    "service", // V2: handled by ./internal/providergen
    "status",
    "post_mortem_template",
    "pulse",
    "retrospective_configuration",
    "retrospective_process",
    "retrospective_step",
    "role", // hand-maintained: added description with built-in roles documentation
    "schedule", // migrated to tf plugin framework
    "schedule_rotation",
    "secret",
    "shift",
    "sla", // manual change: retry logic for eventual consistency on list queries (Searchkick index)
    "user", // hand-maintained: exposes on_call_role/role relationships
    "user_notification_rule",
    "webhooks_delivery",
    "workflow_run",
    "workflow_task",
  ],
  resources: [
    "investigation_rule", // hand-maintained as rootly_ai_investigation_rule: write schemas are not new_/update_, conditions are nested objects
    "ai_instruction", // hand-maintained: fixed slot per surface, no create endpoint, nullable per-version id
    "alert",
    "alert_event",
    "alert_route",
    "ai_chat_session_message",
    "alert_group",
    "alerts_source",
    "status",
    "audit",
    "edge_connector",
    "edge_connector_action",
    "catalog_field",
    "catalog_entity_checklist", // read-only API; no create/update/delete endpoints; Get uses UUID type
    "catalog_entity_property", // covered by catalog_entity properties field
    "catalog_property", // manually implemented; create/list route varies by catalog_type
    "communications_group",
    "communications_template", // cannot auto-generate because of custom nested JSON:API format handling (IR-3529)
    "custom_field_option",
    "custom_field",
    "dashboard",
    "escalation_level", // manual fix: delay is a nullable *int so partial updates can omit it (TER-182, #351)
    "escalation_path",
    "escalation_policy",
    "incident_action_item",
    "incident_custom_field_selection",
    "incident_event_functionality",
    "incident_event_service",
    "incident_event",
    "incident_feedback",
    "incident_form_field_selection",
    "incident_permission_set",
    "incident_post_mortem",
    "incident",
    "ip_ranges",
    "live_call_router",
    "meeting_recording", // nested under incidents; list/create require incidentId, no update endpoint
    "on_call_pay_report", // not exposed via Terraform; API has no delete endpoint
    "on_call_role",
    "oncall",
    "override_shift",
    "private_agent", // lifecycle uses enrollment-token/revoke endpoints; no create/delete CRUD endpoints
    "post_mortem_template",
    "pulse",
    "retrospective_configuration",
    "retrospective_process",
    "retrospective_step",
    "service",
    "secret",
    "schedule", // cannot auto-generate because of schema upgrade logic
    "schedule_rotation",
    "schedule_rotation_user", // deprecated. schedule_rotation should be used instead
    "shift",
    "shift_coverage_request",
    "team",
    "user",
    "user_notification_rule",
    "webhooks_delivery",
    "status_page", // manual change: section_order/service_ids/functionality_ids set to Computed: true to prevent drift from API-returned values
    "workflow_alert", // cannot auto-generate because codegen doesn't handle nested objects in trigger_params (alert_payload_conditions requires complex nested schema)
    "workflow_run",
    "workflow_task",
  ],
  clients: [
    "investigation_rule", // hand-maintained as rootly_ai_investigation_rule: write schemas are not new_/update_, conditions are nested objects
    "ai_instruction", // hand-maintained: fixed slot per surface, no create endpoint, nullable per-version id
    "escalation_level", // manual fix: delay is a nullable *int so it can be both omitted and explicitly 0 (TER-182, #351)
    "escalation_path", // manual fix: initial_delay is a nullable *int so it can be both omitted and explicitly 0 (c74784b)
    "status_page",
    "user", // hand-maintained: exposes on_call_role/role relations + on_call_role update
  ],
  workflowTasks: [
    "remove_from_slack_channel", // not ready for Terraform: API rejects an otherwise empty task_params object
  ]
}

const readOnlyCollections = [
  "audit", // API is read-only (list only); no create/update/get/delete in schema
  "incident_post_mortem",
  "incident",
  "status",
  "user",
]

function main() {
  if (filterResource) {
    console.log(`Generating code for resource: ${filterResource}`);
    // Honour excluded.clients here the same way generateClients() does. Without this the
    // single-resource path silently regenerates hand-maintained client files and reverts
    // their manual fixes, which then look like ordinary codegen drift in review.
    const clientExcluded = (excluded.clients || []).includes(filterResource);
    const generateClientUnlessExcluded = (name) => {
      if (clientExcluded) {
        console.log(
          `Skipping client for '${name}': hand-maintained, listed in excluded.clients`
        );
        return;
      }
      if (readOnlyCollections.includes(name)) {
        generateReadOnlyClient(name);
      } else {
        generateClient(name);
      }
    };

    if (resources().includes(filterResource)) {
      generateClientUnlessExcluded(filterResource);
      generateResource(filterResource);
    } else if (dataSources().includes(filterResource)) {
      generateClientUnlessExcluded(filterResource);
      generateDataSource(filterResource);
    } else if (legacyClients.includes(filterResource)) {
      generateClientUnlessExcluded(filterResource);
    } else if (
      excluded.resources.includes(filterResource) ||
      excluded.dataSources.includes(filterResource)
    ) {
      console.log(
        `Skipping '${filterResource}': hand-maintained, listed in excluded.resources/excluded.dataSources`
      );
    } else {
      console.error(`Error: Resource '${filterResource}' not found in resources or data sources`);
      console.error(`Available resources: ${resources().slice(0, 10).join(', ')}...`);
      process.exit(1);
    }
  } else {
    // Generate everything
    generateProvider(resources(), workflowTaskResources(), dataSources())
    generateClients()
    generateResources()
    generateWorkflowTaskResources(workflowTaskResources(), swagger)
    generateDataSources()
  }
}

main()

function resources() {
  return Object.keys(swagger.components.schemas).filter((name) => {
    return !excluded.resources.includes(name) && collectionPathSchema(name);
  });
}

function dataSources() {
  return Object.keys(swagger.components.schemas).filter((name) => {
    return !excluded.dataSources.includes(name) && collectionPathSchema(name) && resourceHasFilters(name);
  });
}

function workflowTaskResources() {
  return Object.keys(swagger.components.schemas)
    .filter((key) => key.match(/_task_params/))
    .map((key) => key.replace("_task_params", ""))
    .filter((name) => !excluded.workflowTasks.includes(name))
}

function generateProvider(resources, taskResources, dataSources) {
  const code = providerTpl(
    resources.filter((name) => name !== "workflow"),
    taskResources,
    dataSources
  );
  fs.writeFileSync(
    path.resolve(__dirname, "..", "provider", "provider.go"),
    code
  );
}

function generateClients() {
  new Set([...resources(), ...dataSources(), ...legacyClients]).forEach((name) => {
    if ((excluded.clients || []).includes(name)) return;
    if (readOnlyCollections.includes(name)) {
      generateReadOnlyClient(name)
    } else {
      generateClient(name)
    }
  })
}

function generateResources() {
  resources().forEach(generateResource)
}

function generateDataSources() {
  dataSources().forEach(generateDataSource)
}

function generateReadOnlyClient(name) {
  const collectionSchema = collectionPathSchema(name);
  const pathIdField =
    collectionSchema &&
    collectionSchema.parameters &&
    collectionSchema.parameters[0] &&
    collectionSchema.parameters[0].name;
  const code = clientReadOnlyTpl(name, resourceSchema(name), pathIdField, hasQueryParam(name));
  fs.writeFileSync(
    path.resolve(__dirname, "..", "client", `${inflect.pluralize(name)}.go`),
    code
  );
}

function generateClient(name) {
  const collectionSchema = collectionPathSchema(name);
  const pathIdField =
    collectionSchema &&
    collectionSchema.parameters &&
    collectionSchema.parameters[0] &&
    collectionSchema.parameters[0].name;
  const code = clientTpl(name, resourceSchema(name), pathIdField, hasQueryParam(name));
  fs.writeFileSync(
    path.resolve(__dirname, "..", "client", `${inflect.pluralize(name)}.go`),
    code
  );
}

function resourceHasFilters(name) {
  const collectionSchema = collectionPathSchema(name);
  const filterParameters =
    collectionSchema.get && collectionSchema.get.parameters;
  return (filterParameters || []).filter((filter) => filter.name.match(/filter/i))
    .length;
}

function generateDataSource(name) {
  const collectionSchema = collectionPathSchema(name);
  const filterParameters =
    collectionSchema.get && collectionSchema.get.parameters;
  const pathIdField =
    collectionSchema &&
    collectionSchema.parameters &&
    collectionSchema.parameters[0] &&
    collectionSchema.parameters[0].name;
  const code = dataSourceTpl(
    name,
    resourceSchema(name),
    filterParameters,
    pathIdField
  );
  if (code) {
    safeWriteFile(
      path.resolve(__dirname, "..", "provider", `data_source_${name}.go`),
      code
    );
  }
}

function generateResource(name) {
  const collectionSchema = collectionPathSchema(name);
  const pathIdField =
    collectionSchema &&
    collectionSchema.parameters &&
    collectionSchema.parameters[0] &&
    collectionSchema.parameters[0].name;
  const schema = resourceSchema(name);
  let code;
  if (name === "workflow") {
    code = workflowTpl(
      "workflow_incident",
      resourceSchema(name),
      requiredFields(name),
      swagger.components.schemas.incident_trigger_params,
      deprecatedFields(name)
    );
    safeWriteFile(
      path.resolve(__dirname, "..", "provider", `resource_${name}_incident.go`),
      code
    );
    code = workflowTpl(
      "workflow_post_mortem",
      resourceSchema(name),
      requiredFields(name),
      swagger.components.schemas.post_mortem_trigger_params,
      deprecatedFields(name)
    );
    safeWriteFile(
      path.resolve(
        __dirname,
        "..",
        "provider",
        `resource_${name}_post_mortem.go`
      ),
      code
    );
    code = workflowTpl(
      "workflow_action_item",
      resourceSchema(name),
      requiredFields(name),
      swagger.components.schemas.action_item_trigger_params,
      deprecatedFields(name)
    );
    safeWriteFile(
      path.resolve(
        __dirname,
        "..",
        "provider",
        `resource_${name}_action_item.go`
      ),
      code
    );
    if (!excluded.resources.includes("workflow_alert")) {
      code = workflowTpl(
        "workflow_alert",
        resourceSchema(name),
        requiredFields(name),
        swagger.components.schemas.alert_trigger_params,
        deprecatedFields(name)
      );
      safeWriteFile(
        path.resolve(__dirname, "..", "provider", `resource_${name}_alert.go`),
        code
      );
    }
    code = workflowTpl(
      "workflow_pulse",
      resourceSchema(name),
      requiredFields(name),
      swagger.components.schemas.pulse_trigger_params,
      deprecatedFields(name)
    );
    safeWriteFile(
      path.resolve(__dirname, "..", "provider", `resource_${name}_pulse.go`),
      code
    );
    code = workflowTpl(
      "workflow_simple",
      resourceSchema(name),
      requiredFields(name),
      swagger.components.schemas.simple_trigger_params,
      deprecatedFields(name)
    );
    safeWriteFile(
      path.resolve(__dirname, "..", "provider", `resource_${name}_simple.go`),
      code
    );
  } else {
    code = resourceTpl(
      name,
      schema,
      requiredFields(name),
      pathIdField,
      writableFields(name),
      deprecatedFields(name)
    );
    safeWriteFile(
      path.resolve(__dirname, "..", "provider", `resource_${name}.go`),
      code
    );
  }
}

function resourceSchema(name) {
  return swagger.components.schemas[name];
}

function requiredFields(name) {
  const schemaName = `new_${name}`;
  const schema = swagger.components.schemas[schemaName];
  if (!schema) {
    console.warn(`Schema '${schemaName}' not found for resource '${name}'. Skipping required fields check.`);
    return [];
  }
  if (!schema.properties || !schema.properties.data || !schema.properties.data.properties || !schema.properties.data.properties.attributes) {
    console.warn(`Schema '${schemaName}' exists but doesn't have the expected structure for resource '${name}'. Skipping required fields check.`);
    return [];
  }
  return schema.properties.data.properties.attributes.required || [];
}

// Properties the API's create schema marks `deprecated: true` (the standard
// OpenAPI flag, https://swagger.io/specification/). These are still accepted on
// write but ignored, so the provider keeps them settable, marks them Deprecated
// so Terraform warns, and stops sending them.
function deprecatedFields(name) {
  const schemaName = `new_${name}`;
  const schema = swagger.components.schemas[schemaName];
  const properties =
    schema &&
    schema.properties &&
    schema.properties.data &&
    schema.properties.data.properties &&
    schema.properties.data.properties.attributes &&
    schema.properties.data.properties.attributes.properties;
  if (!properties) {
    return {};
  }
  return Object.fromEntries(
    Object.entries(properties)
      .filter(([, property]) => property && property.deprecated === true)
      .map(([field, property]) => [
        field,
        property.description || "This property is deprecated and is ignored.",
      ])
  );
}

function writableFields(name) {
  const schemaName = `new_${name}`;
  const schema = swagger.components.schemas[schemaName];
  if (!schema || !schema.properties || !schema.properties.data || !schema.properties.data.properties || !schema.properties.data.properties.attributes) {
    return null;
  }
  return Object.keys(schema.properties.data.properties.attributes.properties || {});
}

function collectionPathSchema(name) {
  return Object.keys(swagger.paths)
    .filter((url) => {
      const get = swagger.paths[url].get;
      return (
        get &&
        get.operationId &&
        get.operationId.replace(/ /g, "") ===
          `list${inflect.pluralize(inflect.camelize(name))}`
      );
    })
    .map((url) => swagger.paths[url])[0];
}

function hasQueryParam(name) {
  const paramsSchema = Object.keys(swagger.paths)
    .filter((url) => {
      const get = swagger.paths[url].get;
      return (
        get &&
        get.operationId &&
        get.operationId.replace(/ /g, "") ===
          `get${inflect.singularize(inflect.camelize(name))}`
      );
    })
    .map((url) => swagger.paths[url])[0]?.get;

  return paramsSchema &&
    paramsSchema.parameters &&
    paramsSchema.parameters.some((param) => param.in === "query");
}
