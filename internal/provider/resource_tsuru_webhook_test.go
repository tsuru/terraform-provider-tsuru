package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	echo "github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tsuru/go-tsuruclient/pkg/tsuru"
)

func TestAccTsuruWebhook_basic(t *testing.T) {
	fakeServer := echo.New()
	externallyDeleted := false
	fakeServer.POST("/1.6/events/webhooks", func(c echo.Context) error {
		w := tsuru.Webhook{}
		c.Bind(&w)

		if w.Name == "webhook1" {
			assert.Equal(t, "my event", w.Description)
			assert.Equal(t, "myteam", w.TeamOwner)

			assert.Equal(t, []string{
				"target01",
				"target02",
			}, w.EventFilter.TargetTypes)
			assert.Equal(t, []string{
				"targetvalue01",
				"targetvalue02",
			}, w.EventFilter.TargetValues)
			assert.Equal(t, []string{
				"kind_name",
			}, w.EventFilter.KindNames)
			assert.Equal(t, []string{
				"kind_type",
			}, w.EventFilter.KindTypes)
			assert.False(t, w.EventFilter.ErrorOnly)
			assert.True(t, w.EventFilter.SuccessOnly)

			assert.Equal(t, "http://blah.io/webhook", w.Url)
			assert.Equal(t, "http://myproxy.com", w.ProxyUrl)
			assert.Equal(t, map[string][]string{
				"X-Token": {"my-token"},
			}, w.Headers)
			assert.Equal(t, "POST", w.Method)
			assert.Equal(t, "body-test", w.Body)
			assert.True(t, w.Insecure)
		}
		externallyDeleted = false
		return nil
	})
	fakeServer.GET("/1.6/events/webhooks/:name", func(c echo.Context) error {
		name := c.Param("name")

		if name == "webhook1" && !externallyDeleted {

			return c.JSON(http.StatusOK, &tsuru.Webhook{
				Name:        name,
				Description: "my event",
				TeamOwner:   "myteam",

				EventFilter: tsuru.WebhookEventFilter{
					TargetTypes: []string{"target01", "target02"},
					TargetValues: []string{
						"targetvalue01",
						"targetvalue02",
					},
					KindNames: []string{
						"kind_name",
					},
					KindTypes: []string{
						"kind_type",
					},
					ErrorOnly:   false,
					SuccessOnly: true,
				},

				Url:      "http://blah.io/webhook",
				ProxyUrl: "http://myproxy.com",
				Headers: map[string][]string{
					"X-Token": {"my-token"},
				},
				Method:   "POST",
				Body:     "body-test",
				Insecure: true,
			})
		}
		return c.JSON(http.StatusNotFound, map[string]string{"error": "webhook not found"})
	})

	fakeServer.DELETE("/1.6/events/webhooks/:name", func(c echo.Context) error {
		assert.Equal(t, "webhook1", c.Param("name"))
		return c.NoContent(http.StatusNoContent)
	})

	fakeServer.HTTPErrorHandler = func(err error, c echo.Context) {
		t.Errorf("methods=%s, path=%s, err=%s", c.Request().Method, c.Path(), err.Error())
	}
	server := httptest.NewServer(fakeServer)
	os.Setenv("TSURU_TARGET", server.URL)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccTsuruWebhookConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("tsuru_webhook.webhook1", "name", "webhook1"),
					resource.TestCheckResourceAttr("tsuru_webhook.webhook1", "event_filter.0.target_types.0", "target01"),
				),
			},
			{
				PreConfig:          func() { externallyDeleted = true },
				Config:             testAccTsuruWebhookConfig_basic(),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccTsuruWebhookConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccResourceExists("tsuru_webhook.webhook1"),
					resource.TestCheckResourceAttr("tsuru_webhook.webhook1", "name", "webhook1"),
				),
			},
		},
	})
}

func TestResourceTsuruWebhookRead_handlesWebhookGetErrors(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantID     string
		wantErr    bool
	}{
		{
			name:       "missing webhook is removed from state",
			statusCode: http.StatusNotFound,
			wantID:     "",
			wantErr:    false,
		},
		{
			name:       "other API errors are returned",
			statusCode: http.StatusInternalServerError,
			wantID:     "webhook1",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeServer := echo.New()
			fakeServer.GET("/1.6/events/webhooks/:name", func(c echo.Context) error {
				assert.Equal(t, "webhook1", c.Param("name"))
				return c.JSON(tt.statusCode, map[string]string{"error": "webhook error"})
			})
			server := httptest.NewServer(fakeServer)
			defer server.Close()

			d := schema.TestResourceDataRaw(t, resourceTsuruWebhook().Schema, map[string]interface{}{
				"name":        "webhook1",
				"description": "my event",
				"team_owner":  "myteam",
				"url":         "http://blah.io/webhook",
			})
			d.SetId("webhook1")
			meta := &tsuruProvider{
				TsuruClient: tsuru.NewAPIClient(&tsuru.Configuration{
					BasePath:   server.URL,
					HTTPClient: http.DefaultClient,
				}),
			}

			diags := resourceTsuruWebhookRead(context.Background(), d, meta)

			if tt.wantErr {
				require.True(t, diags.HasError(), "expected an error diagnostic, got %v", diags)
			} else {
				require.False(t, diags.HasError(), "unexpected error diagnostics: %v", diags)
				require.Empty(t, diags)
			}
			assert.Equal(t, tt.wantID, d.Id())
		})
	}
}

func testAccTsuruWebhookConfig_basic() string {
	return `
	resource "tsuru_webhook" "webhook1" {
		name        = "webhook1"
		description = "my event"
		team_owner  = "myteam"
	  
		event_filter {
		  target_types = [
			"target01",
			"target02",
		  ]
		  target_values = [
			"targetvalue01",
			"targetvalue02",
		  ]
	  
		  kind_types = [
			"kind_type"
		  ]
	  
		  kind_names = [
			"kind_name"
		  ]
	  
		  error_only   = false
		  success_only = true
		}
	  
		url       = "http://blah.io/webhook"
		proxy_url = "http://myproxy.com"
		headers = {
		  "X-Token" = "my-token"
		}
	  
		method   = "POST"
		body     = "body-test"
		insecure = true
	  }
	  
`
}
