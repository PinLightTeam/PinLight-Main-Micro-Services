package caseadmin

import (
	"context"

	pb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/moderationadmin"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (h *Handler) GetReportReason(ctx context.Context, req *pb.CatalogItemRequest) (*pb.ReportReason, error) {
	item, err := h.queue.GetReportReason(ctx, uint(req.GetId()))
	if err != nil {
		return nil, h.wrap("GetReportReason", err)
	}
	return reasonToProto(item), nil
}

func (h *Handler) UpdateReportReason(ctx context.Context, req *pb.UpdateReportReasonRequest) (*pb.ReportReason, error) {
	item, err := h.queue.UpdateReportReason(ctx, uint(req.GetId()), req.GetTitle())
	if err != nil {
		return nil, h.wrap("UpdateReportReason", err)
	}
	return reasonToProto(item), nil
}

func (h *Handler) DeleteReportReason(ctx context.Context, req *pb.CatalogItemRequest) (*emptypb.Empty, error) {
	if err := h.queue.DeleteReportReason(ctx, uint(req.GetId())); err != nil {
		return nil, h.wrap("DeleteReportReason", err)
	}
	return &emptypb.Empty{}, nil
}

func (h *Handler) GetVerdictTemplate(ctx context.Context, req *pb.CatalogItemRequest) (*pb.VerdictTemplate, error) {
	item, err := h.queue.GetVerdictTemplate(ctx, uint(req.GetId()))
	if err != nil {
		return nil, h.wrap("GetVerdictTemplate", err)
	}
	return templateToProto(item), nil
}

func (h *Handler) UpdateVerdictTemplate(ctx context.Context, req *pb.UpdateVerdictTemplateRequest) (*pb.VerdictTemplate, error) {
	item, err := h.queue.UpdateVerdictTemplate(ctx, uint(req.GetId()), req.GetTitle(), req.GetText())
	if err != nil {
		return nil, h.wrap("UpdateVerdictTemplate", err)
	}
	return templateToProto(item), nil
}

func (h *Handler) DeleteVerdictTemplate(ctx context.Context, req *pb.CatalogItemRequest) (*emptypb.Empty, error) {
	if err := h.queue.DeleteVerdictTemplate(ctx, uint(req.GetId())); err != nil {
		return nil, h.wrap("DeleteVerdictTemplate", err)
	}
	return &emptypb.Empty{}, nil
}
