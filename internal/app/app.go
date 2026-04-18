package app

import (
	"context"

	"github.com/martketplace-vkr/media/config"
	"github.com/martketplace-vkr/media/internal/app/cmp/server"
	mediaRepository "github.com/martketplace-vkr/media/internal/repository/pg/media"
	mediaService "github.com/martketplace-vkr/media/internal/service/media"
	mediaTransport "github.com/martketplace-vkr/media/internal/transport/grpc/v1/media"
	"github.com/martketplace-vkr/media/pkg/s3"

	"github.com/martketplace-vkr/pkg/build"
	"github.com/martketplace-vkr/pkg/build/components/pgxsqlxcomponent"
)

func Run(ctx context.Context, cfg *config.Config) error {
	pg := pgxsqlxcomponent.New(cfg.Postgres)

	s3Client, err := s3.New(cfg.S3)
	if err != nil {
		return err
	}

	mediaRepo := mediaRepository.New(pg.DB)
	mediaServ := mediaService.New(s3Client, mediaRepo)
	mediaHandler := mediaTransport.New(mediaServ)

	grpcServer := server.New(
		cfg.Grpc,
		mediaHandler,
	)

	cmps := build.Components{
		pg,
		grpcServer,
	}

	app, err := build.NewApp(cmps)
	if err != nil {
		return err
	}

	return build.Run(ctx, app)
}
