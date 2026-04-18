package config

import (
	"github.com/martketplace-vkr/media/pkg/s3"
	"github.com/martketplace-vkr/pkg/build/components/pgxsqlxcomponent"
	"github.com/martketplace-vkr/pkg/server/grpc"
)

type Config struct {
	Grpc     grpc.Config             `validate:"required"`
	Postgres pgxsqlxcomponent.Config `validate:"required"`
	S3       s3.Config               `validate:"required"`
}
