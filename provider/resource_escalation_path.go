// Hand-maintained: escalation_path is excluded from codegen (see tools/generate.js)
// because of custom ForceNew, expanded rule_type/operator enums, and processTimeBlocks logic.

package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
	"github.com/rootlyhq/terraform-provider-rootly/v5/tools"
)

func resourceEscalationPath() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceEscalationPathCreate,
		ReadContext:   resourceEscalationPathRead,
		UpdateContext: resourceEscalationPathUpdate,
		DeleteContext: resourceEscalationPathDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{

			"name": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    false,
				Required:    true,
				Optional:    false,
				ForceNew:    false,
				Description: "The name of the escalation path",
			},

			"default": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "Whether this escalation path is the default path. Value must be one of true or false",
			},

			"notification_type": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				ForceNew:    false,
				Description: "Notification rule type",
			},

			"path_type": &schema.Schema{
				Type:         schema.TypeString,
				Default:      "escalation",
				Required:     false,
				Optional:     true,
				ForceNew:     true,
				Description:  "The type of escalation path. Cannot be changed after creation.. Value must be one of `escalation`, `deferral`.",
				ValidateFunc: validation.StringInSlice([]string{"escalation", "deferral"}, false),
			},

			"after_deferral_behavior": &schema.Schema{
				Type:         schema.TypeString,
				Computed:     true,
				Required:     false,
				Optional:     true,
				ForceNew:     false,
				Description:  "What happens after a deferral path finishes. Required for deferral paths.. Value must be one of `re_evaluate`, `execute_path`.",
				ValidateFunc: validation.StringInSlice([]string{"re_evaluate", "execute_path"}, false),
			},

			"after_deferral_path_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				ForceNew:    false,
				Description: "The escalation path to execute after this deferral path when after_deferral_behavior is execute_path.",
			},

			"escalation_policy_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				ForceNew:    true,
				Description: "The ID of the escalation policy",
			},

			"match_mode": &schema.Schema{
				Type:         schema.TypeString,
				Default:      "match-all-rules",
				Required:     false,
				Optional:     true,
				ForceNew:     false,
				Description:  "How path rules are matched.. Value must be one of `match-all-rules`, `match-any-rule`.",
				ValidateFunc: validation.StringInSlice([]string{"match-all-rules", "match-any-rule"}, false),
			},

			"position": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				ForceNew:    false,
				Description: "The position of this path in the paths for this EP.",
			},

			"repeat": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "Whether this path should be repeated until someone acknowledges the alert. Value must be one of true or false",
			},

			"repeat_count": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				ForceNew:    false,
				Description: "The number of times this path will be executed until someone acknowledges the alert",
			},

			"initial_delay": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				ForceNew:    false,
				Description: "Initial delay for escalation path in minutes. Maximum 1 week (10080).",
			},

			"retrigger_timeout_minutes": &schema.Schema{
				Type:         schema.TypeInt,
				Required:     false,
				Optional:     true,
				ForceNew:     false,
				Description:  "Re-trigger acknowledged alerts on this path after N minutes; null inherits the urgency/workspace default, negative = never.",
				ValidateFunc: validation.IntInSlice([]int{-1, 10, 20, 30, 40, 50, 60, 90, 120, 180, 240, 300, 360, 720, 1440}),
			},

			"rules": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         false,
				Required:         false,
				Optional:         true,
				Description:      "Escalation path rules",
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Elem: &schema.Resource{
					Schema: escalationPathConditionSchema(),
				},
			},

			"notification_type_rules": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    false,
				Required:    false,
				Optional:    true,
				MaxItems:    10,
				Description: "Rules deciding whether an alert pages audible or quiet, evaluated in order — the first matching rule's notification_type wins, otherwise notification_type_fallback applies. When present, the path's notification_type is aligned to notification_type_fallback. Only available when notification type conditions are enabled for the team. Maximum of 10 rules.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"notification_type": &schema.Schema{
							Type:         schema.TypeString,
							Default:      "audible",
							Required:     false,
							Optional:     true,
							ForceNew:     false,
							Description:  "Outcome when this rule matches. Value must be one of `audible`, `quiet`.",
							ValidateFunc: validation.StringInSlice([]string{"audible", "quiet"}, false),
						},

						"match_mode": &schema.Schema{
							Type:         schema.TypeString,
							Default:      "match-all-rules",
							Required:     false,
							Optional:     true,
							ForceNew:     false,
							Description:  "Whether all or any of the rule's conditions must match. Value must be one of `match-all-rules`, `match-any-rule`.",
							ValidateFunc: validation.StringInSlice([]string{"match-all-rules", "match-any-rule"}, false),
						},

						"conditions": &schema.Schema{
							Type:             schema.TypeList,
							Computed:         false,
							Required:         true,
							Optional:         false,
							MinItems:         1,
							MaxItems:         5,
							Description:      "Conditions combined per match_mode, at least one per rule. A deferral_window condition matches when the alert falls inside its time blocks. Maximum of 5 conditions.",
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Elem: &schema.Resource{
								Schema: escalationPathConditionSchema(),
							},
						},
					},
				},
			},

			"notification_type_fallback": &schema.Schema{
				Type:         schema.TypeString,
				Computed:     true,
				Required:     false,
				Optional:     true,
				ForceNew:     false,
				Description:  "Paged when no notification type rule matches. Considered only when notification_type_rules are present — the path's notification_type is aligned to it; without rules it is aligned to notification_type instead. Only available when notification type conditions are enabled for the team. Value must be one of `audible`, `quiet`.",
				ValidateFunc: validation.StringInSlice([]string{"audible", "quiet"}, false),
			},

			"time_restriction_time_zone": &schema.Schema{
				Type:         schema.TypeString,
				Default:      "International Date Line West",
				Required:     false,
				Optional:     true,
				ForceNew:     false,
				Description:  "Time zone used for time restrictions.. Value must be one of `International Date Line West`, `Etc/GMT+12`, `American Samoa`, `Pacific/Pago_Pago`, `Midway Island`, `Pacific/Midway`, `Hawaii`, `Pacific/Honolulu`, `Alaska`, `America/Juneau`, `Pacific Time (US & Canada)`, `America/Los_Angeles`, `Tijuana`, `America/Tijuana`, `Arizona`, `America/Phoenix`, `Mazatlan`, `America/Mazatlan`, `Mountain Time (US & Canada)`, `America/Denver`, `Central America`, `America/Guatemala`, `Central Time (US & Canada)`, `America/Chicago`, `Chihuahua`, `America/Chihuahua`, `Guadalajara`, `America/Mexico_City`, `Mexico City`, `America/Mexico_City`, `Monterrey`, `America/Monterrey`, `Saskatchewan`, `America/Regina`, `Bogota`, `America/Bogota`, `Eastern Time (US & Canada)`, `America/New_York`, `Indiana (East)`, `America/Indiana/Indianapolis`, `Lima`, `America/Lima`, `Quito`, `America/Lima`, `Atlantic Time (Canada)`, `America/Halifax`, `Caracas`, `America/Caracas`, `Georgetown`, `America/Guyana`, `La Paz`, `America/La_Paz`, `Puerto Rico`, `America/Puerto_Rico`, `Santiago`, `America/Santiago`, `Newfoundland`, `America/St_Johns`, `Brasilia`, `America/Sao_Paulo`, `Buenos Aires`, `America/Argentina/Buenos_Aires`, `Montevideo`, `America/Montevideo`, `Greenland`, `America/Godthab`, `Mid-Atlantic`, `Atlantic/South_Georgia`, `Azores`, `Atlantic/Azores`, `Cape Verde Is.`, `Atlantic/Cape_Verde`, `Casablanca`, `Africa/Casablanca`, `Dublin`, `Europe/Dublin`, `Edinburgh`, `Europe/London`, `Lisbon`, `Europe/Lisbon`, `London`, `Europe/London`, `Monrovia`, `Africa/Monrovia`, `UTC`, `Etc/UTC`, `Amsterdam`, `Europe/Amsterdam`, `Belgrade`, `Europe/Belgrade`, `Berlin`, `Europe/Berlin`, `Bern`, `Europe/Zurich`, `Bratislava`, `Europe/Bratislava`, `Brussels`, `Europe/Brussels`, `Budapest`, `Europe/Budapest`, `Copenhagen`, `Europe/Copenhagen`, `Ljubljana`, `Europe/Ljubljana`, `Madrid`, `Europe/Madrid`, `Paris`, `Europe/Paris`, `Prague`, `Europe/Prague`, `Rome`, `Europe/Rome`, `Sarajevo`, `Europe/Sarajevo`, `Skopje`, `Europe/Skopje`, `Stockholm`, `Europe/Stockholm`, `Vienna`, `Europe/Vienna`, `Warsaw`, `Europe/Warsaw`, `West Central Africa`, `Africa/Algiers`, `Zagreb`, `Europe/Zagreb`, `Zurich`, `Europe/Zurich`, `Athens`, `Europe/Athens`, `Bucharest`, `Europe/Bucharest`, `Cairo`, `Africa/Cairo`, `Harare`, `Africa/Harare`, `Helsinki`, `Europe/Helsinki`, `Jerusalem`, `Asia/Jerusalem`, `Kaliningrad`, `Europe/Kaliningrad`, `Kyiv`, `Europe/Kiev`, `Pretoria`, `Africa/Johannesburg`, `Riga`, `Europe/Riga`, `Sofia`, `Europe/Sofia`, `Tallinn`, `Europe/Tallinn`, `Vilnius`, `Europe/Vilnius`, `Baghdad`, `Asia/Baghdad`, `Istanbul`, `Europe/Istanbul`, `Kuwait`, `Asia/Kuwait`, `Minsk`, `Europe/Minsk`, `Moscow`, `Europe/Moscow`, `Nairobi`, `Africa/Nairobi`, `Riyadh`, `Asia/Riyadh`, `St. Petersburg`, `Europe/Moscow`, `Volgograd`, `Europe/Volgograd`, `Tehran`, `Asia/Tehran`, `Abu Dhabi`, `Asia/Muscat`, `Baku`, `Asia/Baku`, `Muscat`, `Asia/Muscat`, `Samara`, `Europe/Samara`, `Tbilisi`, `Asia/Tbilisi`, `Yerevan`, `Asia/Yerevan`, `Kabul`, `Asia/Kabul`, `Almaty`, `Asia/Almaty`, `Astana`, `Asia/Almaty`, `Ekaterinburg`, `Asia/Yekaterinburg`, `Islamabad`, `Asia/Karachi`, `Karachi`, `Asia/Karachi`, `Tashkent`, `Asia/Tashkent`, `Chennai`, `Asia/Kolkata`, `Kolkata`, `Asia/Kolkata`, `Mumbai`, `Asia/Kolkata`, `New Delhi`, `Asia/Kolkata`, `Sri Jayawardenepura`, `Asia/Colombo`, `Kathmandu`, `Asia/Kathmandu`, `Dhaka`, `Asia/Dhaka`, `Urumqi`, `Asia/Urumqi`, `Rangoon`, `Asia/Rangoon`, `Bangkok`, `Asia/Bangkok`, `Hanoi`, `Asia/Bangkok`, `Jakarta`, `Asia/Jakarta`, `Krasnoyarsk`, `Asia/Krasnoyarsk`, `Novosibirsk`, `Asia/Novosibirsk`, `Beijing`, `Asia/Shanghai`, `Chongqing`, `Asia/Chongqing`, `Hong Kong`, `Asia/Hong_Kong`, `Irkutsk`, `Asia/Irkutsk`, `Kuala Lumpur`, `Asia/Kuala_Lumpur`, `Perth`, `Australia/Perth`, `Singapore`, `Asia/Singapore`, `Taipei`, `Asia/Taipei`, `Ulaanbaatar`, `Asia/Ulaanbaatar`, `Osaka`, `Asia/Tokyo`, `Sapporo`, `Asia/Tokyo`, `Seoul`, `Asia/Seoul`, `Tokyo`, `Asia/Tokyo`, `Yakutsk`, `Asia/Yakutsk`, `Adelaide`, `Australia/Adelaide`, `Darwin`, `Australia/Darwin`, `Brisbane`, `Australia/Brisbane`, `Canberra`, `Australia/Canberra`, `Guam`, `Pacific/Guam`, `Hobart`, `Australia/Hobart`, `Melbourne`, `Australia/Melbourne`, `Port Moresby`, `Pacific/Port_Moresby`, `Sydney`, `Australia/Sydney`, `Vladivostok`, `Asia/Vladivostok`, `Magadan`, `Asia/Magadan`, `New Caledonia`, `Pacific/Noumea`, `Solomon Is.`, `Pacific/Guadalcanal`, `Srednekolymsk`, `Asia/Srednekolymsk`, `Auckland`, `Pacific/Auckland`, `Fiji`, `Pacific/Fiji`, `Kamchatka`, `Asia/Kamchatka`, `Marshall Is.`, `Pacific/Majuro`, `Wellington`, `Pacific/Auckland`, `Chatham Is.`, `Pacific/Chatham`, `Nuku'alofa`, `Pacific/Tongatapu`, `Samoa`, `Pacific/Apia`, `Tokelau Is.`, `Pacific/Fakaofo`.",
				ValidateFunc: validation.StringInSlice([]string{"International Date Line West", "Etc/GMT+12", "American Samoa", "Pacific/Pago_Pago", "Midway Island", "Pacific/Midway", "Hawaii", "Pacific/Honolulu", "Alaska", "America/Juneau", "Pacific Time (US & Canada)", "America/Los_Angeles", "Tijuana", "America/Tijuana", "Arizona", "America/Phoenix", "Mazatlan", "America/Mazatlan", "Mountain Time (US & Canada)", "America/Denver", "Central America", "America/Guatemala", "Central Time (US & Canada)", "America/Chicago", "Chihuahua", "America/Chihuahua", "Guadalajara", "America/Mexico_City", "Mexico City", "America/Mexico_City", "Monterrey", "America/Monterrey", "Saskatchewan", "America/Regina", "Bogota", "America/Bogota", "Eastern Time (US & Canada)", "America/New_York", "Indiana (East)", "America/Indiana/Indianapolis", "Lima", "America/Lima", "Quito", "America/Lima", "Atlantic Time (Canada)", "America/Halifax", "Caracas", "America/Caracas", "Georgetown", "America/Guyana", "La Paz", "America/La_Paz", "Puerto Rico", "America/Puerto_Rico", "Santiago", "America/Santiago", "Newfoundland", "America/St_Johns", "Brasilia", "America/Sao_Paulo", "Buenos Aires", "America/Argentina/Buenos_Aires", "Montevideo", "America/Montevideo", "Greenland", "America/Godthab", "Mid-Atlantic", "Atlantic/South_Georgia", "Azores", "Atlantic/Azores", "Cape Verde Is.", "Atlantic/Cape_Verde", "Casablanca", "Africa/Casablanca", "Dublin", "Europe/Dublin", "Edinburgh", "Europe/London", "Lisbon", "Europe/Lisbon", "London", "Europe/London", "Monrovia", "Africa/Monrovia", "UTC", "Etc/UTC", "Amsterdam", "Europe/Amsterdam", "Belgrade", "Europe/Belgrade", "Berlin", "Europe/Berlin", "Bern", "Europe/Zurich", "Bratislava", "Europe/Bratislava", "Brussels", "Europe/Brussels", "Budapest", "Europe/Budapest", "Copenhagen", "Europe/Copenhagen", "Ljubljana", "Europe/Ljubljana", "Madrid", "Europe/Madrid", "Paris", "Europe/Paris", "Prague", "Europe/Prague", "Rome", "Europe/Rome", "Sarajevo", "Europe/Sarajevo", "Skopje", "Europe/Skopje", "Stockholm", "Europe/Stockholm", "Vienna", "Europe/Vienna", "Warsaw", "Europe/Warsaw", "West Central Africa", "Africa/Algiers", "Zagreb", "Europe/Zagreb", "Zurich", "Europe/Zurich", "Athens", "Europe/Athens", "Bucharest", "Europe/Bucharest", "Cairo", "Africa/Cairo", "Harare", "Africa/Harare", "Helsinki", "Europe/Helsinki", "Jerusalem", "Asia/Jerusalem", "Kaliningrad", "Europe/Kaliningrad", "Kyiv", "Europe/Kiev", "Pretoria", "Africa/Johannesburg", "Riga", "Europe/Riga", "Sofia", "Europe/Sofia", "Tallinn", "Europe/Tallinn", "Vilnius", "Europe/Vilnius", "Baghdad", "Asia/Baghdad", "Istanbul", "Europe/Istanbul", "Kuwait", "Asia/Kuwait", "Minsk", "Europe/Minsk", "Moscow", "Europe/Moscow", "Nairobi", "Africa/Nairobi", "Riyadh", "Asia/Riyadh", "St. Petersburg", "Europe/Moscow", "Volgograd", "Europe/Volgograd", "Tehran", "Asia/Tehran", "Abu Dhabi", "Asia/Muscat", "Baku", "Asia/Baku", "Muscat", "Asia/Muscat", "Samara", "Europe/Samara", "Tbilisi", "Asia/Tbilisi", "Yerevan", "Asia/Yerevan", "Kabul", "Asia/Kabul", "Almaty", "Asia/Almaty", "Astana", "Asia/Almaty", "Ekaterinburg", "Asia/Yekaterinburg", "Islamabad", "Asia/Karachi", "Karachi", "Asia/Karachi", "Tashkent", "Asia/Tashkent", "Chennai", "Asia/Kolkata", "Kolkata", "Asia/Kolkata", "Mumbai", "Asia/Kolkata", "New Delhi", "Asia/Kolkata", "Sri Jayawardenepura", "Asia/Colombo", "Kathmandu", "Asia/Kathmandu", "Dhaka", "Asia/Dhaka", "Urumqi", "Asia/Urumqi", "Rangoon", "Asia/Rangoon", "Bangkok", "Asia/Bangkok", "Hanoi", "Asia/Bangkok", "Jakarta", "Asia/Jakarta", "Krasnoyarsk", "Asia/Krasnoyarsk", "Novosibirsk", "Asia/Novosibirsk", "Beijing", "Asia/Shanghai", "Chongqing", "Asia/Chongqing", "Hong Kong", "Asia/Hong_Kong", "Irkutsk", "Asia/Irkutsk", "Kuala Lumpur", "Asia/Kuala_Lumpur", "Perth", "Australia/Perth", "Singapore", "Asia/Singapore", "Taipei", "Asia/Taipei", "Ulaanbaatar", "Asia/Ulaanbaatar", "Osaka", "Asia/Tokyo", "Sapporo", "Asia/Tokyo", "Seoul", "Asia/Seoul", "Tokyo", "Asia/Tokyo", "Yakutsk", "Asia/Yakutsk", "Adelaide", "Australia/Adelaide", "Darwin", "Australia/Darwin", "Brisbane", "Australia/Brisbane", "Canberra", "Australia/Canberra", "Guam", "Pacific/Guam", "Hobart", "Australia/Hobart", "Melbourne", "Australia/Melbourne", "Port Moresby", "Pacific/Port_Moresby", "Sydney", "Australia/Sydney", "Vladivostok", "Asia/Vladivostok", "Magadan", "Asia/Magadan", "New Caledonia", "Pacific/Noumea", "Solomon Is.", "Pacific/Guadalcanal", "Srednekolymsk", "Asia/Srednekolymsk", "Auckland", "Pacific/Auckland", "Fiji", "Pacific/Fiji", "Kamchatka", "Asia/Kamchatka", "Marshall Is.", "Pacific/Majuro", "Wellington", "Pacific/Auckland", "Chatham Is.", "Pacific/Chatham", "Nuku'alofa", "Pacific/Tongatapu", "Samoa", "Pacific/Apia", "Tokelau Is.", "Pacific/Fakaofo"}, false),
			},

			"time_restrictions": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         false,
				Required:         false,
				Optional:         true,
				Description:      "If time restrictions are set, alerts will follow this path when they arrive within the specified time ranges and meet the rules.",
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"start_day": &schema.Schema{
							Type:         schema.TypeString,
							Default:      "monday",
							Required:     false,
							Optional:     true,
							ForceNew:     false,
							Description:  "Value must be one of `monday`, `tuesday`, `wednesday`, `thursday`, `friday`, `saturday`, `sunday`.",
							ValidateFunc: validation.StringInSlice([]string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}, false),
						},

						"start_time": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							ForceNew:    false,
							Description: "Formatted as HH:MM",
						},

						"end_day": &schema.Schema{
							Type:         schema.TypeString,
							Default:      "monday",
							Required:     false,
							Optional:     true,
							ForceNew:     false,
							Description:  "Value must be one of `monday`, `tuesday`, `wednesday`, `thursday`, `friday`, `saturday`, `sunday`.",
							ValidateFunc: validation.StringInSlice([]string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}, false),
						},

						"end_time": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							ForceNew:    false,
							Description: "Formatted as HH:MM",
						},
					},
				},
			},
		},
	}
}

func escalationPathConditionSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{

		"rule_type": &schema.Schema{
			Type:         schema.TypeString,
			Computed:     true,
			Required:     false,
			Optional:     true,
			ForceNew:     false,
			Description:  "The type of the escalation path rule. Value must be one of `alert_urgency`, `working_hour`, `json_path`, `field`, `service`, `deferral_window`, `source`, `related_incidents`.",
			ValidateFunc: validation.StringInSlice([]string{"alert_urgency", "working_hour", "json_path", "field", "service", "deferral_window", "source", "related_incidents"}, false),
		},

		"urgency_ids": &schema.Schema{
			Type: schema.TypeList,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
			DiffSuppressFunc: tools.EqualIgnoringOrder,
			Computed:         false,
			Required:         false,
			Optional:         true,
			Description:      "Alert urgency ids for which this escalation path should be used",
		},

		"within_working_hour": &schema.Schema{
			Type:        schema.TypeBool,
			Computed:    true,
			Required:    false,
			Optional:    true,
			Description: "Whether the escalation path should be used within working hours. Value must be one of true or false",
		},

		"json_path": &schema.Schema{
			Type:        schema.TypeString,
			Computed:    true,
			Required:    false,
			Optional:    true,
			ForceNew:    false,
			Description: "JSON path to extract value from payload",
		},

		"operator": &schema.Schema{
			Type:         schema.TypeString,
			Computed:     true,
			Required:     false,
			Optional:     true,
			ForceNew:     false,
			Description:  "How the value should be matched. For `json_path` rule type: `is`, `is_not`, `contains`, `does_not_contain`. For `field` rule type: `is`, `is_not`, `contains`, `does_not_contain`, `is_one_of`, `is_not_one_of`, `is_empty`, `is_not_empty`, `contains_key`, `does_not_contain_key`, `starts_with`, `does_not_start_with`, `matches`, `does_not_match`. For `source` rule type: `is`, `is_not`, `is_one_of`, `is_not_one_of`. For `related_incidents` rule type: `is_set`, `is_not_set`.",
			ValidateFunc: validation.StringInSlice([]string{"is", "is_not", "contains", "does_not_contain", "is_one_of", "is_not_one_of", "is_empty", "is_not_empty", "contains_key", "does_not_contain_key", "starts_with", "does_not_start_with", "matches", "does_not_match", "is_set", "is_not_set"}, false),
		},

		"value": &schema.Schema{
			Type:        schema.TypeString,
			Computed:    true,
			Required:    false,
			Optional:    true,
			ForceNew:    false,
			Description: "Value with which JSON path value should be matched",
		},

		"fieldable_type": &schema.Schema{
			Type:         schema.TypeString,
			Computed:     true,
			Required:     false,
			Optional:     true,
			ForceNew:     false,
			Description:  "The type of the fieldable. Only used with `field` rule type. Value must be one of `AlertField`.",
			ValidateFunc: validation.StringInSlice([]string{"AlertField"}, false),
		},

		"fieldable_id": &schema.Schema{
			Type:        schema.TypeString,
			Computed:    true,
			Required:    false,
			Optional:    true,
			ForceNew:    false,
			Description: "The ID of the alert field. Only used with `field` rule type.",
		},

		"values": &schema.Schema{
			Type: schema.TypeList,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
			DiffSuppressFunc: tools.EqualIgnoringOrder,
			Computed:         false,
			Required:         false,
			Optional:         true,
			Description:      "Values to match against. Used with `field` and `source` rule types.",
		},

		"service_ids": &schema.Schema{
			Type: schema.TypeList,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
			DiffSuppressFunc: tools.EqualIgnoringOrder,
			Computed:         false,
			Required:         false,
			Optional:         true,
			Description:      "Service ids for which this escalation path should be used. Only used with `service` rule type.",
		},

		"time_zone": &schema.Schema{
			Type:         schema.TypeString,
			Computed:     true,
			Required:     false,
			Optional:     true,
			ForceNew:     false,
			Description:  "Time zone for the deferral window (IANA format, e.g. `America/New_York`). Only used with `deferral_window` rule type.",
			ValidateFunc: validation.StringInSlice(IANATimeZones, false),
		},

		"time_blocks": &schema.Schema{
			Type:             schema.TypeList,
			Computed:         false,
			Required:         false,
			Optional:         true,
			Description:      "Time windows during which alerts are deferred. Only used with `deferral_window` rule type.",
			DiffSuppressFunc: tools.EqualIgnoringOrder,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"monday": &schema.Schema{
						Type:        schema.TypeBool,
						Default:     false,
						Optional:    true,
						Description: "Whether the time block applies on Monday",
					},
					"tuesday": &schema.Schema{
						Type:        schema.TypeBool,
						Default:     false,
						Optional:    true,
						Description: "Whether the time block applies on Tuesday",
					},
					"wednesday": &schema.Schema{
						Type:        schema.TypeBool,
						Default:     false,
						Optional:    true,
						Description: "Whether the time block applies on Wednesday",
					},
					"thursday": &schema.Schema{
						Type:        schema.TypeBool,
						Default:     false,
						Optional:    true,
						Description: "Whether the time block applies on Thursday",
					},
					"friday": &schema.Schema{
						Type:        schema.TypeBool,
						Default:     false,
						Optional:    true,
						Description: "Whether the time block applies on Friday",
					},
					"saturday": &schema.Schema{
						Type:        schema.TypeBool,
						Default:     false,
						Optional:    true,
						Description: "Whether the time block applies on Saturday",
					},
					"sunday": &schema.Schema{
						Type:        schema.TypeBool,
						Default:     false,
						Optional:    true,
						Description: "Whether the time block applies on Sunday",
					},
					"start_time": &schema.Schema{
						Type:        schema.TypeString,
						Computed:    true,
						Optional:    true,
						Description: "Formatted as HH:MM",
					},
					"end_time": &schema.Schema{
						Type:        schema.TypeString,
						Computed:    true,
						Optional:    true,
						Description: "Formatted as HH:MM",
					},
					"all_day": &schema.Schema{
						Type:        schema.TypeBool,
						Default:     false,
						Optional:    true,
						Description: "Whether this time block covers the entire day",
					},
					"position": &schema.Schema{
						Type:        schema.TypeInt,
						Computed:    true,
						Required:    false,
						Optional:    true,
						ForceNew:    false,
						Description: "Position of the time block",
					},
				},
			},
		},
	}
}

func resourceEscalationPathCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)

	tflog.Trace(ctx, fmt.Sprintf("Creating EscalationPath"))

	s := &client.EscalationPath{}

	if value, ok := d.GetOkExists("name"); ok {
		s.Name = value.(string)
	}
	if value, ok := d.GetOkExists("default"); ok {
		s.Default = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("notification_type"); ok {
		s.NotificationType = value.(string)
	}
	if value, ok := d.GetOkExists("path_type"); ok {
		s.PathType = value.(string)
	}
	if value, ok := d.GetOkExists("after_deferral_behavior"); ok {
		s.AfterDeferralBehavior = value.(string)
	}
	if value, ok := d.GetOkExists("after_deferral_path_id"); ok {
		s.AfterDeferralPathId = value.(string)
	}
	if value, ok := d.GetOkExists("escalation_policy_id"); ok {
		s.EscalationPolicyId = value.(string)
	}
	if value, ok := d.GetOkExists("match_mode"); ok {
		s.MatchMode = value.(string)
	}
	if value, ok := d.GetOkExists("position"); ok {
		s.Position = value.(int)
	}
	if value, ok := d.GetOkExists("repeat"); ok {
		s.Repeat = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("repeat_count"); ok {
		s.RepeatCount = value.(int)
	}
	if value, ok := d.GetOkExists("initial_delay"); ok {
		s.InitialDelay = value.(int)
	}
	// Pointer client field without omitempty: a nil pointer serializes as
	// an explicit null, so take nullness from the raw config — an absent
	// attribute reads as the zero value in state, which GetOkExists
	// cannot distinguish from a configured 0.
	if rawConfig := d.GetRawConfig(); !rawConfig.IsNull() {
		if attr := rawConfig.GetAttr("retrigger_timeout_minutes"); !attr.IsNull() && attr.IsKnown() {
			s.RetriggerTimeoutMinutes = tools.Int(d.Get("retrigger_timeout_minutes").(int))
		}
	}
	if value, ok := d.GetOkExists("rules"); ok {
		s.Rules = value.([]interface{})
	}
	if value, ok := d.GetOkExists("notification_type_rules"); ok {
		s.NotificationTypeRules = value.([]interface{})
	}
	if value, ok := d.GetOkExists("notification_type_fallback"); ok {
		s.NotificationTypeFallback = value.(string)
	}
	if value, ok := d.GetOkExists("time_restriction_time_zone"); ok {
		s.TimeRestrictionTimeZone = value.(string)
	}
	if value, ok := d.GetOkExists("time_restrictions"); ok {
		s.TimeRestrictions = value.([]interface{})
	}

	res, err := c.CreateEscalationPath(s)
	if err != nil {
		return diag.Errorf("Error creating escalation_path: %s", err.Error())
	}

	d.SetId(res.ID)
	tflog.Trace(ctx, fmt.Sprintf("created a escalation_path resource: %s", d.Id()))

	return resourceEscalationPathRead(ctx, d, meta)
}

func resourceEscalationPathRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading EscalationPath: %s", d.Id()))

	item, err := c.GetEscalationPath(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("EscalationPath (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}

		return diag.Errorf("Error reading escalation_path: %s", d.Id())
	}

	d.Set("name", item.Name)
	d.Set("default", item.Default)
	d.Set("notification_type", item.NotificationType)
	d.Set("path_type", item.PathType)
	d.Set("after_deferral_behavior", item.AfterDeferralBehavior)
	d.Set("after_deferral_path_id", item.AfterDeferralPathId)
	d.Set("escalation_policy_id", item.EscalationPolicyId)
	d.Set("match_mode", item.MatchMode)
	d.Set("position", item.Position)
	d.Set("repeat", item.Repeat)
	d.Set("repeat_count", item.RepeatCount)
	d.Set("initial_delay", item.InitialDelay)
	d.Set("retrigger_timeout_minutes", item.RetriggerTimeoutMinutes)

	if item.Rules != nil {
		processed_items_rules := make([]map[string]interface{}, 0)

		for _, c := range item.Rules {
			if rawItem, ok := c.(map[string]interface{}); ok {
				processed_items_rules = append(processed_items_rules, processEscalationPathCondition(rawItem))
			}
		}

		processed_items_rules = matchRulesOrder(d, processed_items_rules)

		if configRules, ok := d.GetOk("rules"); ok {
			if configList, ok := configRules.([]interface{}); ok {
				for i, rule := range processed_items_rules {
					if tb, ok := rule["time_blocks"].([]map[string]interface{}); ok && len(tb) > 1 {
						processed_items_rules[i]["time_blocks"] = matchTimeBlocksOrder(configList, i, tb)
					}
				}
			}
		}

		d.Set("rules", processed_items_rules)
	} else {
		d.Set("rules", nil)
	}

	if item.NotificationTypeRules != nil {
		d.Set("notification_type_rules", processEscalationPathNotificationTypeRules(item.NotificationTypeRules))
	} else {
		d.Set("notification_type_rules", nil)
	}

	d.Set("notification_type_fallback", item.NotificationTypeFallback)

	d.Set("time_restriction_time_zone", item.TimeRestrictionTimeZone)

	if item.TimeRestrictions != nil {
		processed_items_time_restrictions := make([]map[string]interface{}, 0)

		for _, c := range item.TimeRestrictions {
			if rawItem, ok := c.(map[string]interface{}); ok {
				// Create a new map with only the fields defined in the schema
				processed_item_time_restrictions := map[string]interface{}{
					"start_day":  rawItem["start_day"],
					"start_time": rawItem["start_time"],
					"end_day":    rawItem["end_day"],
					"end_time":   rawItem["end_time"],
				}
				processed_items_time_restrictions = append(processed_items_time_restrictions, processed_item_time_restrictions)
			}
		}

		d.Set("time_restrictions", processed_items_time_restrictions)
	} else {
		d.Set("time_restrictions", nil)
	}

	return nil
}

func resourceEscalationPathUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Updating EscalationPath: %s", d.Id()))

	s := &client.EscalationPath{}

	if d.HasChange("name") {
		s.Name = d.Get("name").(string)
	}
	if d.HasChange("default") {
		s.Default = tools.Bool(d.Get("default").(bool))
	}
	if d.HasChange("notification_type") {
		s.NotificationType = d.Get("notification_type").(string)
	}
	if d.HasChange("path_type") {
		s.PathType = d.Get("path_type").(string)
	}
	if d.HasChange("after_deferral_behavior") {
		s.AfterDeferralBehavior = d.Get("after_deferral_behavior").(string)
	}
	if d.HasChange("after_deferral_path_id") {
		s.AfterDeferralPathId = d.Get("after_deferral_path_id").(string)
	}
	if d.HasChange("escalation_policy_id") {
		s.EscalationPolicyId = d.Get("escalation_policy_id").(string)
	}
	if d.HasChange("match_mode") {
		s.MatchMode = d.Get("match_mode").(string)
	}
	if d.HasChange("position") {
		s.Position = d.Get("position").(int)
	}
	if d.HasChange("repeat") {
		s.Repeat = tools.Bool(d.Get("repeat").(bool))
	}
	if d.HasChange("repeat_count") {
		s.RepeatCount = d.Get("repeat_count").(int)
	}
	// InitialDelay is a non-pointer int without omitempty on client.EscalationPath,
	// so always send the current value to avoid resetting it to 0 on unrelated updates.
	s.InitialDelay = d.Get("initial_delay").(int)
	// Pointer client field without omitempty: a nil pointer serializes as
	// an explicit null, so take nullness from the raw config — an absent
	// attribute reads as the zero value in state, which GetOkExists
	// cannot distinguish from a configured 0.
	if rawConfig := d.GetRawConfig(); !rawConfig.IsNull() {
		if attr := rawConfig.GetAttr("retrigger_timeout_minutes"); !attr.IsNull() && attr.IsKnown() {
			s.RetriggerTimeoutMinutes = tools.Int(d.Get("retrigger_timeout_minutes").(int))
		}
	}

	if d.HasChange("rules") {
		if value, ok := d.GetOk("rules"); value != nil && ok {
			s.Rules = value.([]interface{})
		} else {
			s.Rules = []interface{}{}
		}
	}

	if d.HasChange("notification_type_rules") {
		if value, ok := d.GetOk("notification_type_rules"); value != nil && ok {
			s.NotificationTypeRules = value.([]interface{})
		} else {
			s.NotificationTypeRules = []interface{}{}
		}
	}

	if d.HasChange("notification_type_fallback") {
		s.NotificationTypeFallback = d.Get("notification_type_fallback").(string)
	}

	if d.HasChange("time_restriction_time_zone") {
		s.TimeRestrictionTimeZone = d.Get("time_restriction_time_zone").(string)
	}

	if d.HasChange("time_restrictions") {
		if value, ok := d.GetOk("time_restrictions"); value != nil && ok {
			s.TimeRestrictions = value.([]interface{})
		} else {
			s.TimeRestrictions = []interface{}{}
		}
	}

	_, err := c.UpdateEscalationPath(d.Id(), s)
	if err != nil {
		return diag.Errorf("Error updating escalation_path: %s", err.Error())
	}

	return resourceEscalationPathRead(ctx, d, meta)
}

func resourceEscalationPathDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Deleting EscalationPath: %s", d.Id()))

	err := c.DeleteEscalationPath(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream.
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("EscalationPath (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error deleting escalation_path: %s", err.Error())
	}

	d.SetId("")

	return nil
}

func processEscalationPathNotificationTypeRules(rawRules []interface{}) []map[string]interface{} {
	processed := make([]map[string]interface{}, 0, len(rawRules))
	for _, rule := range rawRules {
		rawRule, ok := rule.(map[string]interface{})
		if !ok {
			continue
		}

		conditions := make([]map[string]interface{}, 0)
		if rawConditions, ok := rawRule["conditions"].([]interface{}); ok {
			for _, condition := range rawConditions {
				if rawCondition, ok := condition.(map[string]interface{}); ok {
					conditions = append(conditions, processEscalationPathCondition(rawCondition))
				}
			}
		}

		processed = append(processed, map[string]interface{}{
			"notification_type": rawRule["notification_type"],
			"match_mode":        rawRule["match_mode"],
			"conditions":        conditions,
		})
	}
	return processed
}

func processEscalationPathCondition(rawItem map[string]interface{}) map[string]interface{} {
	// Create a new map with only the fields defined in the schema
	processed := map[string]interface{}{
		"rule_type":           rawItem["rule_type"],
		"within_working_hour": rawItem["within_working_hour"],
		"json_path":           rawItem["json_path"],
		"operator":            rawItem["operator"],
		"value":               rawItem["value"],
		"fieldable_type":      rawItem["fieldable_type"],
		"fieldable_id":        rawItem["fieldable_id"],
		"time_zone":           rawItem["time_zone"],
	}
	if v := nilIfEmpty(rawItem["urgency_ids"]); v != nil {
		processed["urgency_ids"] = v
	}
	if v := nilIfEmpty(rawItem["values"]); v != nil {
		processed["values"] = v
	}
	if v := nilIfEmpty(rawItem["service_ids"]); v != nil {
		processed["service_ids"] = v
	}
	if tb := processTimeBlocks(rawItem["time_blocks"]); tb != nil {
		processed["time_blocks"] = tb
	}
	return processed
}

func nilIfEmpty(v interface{}) interface{} {
	if v == nil {
		return nil
	}
	if arr, ok := v.([]interface{}); ok && len(arr) == 0 {
		return nil
	}
	return v
}

// matchRulesOrder reorders API rules to match the config order so that
// TypeList doesn't detect a spurious diff when the API returns rules in
// a different order than the config defines them.
func matchRulesOrder(d *schema.ResourceData, apiRules []map[string]interface{}) []map[string]interface{} {
	configRules, ok := d.GetOk("rules")
	if !ok {
		return apiRules
	}
	configList, ok := configRules.([]interface{})
	if !ok || len(configList) == 0 {
		return apiRules
	}

	result := make([]map[string]interface{}, 0, len(apiRules))
	used := make([]bool, len(apiRules))

	for _, cfgRaw := range configList {
		cfgRule, ok := cfgRaw.(map[string]interface{})
		if !ok {
			continue
		}
		cfgType, _ := cfgRule["rule_type"].(string)
		for i, apiRule := range apiRules {
			if used[i] {
				continue
			}
			apiType, _ := apiRule["rule_type"].(string)
			if apiType == cfgType {
				result = append(result, apiRule)
				used[i] = true
				break
			}
		}
	}

	for i, apiRule := range apiRules {
		if !used[i] {
			result = append(result, apiRule)
		}
	}

	return result
}

// matchTimeBlocksOrder reorders API time_blocks to match config order.
// Uses position field if available, falls back to matching by all_day value.
func matchTimeBlocksOrder(configRules []interface{}, ruleIdx int, apiBlocks []map[string]interface{}) []map[string]interface{} {
	if ruleIdx >= len(configRules) {
		return apiBlocks
	}
	cfgRule, ok := configRules[ruleIdx].(map[string]interface{})
	if !ok {
		return apiBlocks
	}
	cfgBlocks, ok := cfgRule["time_blocks"].([]interface{})
	if !ok || len(cfgBlocks) == 0 {
		return apiBlocks
	}

	result := make([]map[string]interface{}, 0, len(apiBlocks))
	used := make([]bool, len(apiBlocks))

	for _, cbRaw := range cfgBlocks {
		cb, ok := cbRaw.(map[string]interface{})
		if !ok {
			continue
		}
		for i, ab := range apiBlocks {
			if used[i] {
				continue
			}
			if fmt.Sprintf("%v", ab["all_day"]) == fmt.Sprintf("%v", cb["all_day"]) {
				result = append(result, ab)
				used[i] = true
				break
			}
		}
	}

	for i, ab := range apiBlocks {
		if !used[i] {
			result = append(result, ab)
		}
	}

	return result
}

func processTimeBlocks(raw interface{}) []map[string]interface{} {
	if raw == nil {
		return nil
	}
	rawSlice, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	result := make([]map[string]interface{}, 0, len(rawSlice))
	for _, item := range rawSlice {
		if m, ok := item.(map[string]interface{}); ok {
			result = append(result, map[string]interface{}{
				"monday":     m["monday"],
				"tuesday":    m["tuesday"],
				"wednesday":  m["wednesday"],
				"thursday":   m["thursday"],
				"friday":     m["friday"],
				"saturday":   m["saturday"],
				"sunday":     m["sunday"],
				"start_time": m["start_time"],
				"end_time":   m["end_time"],
				"all_day":    m["all_day"],
				"position":   m["position"],
			})
		}
	}
	return result
}
