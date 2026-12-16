package models

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type AppSettings struct {
	ID                  int64      `json:"id"`
	OnboardedAt         *time.Time `json:"onboarded_at"`
	NamingTemplate      string     `json:"naming_template" db:",default"`
	DefaultScanInterval int        `json:"default_scan_interval" db:",default"`
	AutoLink            bool       `json:"auto_link" db:",default"`
	AutoLinkThreshold   float64    `json:"auto_link_threshold" db:",default"`
	NSFWEnabled         bool       `json:"nsfw_enabled" db:",default"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

func (AppSettings) TableName() string { return "app_settings" }

func Settings(ctx context.Context) (AppSettings, error) {
	settings, err := model.Query[AppSettings]().OrderBy("id").First(ctx)
	if _, missing := errors.AsType[*db.NotFoundError](err); !missing {
		return settings, err
	}

	settings = AppSettings{}

	return settings, model.Create(ctx, &settings)
}

func (s AppSettings) Onboarded() bool { return s.OnboardedAt != nil }

type ProviderCredential struct {
	ID        int64                    `json:"id"`
	Provider  string                   `json:"provider"`
	Enabled   bool                     `json:"enabled" db:",default"`
	Mode      string                   `json:"mode" db:",default"`
	APIKey    *crypt.Encrypted[string] `json:"-"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`
}

func (c ProviderCredential) Key() string {
	if c.APIKey == nil {
		return ""
	}

	return c.APIKey.Value
}
