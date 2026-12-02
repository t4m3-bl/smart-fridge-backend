package config

import "time"

type S3Storage struct {
	Endpoint        string `env:"S3_ENDPOINT" validate:"required"`
	Region          string `env:"S3_REGION" validate:"required"`
	Bucket          string `env:"S3_BUCKET" validate:"required"`
	AccessKeyID     string `env:"S3_ACCESS_KEY" validate:"required"`
	SecretAccessKey string `env:"S3_SECRET_KEY" validate:"required"`

	UploadTTL   time.Duration `env:"S3_UPLOAD_TTL" envDefault:"15m" validate:"required,gt=0"`
	DownloadTTL time.Duration `env:"S3_DOWNLOAD_TTL" envDefault:"15m" validate:"required,gt=0"`
	DeleteTTL   time.Duration `env:"S3_DELETE_TTL" envDefault:"15m" validate:"required,gt=0"`
}
