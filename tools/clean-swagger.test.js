const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const {spawnSync} = require("node:child_process");
const test = require("node:test");

test("catalog IDs preserve remote values and support explicit clearing", () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "rootly-catalog-swagger-"));
  const swaggerPath = path.join(directory, "swagger.json");
  const fields = ["backstage_id", "external_id", "pagerduty_id", "opsgenie_id", "opsgenie_team_id", "cortex_id", "opslevel_id"];
  const properties = Object.fromEntries(fields.map(field => [field, {type: "string", description: "External ID", tf_computed: false}]));
  properties.service_now_ci_sys_id = {type: "string", tf_computed: false};
  const swagger = {paths: {}, components: {schemas: {
    service: {properties: structuredClone(properties)},
    functionality: {properties: structuredClone(properties)},
    environment: {properties: structuredClone(properties)},
  }}};
  delete swagger.components.schemas.service.properties.opslevel_id;
  try {
    fs.writeFileSync(swaggerPath, JSON.stringify(swagger));
    for (let run = 0; run < 2; run++) {
      const result = spawnSync(process.execPath, [path.join(__dirname, "clean-swagger.js"), swaggerPath], {encoding: "utf8"});
      assert.equal(result.status, 0, result.stderr);
    }
    const schemas = JSON.parse(fs.readFileSync(swaggerPath, "utf8")).components.schemas;
    for (const name of ["service", "functionality"]) {
      for (const field of fields) {
        const property = schemas[name].properties[field];
        if (!property) continue;
        assert.equal(property.tf_nullable, true);
        assert.equal(property.tf_computed, true);
        assert.equal((property.description.match(/Omit to preserve/g) || []).length, 1);
      }
      assert.deepEqual(schemas[name].properties.service_now_ci_sys_id, properties.service_now_ci_sys_id);
    }
    assert.equal(schemas.service.properties.opslevel_id, undefined);
    assert.deepEqual(schemas.environment.properties, properties);
  } finally {
    fs.rmSync(directory, {recursive: true, force: true});
  }
});

test("Canvas compatibility normalization preserves #479 and remains idempotent", () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "rootly-clean-swagger-"));
  const swaggerPath = path.join(directory, "swagger.json");
  const channel = {
    type: "object",
    properties: {id: {type: "string"}, name: {type: "string"}},
    required: ["id", "name"],
  };
  const swagger = {
    paths: {},
    components: {schemas: {
      create_slack_canvas_task_params: {properties: {
        channel: structuredClone(channel),
        retry_count: {type: "integer"},
        retry_wait_time: {type: "integer"},
      }},
      update_slack_canvas_task_params: {properties: {
        channel: structuredClone(channel),
        operation: {type: "string", enum: ["insert_at_end", "replace"]},
        section_name: {type: "string"},
        retry_count: {type: "integer"},
        retry_wait_time: {type: "integer"},
      }},
    }},
  };
  try {
    fs.writeFileSync(swaggerPath, JSON.stringify(swagger));
    for (let run = 0; run < 2; run++) {
      const result = spawnSync(process.execPath, [path.join(__dirname, "clean-swagger.js"), swaggerPath], {encoding: "utf8"});
      assert.equal(result.status, 0, result.stderr);
    }
    const cleaned = JSON.parse(fs.readFileSync(swaggerPath, "utf8"));
    for (const action of ["create_slack_canvas", "update_slack_canvas"]) {
      const params = cleaned.components.schemas[`${action}_task_params`].properties;
      const annotated = params.channel.properties.workspace;
      assert.equal(params.channel.tf_nested_object, true);
      assert.equal(annotated.tf_nested_object, true);
      assert.equal(annotated.nullable, true);
      assert.equal(annotated.properties.id.tf_no_liquid, true);
      assert.equal((annotated.description.match(/Typed Go requests/g) || []).length, 1);
      assert.deepEqual([params.retry_count.minimum, params.retry_count.maximum], [0, 4]);
      assert.deepEqual([params.retry_wait_time.minimum, params.retry_wait_time.maximum], [1, 15]);
    }
    const update = cleaned.components.schemas.update_slack_canvas_task_params.properties;
    assert.deepEqual(update.operation.enum, ["insert_at_end", "replace", "managed_sections"]);
    assert.equal(update.section_name, undefined);
  } finally {
    fs.rmSync(directory, {recursive: true, force: true});
  }
});

test("status-page announcement fields match their operation contracts", () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "rootly-clean-swagger-"));
  const swaggerPath = path.join(directory, "swagger.json");
  const swagger = {
    paths: {},
    components: {schemas: {
      status_page_announcement: {properties: {
        user_id: {type: "integer"},
        published_at: {type: "string"},
      }},
      new_status_page_announcement: {properties: {data: {properties: {attributes: {properties: {
        notify_subscribers: {type: "boolean", description: "Notify subscribers"},
      }}}}}},
    }},
  };
  try {
    fs.writeFileSync(swaggerPath, JSON.stringify(swagger));
    const result = spawnSync(process.execPath, [path.join(__dirname, "clean-swagger.js"), swaggerPath], {encoding: "utf8"});
    assert.equal(result.status, 0, result.stderr);
    const properties = JSON.parse(fs.readFileSync(swaggerPath, "utf8"))
      .components.schemas.status_page_announcement.properties;
    assert.deepEqual(properties.notify_subscribers, {
      type: "boolean",
      description: "Notify subscribers",
      default: true,
      tf_create_only: true,
    });
    assert.equal(properties.user_id.tf_computed, true);
    assert.equal(properties.published_at.tf_computed, true);
  } finally {
    fs.rmSync(directory, {recursive: true, force: true});
  }
});

test("required workflow-task properties omitted by OpenAPI are restored", () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "rootly-clean-swagger-"));
  const swaggerPath = path.join(directory, "swagger.json");
  const swagger = {
    paths: {},
    components: {schemas: {
      auto_assign_role_rootly_task_params: {
        type: "object",
        properties: {task_type: {type: "string"}},
        required: ["incident_role_id"],
      },
    }},
  };
  try {
    fs.writeFileSync(swaggerPath, JSON.stringify(swagger));
    const result = spawnSync(process.execPath, [path.join(__dirname, "clean-swagger.js"), swaggerPath], {encoding: "utf8"});
    assert.equal(result.status, 0, result.stderr);
    const property = JSON.parse(fs.readFileSync(swaggerPath, "utf8"))
      .components.schemas.auto_assign_role_rootly_task_params.properties.incident_role_id;
    assert.deepEqual(property, {type: "string", description: "The role id"});
  } finally {
    fs.rmSync(directory, {recursive: true, force: true});
  }
});

test("form set resource type forces replacement and the AI SRE provider can be cleared", () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "rootly-clean-swagger-"));
  const swaggerPath = path.join(directory, "swagger.json");
  const swagger = {paths: {}, components: {schemas: {
    form_set: {properties: {resource_type: {type: "string", enum: ["incident", "problem"], tf_computed: true}}},
    alert_routing_rule: {properties: {ai_sre_provider: {type: "string", enum: ["rootly", "devin"], nullable: true, description: "AI SRE provider. Null disables AI SRE for the rule"}}},
  }}};
  try {
    fs.writeFileSync(swaggerPath, JSON.stringify(swagger));
    for (let run = 0; run < 2; run++) {
      const result = spawnSync(process.execPath, [path.join(__dirname, "clean-swagger.js"), swaggerPath], {encoding: "utf8"});
      assert.equal(result.status, 0, result.stderr);
    }
    const schemas = JSON.parse(fs.readFileSync(swaggerPath, "utf8")).components.schemas;
    assert.equal(schemas.form_set.properties.resource_type.tf_force_new, true);
    const provider = schemas.alert_routing_rule.properties.ai_sre_provider;
    assert.equal(provider.tf_nullable, true);
    assert.equal(provider.tf_computed, true);
    assert.equal((provider.description.match(/set to an empty string to disable/g) || []).length, 1);
  } finally {
    fs.rmSync(directory, {recursive: true, force: true});
  }
});

test("publish incident synced component status keeps the API default", () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "rootly-clean-swagger-"));
  const swaggerPath = path.join(directory, "swagger.json");
  const swagger = {paths: {}, components: {schemas: {
    publish_incident_task_params: {properties: {synced_component_status: {type: "string", enum: ["operational", "degraded_performance"], nullable: true}}},
  }}};
  try {
    fs.writeFileSync(swaggerPath, JSON.stringify(swagger));
    const result = spawnSync(process.execPath, [path.join(__dirname, "clean-swagger.js"), swaggerPath], {encoding: "utf8"});
    assert.equal(result.status, 0, result.stderr);
    const property = JSON.parse(fs.readFileSync(swaggerPath, "utf8"))
      .components.schemas.publish_incident_task_params.properties.synced_component_status;
    assert.equal(property.tf_computed, true);
  } finally {
    fs.rmSync(directory, {recursive: true, force: true});
  }
});

test("Notion page export sections keep their API default in Terraform", () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "rootly-clean-swagger-"));
  const swaggerPath = path.join(directory, "swagger.json");
  const exportSections = () => ({
    include_timeline: {type: "boolean", default: true},
    include_follow_ups: {type: "boolean", default: true},
    show_timeline_as_table: {type: "boolean"},
  });
  const swagger = {paths: {}, components: {schemas: {
    create_notion_page_task_params: {properties: exportSections()},
    update_notion_page_task_params: {properties: exportSections()},
    create_confluence_page_task_params: {properties: exportSections()},
  }}};
  try {
    fs.writeFileSync(swaggerPath, JSON.stringify(swagger));
    const result = spawnSync(process.execPath, [path.join(__dirname, "clean-swagger.js"), swaggerPath], {encoding: "utf8"});
    assert.equal(result.status, 0, result.stderr);
    const schemas = JSON.parse(fs.readFileSync(swaggerPath, "utf8")).components.schemas;
    for (const name of ["create_notion_page_task_params", "update_notion_page_task_params"]) {
      assert.equal(schemas[name].properties.include_timeline.tf_use_default, true);
      assert.equal(schemas[name].properties.include_follow_ups.tf_use_default, true);
      assert.match(schemas[name].properties.include_timeline.description, /Defaults to true/);
      assert.match(schemas[name].properties.include_follow_ups.description, /Defaults to true/);
      assert.equal(schemas[name].properties.show_timeline_as_table.tf_use_default, undefined);
    }
    assert.equal(schemas.create_confluence_page_task_params.properties.include_timeline.tf_use_default, undefined);
  } finally {
    fs.rmSync(directory, {recursive: true, force: true});
  }
});

test("deprecated condition cause has no default and is only sent when configured", () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "rootly-clean-swagger-"));
  const swaggerPath = path.join(directory, "swagger.json");
  const cause = {type: "string", enum: ["ANY", "UNSET"], default: "ANY", description: "[DEPRECATED] Use incident_condition_cause instead"};
  const swagger = {paths: {}, components: {schemas: {
    incident_trigger_params: {properties: {incident_post_mortem_condition_cause: structuredClone(cause)}},
    post_mortem_trigger_params: {properties: {incident_post_mortem_condition_cause: structuredClone(cause)}},
  }}};
  try {
    fs.writeFileSync(swaggerPath, JSON.stringify(swagger));
    for (let run = 0; run < 2; run++) {
      const result = spawnSync(process.execPath, [path.join(__dirname, "clean-swagger.js"), swaggerPath], {encoding: "utf8"});
      assert.equal(result.status, 0, result.stderr);
    }
    const schemas = JSON.parse(fs.readFileSync(swaggerPath, "utf8")).components.schemas;
    for (const name of ["incident_trigger_params", "post_mortem_trigger_params"]) {
      const property = schemas[name].properties.incident_post_mortem_condition_cause;
      assert.equal(property.default, undefined);
      assert.equal(property.deprecated, true);
      assert.equal(property.tf_computed, true);
      assert.equal(property.description, "Use incident_condition_cause instead");
    }
  } finally {
    fs.rmSync(directory, {recursive: true, force: true});
  }
});
