package handler

import (
	"errors"

	pb "github.com/bakhtybayevn/tms/gen/go/shipment/v1"
	"github.com/bakhtybayevn/tms/internal/application/service"
	"github.com/bakhtybayevn/tms/internal/domain/event"
	"github.com/bakhtybayevn/tms/internal/domain/shipment"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// --- Proto -> Domain ---

func createParamsFromProto(req *pb.CreateShipmentRequest) service.CreateParams {
	return service.CreateParams{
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

// --- Domain -> Proto ---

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

func toProtoShipmentList(shipments []*shipment.Shipment) []*pb.Shipment {
	result := make([]*pb.Shipment, len(shipments))
	for i, s := range shipments {
		result[i] = toProtoShipment(s)
	}
	return result
}

func toProtoEventList(events []*event.StatusEvent) []*pb.ShipmentEvent {
	result := make([]*pb.ShipmentEvent, len(events))
	for i, e := range events {
		result[i] = toProtoEvent(e)
	}
	return result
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

// --- Error mapping ---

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
