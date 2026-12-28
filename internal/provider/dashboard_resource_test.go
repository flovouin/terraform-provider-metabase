package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestSortDashcards(t *testing.T) {
	tests := []struct {
		name     string
		input    []any
		expected []any
	}{
		{
			name: "sorts by row then col",
			input: []any{
				map[string]any{"card_id": float64(2), "row": float64(1), "col": float64(0)},
				map[string]any{"card_id": float64(1), "row": float64(0), "col": float64(0)},
				map[string]any{"card_id": float64(3), "row": float64(0), "col": float64(5)},
			},
			expected: []any{
				map[string]any{"card_id": float64(1), "row": float64(0), "col": float64(0)},
				map[string]any{"card_id": float64(3), "row": float64(0), "col": float64(5)},
				map[string]any{"card_id": float64(2), "row": float64(1), "col": float64(0)},
			},
		},
		{
			name: "sorts by tab_id first",
			input: []any{
				map[string]any{"card_id": float64(1), "row": float64(0), "col": float64(0), "dashboard_tab_id": float64(2)},
				map[string]any{"card_id": float64(2), "row": float64(0), "col": float64(0), "dashboard_tab_id": float64(1)},
				map[string]any{"card_id": float64(3), "row": float64(1), "col": float64(0), "dashboard_tab_id": float64(1)},
			},
			expected: []any{
				map[string]any{"card_id": float64(2), "row": float64(0), "col": float64(0), "dashboard_tab_id": float64(1)},
				map[string]any{"card_id": float64(3), "row": float64(1), "col": float64(0), "dashboard_tab_id": float64(1)},
				map[string]any{"card_id": float64(1), "row": float64(0), "col": float64(0), "dashboard_tab_id": float64(2)},
			},
		},
		{
			name: "handles null card_id (text cards)",
			input: []any{
				map[string]any{"card_id": nil, "row": float64(5), "col": float64(0)},
				map[string]any{"card_id": float64(1), "row": float64(0), "col": float64(0)},
				map[string]any{"card_id": nil, "row": float64(0), "col": float64(6)},
			},
			expected: []any{
				map[string]any{"card_id": float64(1), "row": float64(0), "col": float64(0)},
				map[string]any{"card_id": nil, "row": float64(0), "col": float64(6)},
				map[string]any{"card_id": nil, "row": float64(5), "col": float64(0)},
			},
		},
		{
			name:     "handles empty slice",
			input:    []any{},
			expected: []any{},
		},
		{
			name: "handles single element",
			input: []any{
				map[string]any{"card_id": float64(1), "row": float64(0), "col": float64(0)},
			},
			expected: []any{
				map[string]any{"card_id": float64(1), "row": float64(0), "col": float64(0)},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy to avoid modifying test data
			input := make([]any, len(tt.input))
			copy(input, tt.input)

			sortDashcards(input)

			if !reflect.DeepEqual(input, tt.expected) {
				t.Errorf("sortDashcards() = %v, want %v", input, tt.expected)
			}
		})
	}
}

func testAccDashboardResource(name string, dashboardName string, description string) string {
	return fmt.Sprintf(`
resource "metabase_dashboard" "%s" {
  name        = "%s"
  description = "%s"

  parameters_json = jsonencode([
    {
      "name": "Month and Year",
      "slug": "month_and_year",
      "id": "fb55bed",
      "type": "date/month-year",
      "sectionId": "date",
      "required": true,
      "default": "2024-02"
    },
    {
      "name": "Text",
      "slug": "text",
      "id": "dac08e9",
      "type": "string/=",
      "sectionId": "string",
      "filteringParameters": [
        "fb55bed"
      ],
    },
    {
      "name": "Text",
      "slug": "text",
      "id": "cba622a",
      "type": "string/=",
      "sectionId": "string",
      "values_query_type": "list",
      "values_source_config": {
        "values": ["foo", "bar"]
      },
      "values_source_type": "static-list"
    }
  ])

  cards_json = jsonencode([
    {
      card_id = null
      col = 0
      row = 0
      size_x = 6
      size_y = 3
      series = []
      visualization_settings = {
        virtual_card = {
          name = null
          display = "text"
          visualization_settings = {}
          dataset_query = {}
          archived = false
        }
        text = "🎉"
      }
      parameter_mappings = []
    },
    {
      card_id = null
      col = 6
      row = 0
      size_x = 6
      size_y = 3
      series = []
      parameter_mappings = []
      visualization_settings = {
        virtual_card = {
          name = null
          display = "text"
          visualization_settings = {}
          dataset_query = {}
          archived = false
        }
        text = "🐶"
      }
    }
  ])
}
`,
		name,
		dashboardName,
		description,
	)
}

func testAccCheckDashboardExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("Failed to find resource %s in state.", resourceName)
		}

		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return err
		}

		response, err := testAccMetabaseClient.GetDashboardWithResponse(context.Background(), id)
		if err != nil {
			return err
		}
		if response.StatusCode() != 200 {
			return fmt.Errorf("Received unexpected response from the Metabase API when getting dashboard.")
		}

		if rs.Primary.Attributes["name"] != response.JSON200.Name {
			return fmt.Errorf("Terraform resource and API response do not match for dashboard name.")
		}

		return nil
	}
}

func testAccCheckDashboardDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "metabase_dashboard" {
			continue
		}

		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return err
		}

		response, err := testAccMetabaseClient.GetDashboardWithResponse(context.Background(), id)
		if err != nil {
			return err
		}
		if response.StatusCode() != 404 && !response.JSON200.Archived {
			return fmt.Errorf("Dashboard %s still exists.", rs.Primary.ID)
		}
	}

	return nil
}

func TestAccDashboardResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDashboardDestroy,
		Steps: []resource.TestStep{
			{
				Config: providerApiKeyConfig + testAccDashboardResource("test", "📈 Dashboard", "📖 Description"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDashboardExists("metabase_dashboard.test"),
					resource.TestCheckResourceAttrSet("metabase_dashboard.test", "id"),
					resource.TestCheckResourceAttr("metabase_dashboard.test", "name", "📈 Dashboard"),
					resource.TestCheckResourceAttr("metabase_dashboard.test", "description", "📖 Description"),
				),
			},
			{
				ResourceName: "metabase_dashboard.test",
				ImportState:  true,
			},
			{
				Config: providerApiKeyConfig + testAccDashboardResource("test", "📉 Updated", "📕 Updated"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("metabase_dashboard.test", "id"),
					resource.TestCheckResourceAttr("metabase_dashboard.test", "name", "📉 Updated"),
					resource.TestCheckResourceAttr("metabase_dashboard.test", "description", "📕 Updated"),
				),
			},
		},
	})
}

func testAccDashboardResourceWithTabs(name string, dashboardName string, description string, extraCard bool) string {
	return testAccDashboardResourceWithTabsAndExtraTab(name, dashboardName, description, extraCard, false)
}

// With extraTab, a third tab (ID 3) is inserted between Tab 1 and Tab 2, with a card of its own.
func testAccDashboardResourceWithTabsAndExtraTab(name string, dashboardName string, description string, extraCard bool, extraTab bool) string {
	extraTabJson := ""
	extraTabCardJson := ""
	if extraTab {
		extraTabJson = `
    {
      "id": 3,
      "name": "Tab 1.5"
    },`
		extraTabCardJson = `
    {
      card_id = null
      col = 0
      row = 0
      size_x = 6
      size_y = 3
      series = []
      parameter_mappings = []
      visualization_settings = {
        virtual_card = {
          name = null
          display = "text"
          visualization_settings = {}
          dataset_query = {}
          archived = false
        }
        text = "Content on Tab 1.5"
      }
      dashboard_tab_id = 3
    },`
	}

	// Extra card for Tab 1 - inserted in sorted position (after Tab 1 col=0, before Tab 2)
	extraCardJson := ""
	if extraCard {
		extraCardJson = `
    {
      card_id = null
      col = 6
      row = 0
      size_x = 6
      size_y = 3
      series = []
      parameter_mappings = []
      visualization_settings = {
        virtual_card = {
          name = null
          display = "text"
          visualization_settings = {}
          dataset_query = {}
          archived = false
        }
        text = "Extra card on Tab 1"
      }
      dashboard_tab_id = 1
    },`
	}

	return fmt.Sprintf(`
resource "metabase_dashboard" "%s" {
  name        = "%s"
  description = "%s"

  tabs_json = jsonencode([
    {
      "id": 1,
      "name": "Tab 1"
    },%s
    {
      "id": 2,
      "name": "Tab 2"
    }
  ])

  cards_json = jsonencode([
    {
      card_id = null
      col = 0
      row = 0
      size_x = 6
      size_y = 3
      series = []
      visualization_settings = {
        virtual_card = {
          name = null
          display = "text"
          visualization_settings = {}
          dataset_query = {}
          archived = false
        }
        text = "Content on Tab 1"
      }
      parameter_mappings = []
      dashboard_tab_id = 1
    },%s%s
    {
      card_id = null
      col = 0
      row = 0
      size_x = 6
      size_y = 3
      series = []
      parameter_mappings = []
      visualization_settings = {
        virtual_card = {
          name = null
          display = "text"
          visualization_settings = {}
          dataset_query = {}
          archived = false
        }
        text = "Content on Tab 2"
      }
      dashboard_tab_id = 2
    }
  ])
}
`,
		name,
		dashboardName,
		description,
		extraTabJson,
		extraCardJson,
		extraTabCardJson,
	)
}

func TestAccDashboardResourceWithTabs(t *testing.T) {
	liveTabIds := map[string]int{}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDashboardDestroy,
		Steps: []resource.TestStep{
			{
				Config: providerApiKeyConfig + testAccDashboardResourceWithTabs("test_tabs", "Dashboard with Tabs", "A dashboard with tabs", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDashboardExists("metabase_dashboard.test_tabs"),
					resource.TestCheckResourceAttrSet("metabase_dashboard.test_tabs", "id"),
					resource.TestCheckResourceAttr("metabase_dashboard.test_tabs", "name", "Dashboard with Tabs"),
					resource.TestCheckResourceAttrSet("metabase_dashboard.test_tabs", "tabs_json"),
					testAccCheckDashboardTabsKeepIds("metabase_dashboard.test_tabs", liveTabIds, []string{"Tab 1", "Tab 2"}),
				),
			},
			{
				ResourceName: "metabase_dashboard.test_tabs",
				ImportState:  true,
			},
			// Update: add an extra card to Tab 1. The existing tabs keep their Metabase IDs.
			{
				Config: providerApiKeyConfig + testAccDashboardResourceWithTabs("test_tabs", "Dashboard with Tabs", "A dashboard with tabs", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDashboardExists("metabase_dashboard.test_tabs"),
					resource.TestCheckResourceAttrSet("metabase_dashboard.test_tabs", "id"),
					resource.TestCheckResourceAttr("metabase_dashboard.test_tabs", "name", "Dashboard with Tabs"),
					resource.TestCheckResourceAttrSet("metabase_dashboard.test_tabs", "tabs_json"),
					testAccCheckDashboardTabsKeepIds("metabase_dashboard.test_tabs", liveTabIds, []string{"Tab 1", "Tab 2"}),
				),
			},
			// Update: insert a tab between the two. The existing tabs still keep their IDs, and every card is on its tab.
			{
				Config: providerApiKeyConfig + testAccDashboardResourceWithTabsAndExtraTab("test_tabs", "Dashboard with Tabs", "A dashboard with tabs", true, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDashboardExists("metabase_dashboard.test_tabs"),
					testAccCheckDashboardTabsKeepIds("metabase_dashboard.test_tabs", liveTabIds, []string{"Tab 1", "Tab 1.5", "Tab 2"}),
					testAccCheckDashboardCardTabs("metabase_dashboard.test_tabs", map[string]string{
						"Content on Tab 1":    "Tab 1",
						"Extra card on Tab 1": "Tab 1",
						"Content on Tab 1.5":  "Tab 1.5",
						"Content on Tab 2":    "Tab 2",
					}),
				),
			},
		},
	})
}

// Reads the dashboard from the Metabase API: tab IDs by name, and the tab name of each text card by its text.
func testAccGetDashboardTabs(s *terraform.State, resourceName string) (map[string]int, []string, map[string]string, error) {
	rs, ok := s.RootModule().Resources[resourceName]
	if !ok {
		return nil, nil, nil, fmt.Errorf("Failed to find resource %s in state.", resourceName)
	}
	id, err := strconv.Atoi(rs.Primary.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	response, err := testAccMetabaseClient.GetDashboardWithResponse(context.Background(), id)
	if err != nil {
		return nil, nil, nil, err
	}
	if response.StatusCode() != 200 {
		return nil, nil, nil, fmt.Errorf("Received unexpected status code %d from the Metabase API when getting dashboard %d.", response.StatusCode(), id)
	}

	var body struct {
		Tabs []struct {
			Id   int    `json:"id"`
			Name string `json:"name"`
		} `json:"tabs"`
		Dashcards []struct {
			DashboardTabId        int            `json:"dashboard_tab_id"`
			VisualizationSettings map[string]any `json:"visualization_settings"`
		} `json:"dashcards"`
	}
	if err := json.Unmarshal(response.Body, &body); err != nil {
		return nil, nil, nil, err
	}

	tabIds := map[string]int{}
	tabNames := map[int]string{}
	order := []string{}
	for _, t := range body.Tabs {
		tabIds[t.Name] = t.Id
		tabNames[t.Id] = t.Name
		order = append(order, t.Name)
	}
	cardTabs := map[string]string{}
	for _, c := range body.Dashcards {
		if text, ok := c.VisualizationSettings["text"].(string); ok {
			cardTabs[text] = tabNames[c.DashboardTabId]
		}
	}
	return tabIds, order, cardTabs, nil
}

// Checks the dashboard has exactly the given tabs, in that order, and that every tab already seen in `known` kept its
// Metabase ID. New tabs are added to `known`.
func testAccCheckDashboardTabsKeepIds(resourceName string, known map[string]int, expectedOrder []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		tabIds, order, _, err := testAccGetDashboardTabs(s, resourceName)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(order, expectedOrder) {
			return fmt.Errorf("Expected tabs %v, got %v.", expectedOrder, order)
		}
		for name, id := range tabIds {
			if previous, ok := known[name]; ok && previous != id {
				return fmt.Errorf("Tab %q was recreated: ID %d became %d.", name, previous, id)
			}
			known[name] = id
		}
		return nil
	}
}

// Checks each text card (by its text) is on the expected tab (by its name).
func testAccCheckDashboardCardTabs(resourceName string, expected map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		_, _, cardTabs, err := testAccGetDashboardTabs(s, resourceName)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(cardTabs, expected) {
			return fmt.Errorf("Expected cards on tabs %v, got %v.", expected, cardTabs)
		}
		return nil
	}
}

func TestMakeLiveTabIdsFromRawBody(t *testing.T) {
	body := []byte(`{"tabs": [{"id": 49, "name": "Summary"}, {"id": 50, "name": "Commands"}]}`)

	got, diags := makeLiveTabIdsFromRawBody(body, types.StringValue(`[{"id": 20, "name": "Summary"}, {"id": 22, "name": "Commands"}, {"id": 24, "name": "Coins"}]`))
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if want := map[int]int{20: 49, 22: 50}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	got, diags = makeLiveTabIdsFromRawBody(body, types.StringNull())
	if diags.HasError() || len(got) != 0 {
		t.Errorf("no tabs in state: got %v, %v", got, diags)
	}

	got, diags = makeLiveTabIdsFromRawBody([]byte(`{"tabs": []}`), types.StringValue(`[{"id": 1, "name": "Tab"}]`))
	if diags.HasError() || len(got) != 0 {
		t.Errorf("no tabs in Metabase: got %v, %v", got, diags)
	}
}

func TestMakeTabsAndCardsFromModelKeepLiveTabIds(t *testing.T) {
	live := map[int]int{1: 49, 2: 50}

	tabs, diags := makeTabsFromModel(types.StringValue(`[{"id": 1, "name": "A"}, {"id": 3, "name": "New"}, {"id": 2, "name": "B"}]`), live)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	gotTabIds := []any{}
	for _, tab := range tabs {
		gotTabIds = append(gotTabIds, tab["id"])
	}
	if want := []any{49, -3, 50}; !reflect.DeepEqual(gotTabIds, want) {
		t.Errorf("tab ids: got %v, want %v", gotTabIds, want)
	}

	cards, diags := makeCardsFromModel(types.StringValue(`[{"dashboard_tab_id": 2}, {"dashboard_tab_id": 3}, {"card_id": 7}]`), live)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if cards[0]["dashboard_tab_id"] != 50 || cards[1]["dashboard_tab_id"] != -3 {
		t.Errorf("card tab ids: got %v, %v", cards[0]["dashboard_tab_id"], cards[1]["dashboard_tab_id"])
	}
	if _, ok := cards[2]["dashboard_tab_id"]; ok {
		t.Errorf("tabless card got a tab id: %v", cards[2])
	}

	// On create there are no live tabs: every ID is negated, as before.
	tabs, _ = makeTabsFromModel(types.StringValue(`[{"id": 1, "name": "A"}]`), nil)
	if tabs[0]["id"] != -1 {
		t.Errorf("create: got %v, want -1", tabs[0]["id"])
	}
}

func TestUpdateTabsFromRawBodyKeepsFormatting(t *testing.T) {
	body := []byte(`{"tabs": [{"id": 49, "name": "A", "position": 0}, {"id": 50, "name": "B", "position": 1}]}`)

	// The same tabs, formatted by hand rather than by `jsonencode`: `tabs_json` should be left untouched.
	formatted := `[
  { "id": 1, "name": "A" },
  { "id": 2, "name": "B" }
]`
	data := DashboardResourceModel{TabsJson: types.StringValue(formatted)}
	mapping, diags := updateTabsFromRawBody(body, &data)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if want := map[int]int{49: 1, 50: 2}; !reflect.DeepEqual(mapping, want) {
		t.Errorf("mapping: got %v, want %v", mapping, want)
	}
	if got := data.TabsJson.ValueString(); got != formatted {
		t.Errorf("tabs_json was rewritten: got %q, want %q", got, formatted)
	}

	// A tab renamed in Metabase is still a difference, reported with the user-provided IDs.
	data = DashboardResourceModel{TabsJson: types.StringValue(`[{ "id": 1, "name": "A" }, { "id": 2, "name": "Old" }]`)}
	if _, diags = updateTabsFromRawBody(body, &data); diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if got, want := data.TabsJson.ValueString(), `[{"id":1,"name":"A"},{"id":2,"name":"B"}]`; got != want {
		t.Errorf("renamed tab: got %q, want %q", got, want)
	}
}

func testAccDashboardResourceWithInlineParameters(name string, description string) string {
	return fmt.Sprintf(`
resource "metabase_dashboard" "%[1]s" {
  name        = "Dashboard with inline parameters"
  description = "%[2]s"

  parameters_json = jsonencode([
    { id = "aaaa1111", name = "Header", slug = "header", type = "string/=", sectionId = "string" },
    { id = "bbbb2222", name = "Inline", slug = "inline", type = "string/=", sectionId = "string" },
  ])

  tabs_json = jsonencode([{ id = 1, name = "Tab 1" }])

  cards_json = jsonencode([
    for i, inline in [["bbbb2222"], null] : merge(
      {
        card_id            = null
        dashboard_tab_id   = 1
        col                = i * 6
        row                = 0
        size_x             = 6
        size_y             = 3
        series             = []
        parameter_mappings = []
        visualization_settings = {
          virtual_card = {
            name                   = null
            display                = "text"
            visualization_settings = {}
            dataset_query          = {}
            archived               = false
          }
          text = "Card ${i}"
        }
      },
      inline == null ? {} : { inline_parameters = inline },
    )
  ])
}
`,
		name,
		description,
	)
}

// Checks the parameters of the dashboard in Metabase, and the ones displayed on its cards.
func testAccCheckDashboardParameters(resourceName string, expectedParameters []string, expectedInline []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("Failed to find resource %s in state.", resourceName)
		}
		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return err
		}
		response, err := testAccMetabaseClient.GetDashboardWithResponse(context.Background(), id)
		if err != nil {
			return err
		}
		if response.StatusCode() != 200 {
			return fmt.Errorf("Received unexpected status code %d from the Metabase API when getting dashboard %d.", response.StatusCode(), id)
		}

		var body struct {
			Parameters []struct {
				Id string `json:"id"`
			} `json:"parameters"`
			Dashcards []struct {
				InlineParameters []string `json:"inline_parameters"`
			} `json:"dashcards"`
		}
		if err := json.Unmarshal(response.Body, &body); err != nil {
			return err
		}

		parameters := []string{}
		for _, p := range body.Parameters {
			parameters = append(parameters, p.Id)
		}
		inline := []string{}
		for _, c := range body.Dashcards {
			inline = append(inline, c.InlineParameters...)
		}
		if !reflect.DeepEqual(parameters, expectedParameters) {
			return fmt.Errorf("Expected parameters %v, got %v.", expectedParameters, parameters)
		}
		if !reflect.DeepEqual(inline, expectedInline) {
			return fmt.Errorf("Expected inline parameters %v, got %v.", expectedInline, inline)
		}
		return nil
	}
}

func TestAccDashboardResourceWithInlineParameters(t *testing.T) {
	check := testAccCheckDashboardParameters("metabase_dashboard.test_inline", []string{"aaaa1111", "bbbb2222"}, []string{"bbbb2222"})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDashboardDestroy,
		Steps: []resource.TestStep{
			{
				Config: providerApiKeyConfig + testAccDashboardResourceWithInlineParameters("test_inline", "Before"),
				Check:  check,
			},
			// Update: the cards are replaced, but the parameter displayed on one of them is kept.
			{
				Config: providerApiKeyConfig + testAccDashboardResourceWithInlineParameters("test_inline", "After"),
				Check:  check,
			},
		},
	})
}

func TestUpdateCardsFromRawBodyInlineParameters(t *testing.T) {
	// Metabase returns an empty list for every card without inline parameters.
	body := []byte(`{"dashcards": [
		{"id": 10, "card_id": 1, "row": 0, "col": 0, "inline_parameters": ["abc"]},
		{"id": 11, "card_id": 2, "row": 0, "col": 6, "inline_parameters": []},
		{"id": 12, "card_id": 3, "row": 0, "col": 12, "inline_parameters": null}
	]}`)

	for name, cards := range map[string]string{
		"attribute omitted": `[{"card_id": 1, "row": 0, "col": 0, "inline_parameters": ["abc"]}, {"card_id": 2, "row": 0, "col": 6}, {"card_id": 3, "row": 0, "col": 12}]`,
		"attribute empty":   `[{"card_id": 1, "row": 0, "col": 0, "inline_parameters": ["abc"]}, {"card_id": 2, "row": 0, "col": 6, "inline_parameters": []}, {"card_id": 3, "row": 0, "col": 12, "inline_parameters": []}]`,
	} {
		data := DashboardResourceModel{CardsJson: types.StringValue(cards)}
		if diags := updateCardsFromRawBody(body, &data, nil); diags.HasError() {
			t.Fatalf("%s: unexpected error: %v", name, diags)
		}
		if got := data.CardsJson.ValueString(); got != cards {
			t.Errorf("%s: cards_json was rewritten: got %s", name, got)
		}
	}

	// An inline parameter removed in Metabase is a difference.
	data := DashboardResourceModel{CardsJson: types.StringValue(`[{"card_id": 1, "row": 0, "col": 0, "inline_parameters": ["abc"]}]`)}
	if diags := updateCardsFromRawBody([]byte(`{"dashcards": [{"card_id": 1, "row": 0, "col": 0, "inline_parameters": []}]}`), &data, nil); diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if got, want := data.CardsJson.ValueString(), `[{"card_id":1,"col":0,"row":0}]`; got != want {
		t.Errorf("removed inline parameter: got %s, want %s", got, want)
	}
}
