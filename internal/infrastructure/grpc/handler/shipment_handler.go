package handler

import (
	"context"

	pb "github.com/bakhtybayevn/tms/gen/go/shipment/v1"
	"github.com/bakhtybayevn/tms/internal/application/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ShipmentHandler implements the gRPC ShipmentServiceServer interface.
type ShipmentHandler struct {
	pb.UnimplementedShipmentServiceServer
	svc *service.ShipmentService
}

// NewShipmentHandler creates a new ShipmentHandler.
func NewShipmentHandler(svc *service.ShipmentService) *ShipmentHandler {
	return &ShipmentHandler{svc: svc}
}

func (h *ShipmentHandler) CreateShipment(ctx context.Context, req *pb.CreateShipmentRequest) (*pb.CreateShipmentResponse, error) {
	entity, err := h.svc.CreateShipment(ctx, createParamsFromProto(req))
	if err != nil {
		return nil, mapError(err)
	}
	return &pb.CreateShipmentResponse{Shipment: toProtoShipment(entity)}, nil
}

func (h *ShipmentHandler) GetShipment(ctx context.Context, req *pb.GetShipmentRequest) (*pb.GetShipmentResponse, error) {
	entity, err := h.svc.GetShipment(ctx, req.GetId())
	if err != nil {
		return nil, mapError(err)
	}
	return &pb.GetShipmentResponse{Shipment: toProtoShipment(entity)}, nil
}

func (h *ShipmentHandler) ListShipments(ctx context.Context, req *pb.ListShipmentsRequest) (*pb.ListShipmentsResponse, error) {
	shipments, nextToken, err := h.svc.ListShipments(ctx, int(req.GetPageSize()), req.GetPageToken())
	if err != nil {
		return nil, mapError(err)
	}
	return &pb.ListShipmentsResponse{
		Shipments:     toProtoShipmentList(shipments),
		NextPageToken: nextToken,
	}, nil
}

func (h *ShipmentHandler) AddShipmentEvent(ctx context.Context, req *pb.AddShipmentEventRequest) (*pb.AddShipmentEventResponse, error) {
	domainStatus, err := protoStatusToDomain(req.GetNewStatus())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	evt, err := h.svc.AddShipmentEvent(ctx, req.GetShipmentId(), domainStatus, req.GetNote())
	if err != nil {
		return nil, mapError(err)
	}
	return &pb.AddShipmentEventResponse{Event: toProtoEvent(evt)}, nil
}

func (h *ShipmentHandler) GetShipmentEvents(ctx context.Context, req *pb.GetShipmentEventsRequest) (*pb.GetShipmentEventsResponse, error) {
	events, err := h.svc.GetShipmentEvents(ctx, req.GetShipmentId())
	if err != nil {
		return nil, mapError(err)
	}
	return &pb.GetShipmentEventsResponse{Events: toProtoEventList(events)}, nil
}

func (h *ShipmentHandler) CancelShipment(ctx context.Context, req *pb.CancelShipmentRequest) (*pb.CancelShipmentResponse, error) {
	entity, err := h.svc.CancelShipment(ctx, req.GetId(), req.GetReason())
	if err != nil {
		return nil, mapError(err)
	}
	return &pb.CancelShipmentResponse{Shipment: toProtoShipment(entity)}, nil
}
