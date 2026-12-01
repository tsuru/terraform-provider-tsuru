// Copyright 2021 tsuru authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package provider

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceTsuruApplicationGrant() *schema.Resource {
	return &schema.Resource{
		Description:   "Tsuru Application Access Grant",
		CreateContext: resourceTsuruApplicationGrantCreate,
		ReadContext:   resourceTsuruApplicationGrantRead,
		DeleteContext: resourceTsuruApplicationGrantDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			Update: schema.DefaultTimeout(60 * time.Minute),
			Delete: schema.DefaultTimeout(60 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"app": {
				Type:        schema.TypeString,
				Description: "Application name",
				Required:    true,
				ForceNew:    true,
			},
			"team": {
				Type:        schema.TypeString,
				Description: "Teams to grant access to the app",
				Required:    true,
				ForceNew:    true,
			},
		},
	}
}

func resourceTsuruApplicationGrantCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	provider := meta.(*tsuruProvider)

	app := d.Get("app").(string)
	team := d.Get("team").(string)

	err := tsuruRetry(ctx, d, schema.TimeoutCreate, func() error {
		response, err := provider.TsuruClient.AppApi.AppTeamGrant(ctx, app, team)
		// ignore teams already granted for this app
		if response != nil && response.StatusCode == http.StatusConflict {
			return nil
		}
		if err != nil {
			return fmt.Errorf("unable to add team grant: %w", err)
		}
		return nil
	})
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(createID([]string{app, team}))

	return resourceTsuruApplicationGrantRead(ctx, d, meta)
}

func resourceTsuruApplicationGrantRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	provider := meta.(*tsuruProvider)

	parts, err := IDtoParts(d.Id(), 2)
	if err != nil {
		return diag.FromErr(err)
	}
	appName := parts[0]
	team := parts[1]

	app, _, err := provider.TsuruClient.AppApi.AppGet(ctx, appName)
	if err != nil {
		if isNotFoundError(err) {
			d.SetId("")
			return nil
		}
		return diag.Errorf("unable to get app %s: %v", appName, err)
	}

	for _, t := range app.Teams {
		if t == team {
			d.Set("app", appName)
			d.Set("team", t)
			return nil
		}
	}

	d.SetId("")
	return nil
}

func resourceTsuruApplicationGrantDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	provider := meta.(*tsuruProvider)

	app := d.Get("app").(string)
	team := d.Get("team").(string)

	err := tsuruRetry(ctx, d, schema.TimeoutDelete, func() error {
		_, err := provider.TsuruClient.AppApi.AppTeamRevoke(ctx, app, team)
		if err != nil {
			return fmt.Errorf("unable to revoke team grant: %w", err)
		}
		return nil
	})
	if err != nil {
		return diag.FromErr(err)
	}

	return nil
}
