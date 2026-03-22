package handler

import (
	"context"
	"errors"

	pb "github.com/bakhtybayevn/tms/gen/go/shipment/v1"
	"github.com/bakhtybayevn/tms/internal/application/service"
	"github.com/bakhtybayevn/tms/internal/domain/event"
	"github.com/bakhtybayevn/tms/internal/domain/shipment"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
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
	params := service.CreateParams{
		ReferenceNumber: req.GetReferenceNumber(),
		Origin:          req.GetOrigin(),
		Destination:     req.GetDestination(),
		DriverName:      req.GetDriverName(),
		DriverPhone:     req.GetDriverPhone(),
		DriverLicense:   req.GetDriverLicense(),
		UnitNumber:      req.GetUnitNumber(),
		UnitType:        req.GetUnitType(),
		ShipmentAmount:  req.GetShipmentAmount(),
		DriverRevenue:   req.GetDriverRevenue(),
	}

	entity, err := h.svc.CreateShipment(ctx, params)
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

	pbShipments := make([]*pb.Shipment, len(shipments))
	for i, s := range shipments {
		pbShipments[i] = toProtoShipment(s)
	}

	return &pb.ListShipmentsResponse{
		Shipments:     pbShipments,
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

	pbEvents := make([]*pb.ShipmentEvent, len(events))
	for i, e := range events {
		pbEvents[i] = toProtoEvent(e)
	}

	return &pb.GetShipmentEventsResponse{Events: pbEvents}, nil
}

func (h *ShipmentHandler) CancelShipment(ctx context.Context, req *pb.CancelShipmentRequest) (*pb.CancelShipmentResponse, error) {
	entity, err := h.svc.CancelShipment(ctx, req.GetId(), req.GetReason())
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.CancelShipmentResponse{Shipment: toProtoShipment(entity)}, nil
}

// --- Mapping helpers ---

func toProtoShipment(s *shipment.Shipment) *pb.Shipment {
	return &pb.Shipment{
		Id:              s.ID,
		ReferenceNumber: s.ReferenceNumber,
		Origin:          s.Origin,
		Destination:     s.Destination,
		CurrentStatus:   domainStatusToProto(s.CurrentStatus),
		DriverName:      s.DriverName,
		DriverPhone:     s.DriverPhone,
		DriverLicense:   s.DriverLicense,
		UnitNumber:      s.UnitNumber,
		UnitType:        s.UnitType,
		ShipmentAmount:  s.Margin.ShipmentAmount,
		DriverRevenue:   s.Margin.DriverRevenue,
		Margin:          s.Margin.Value(),
		CreatedAt:       timestamppb.New(s.CreatedAt),
		UpdatedAt:       timestamppb.New(s.UpdatedAt),
	}
}

func toProtoEvent(e *event.StatusEvent) *pb.ShipmentEvent {
	return &pb.ShipmentEvent{
		Id:         e.ID,
		ShipmentId: e.ShipmentID,
		Status:     domainStatusToProto(e.Status),
		Note:       e.Note,
		OccurredAt: timestamppb.New(e.OccurredAt),
	}
}

func domainStatusToProto(s shipment.Status) pb.ShipmentStatus {
	switch s {
	case shipment.StatusPending:
		return pb.ShipmentStatus_SHIPMENT_STATUS_PENDING
	case shipment.StatusPickedUp:
		return pb.ShipmentStatus_SHIPMENT_STATUS_PICKED_UP
	case shipment.StatusInTransit:
		return pb.ShipmentStatus_SHIPMENT_STATUS_IN_TRANSIT
	case shipment.StatusDelivered:
		return pb.ShipmentStatus_SHIPMENT_STATUS_DELIVERED
	case shipment.StatusCancelled:
		return pb.ShipmentStatus_SHIPMENT_STATUS_CANCELLED
	default:
		return pb.ShipmentStatus_SHIPMENT_STATUS_UNSPECIFIED
	}
}

func protoStatusToDomain(s pb.ShipmentStatus) (shipment.Status, error) {
	switch s {
	case pb.ShipmentStatus_SHIPMENT_STATUS_PENDING:
		return shipment.StatusPending, nil
	case pb.ShipmentStatus_SHIPMENT_STATUS_PICKED_UP:
		return shipment.StatusPickedUp, nil
	case pb.ShipmentStatus_SHIPMENT_STATUS_IN_TRANSIT:
		return shipment.StatusInTransit, nil
	case pb.ShipmentStatus_SHIPMENT_STATUS_DELIVERED:
		return shipment.StatusDelivered, nil
	case pb.ShipmentStatus_SHIPMENT_STATUS_CANCELLED:
		return shipment.StatusCancelled, nil
	default:
		return 0, errors.New("unspecified or unknown status")
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, shipment.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, shipment.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, shipment.ErrInvalidTransition):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, shipment.ErrValidation):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
