package media

import (
	"context"
	"errors"

	service "github.com/martketplace-vkr/media/internal/service/media"
	mediapb "github.com/martketplace-vkr/media/pkg/api/grpc/v1/media"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	service *service.Service
	mediapb.UnimplementedMediaServiceServer
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Upload(ctx context.Context, req *mediapb.UploadRequest) (*mediapb.UploadResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	resp, err := h.service.Upload(ctx, service.UploadRequest{
		Filename:    req.GetFilename(),
		ContentType: req.GetContentType(),
		Content:     req.GetContent(),
		Directory:   req.GetDirectory(),
	})
	if err != nil {
		return nil, mapError(err)
	}

	return &mediapb.UploadResponse{
		FileUrl:     resp.FileURL,
		Key:         resp.Key,
		Filename:    resp.Filename,
		ContentType: resp.ContentType,
		Size:        resp.Size,
	}, nil
}

func mapError(err error) error {
	if err == nil {
		return nil
	}

	if _, ok := status.FromError(err); ok {
		return err
	}

	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request was canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	default:
		if err.Error() == "file content is required" {
			return status.Error(codes.InvalidArgument, err.Error())
		}

		return status.Error(codes.Internal, "internal server error")
	}
}
