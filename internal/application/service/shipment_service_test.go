package service

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/bakhtybayevn/tms/internal/domain/event"
	"github.com/bakhtybayevn/tms/internal/domain/shipment"
)

// --- Mock implementations ---

type mockShipmentRepo struct {
	shipments map[string]*shipment.Shipment
	byRef     map[string]*shipment.Shipment
}

func newMockShipmentRepo() *mockShipmentRepo {
	return &mockShipmentRepo{
		shipments: make(map[string]*shipment.Shipment),
		byRef:     make(map[string]*shipment.Shipment),
	}
}

func (m *mockShipmentRepo) Create(_ context.Context, s *shipment.Shipment) error {
	m.shipments[s.ID] = s
	m.byRef[s.ReferenceNumber] = s
	return nil
}

func (m *mockShipmentRepo) GetByID(_ context.Context, id string) (*shipment.Shipment, error) {
	return m.shipments[id], nil
}

func (m *mockShipmentRepo) GetByReferenceNumber(_ context.Context, ref string) (*shipment.Shipment, error) {
	return m.byRef[ref], nil
}

func (m *mockShipmentRepo) Update(_ context.Context, s *shipment.Shipment) error {
	m.shipments[s.ID] = s
	return nil
}

func (m *mockShipmentRepo) List(_ context.Context, pageSize int, cursor string) ([]*shipment.Shipment, string, error) {
	var result []*shipment.Shipment
	pastCursor := cursor == ""
	for _, s := range m.shipments {
		if !pastCursor {
			if s.ID == cursor {
				pastCursor = true
			}
			continue
		}
		result = append(result, s)
		if len(result) >= pageSize {
			break
		}
	}
	nextCursor := ""
	if len(result) == pageSize {
		nextCursor = result[len(result)-1].ID
	}
	return result, nextCursor, nil
}

type mockEventRepo struct {
	events map[string][]*event.StatusEvent
}

func newMockEventRepo() *mockEventRepo {
	return &mockEventRepo{events: make(map[string][]*event.StatusEvent)}
}

func (m *mockEventRepo) Create(_ context.Context, e *event.StatusEvent) error {
	m.events[e.ShipmentID] = append(m.events[e.ShipmentID], e)
	return nil
}

func (m *mockEventRepo) ListByShipmentID(_ context.Context, shipmentID string) ([]*event.StatusEvent, error) {
	return m.events[shipmentID], nil
}

type mockPublisher struct{}

func (m *mockPublisher) PublishStatusChanged(_ context.Context, _ *event.StatusEvent) error {
	return nil
}

// --- Helper ---

func newTestService() (*ShipmentService, *mockShipmentRepo, *mockEventRepo) {
	sr := newMockShipmentRepo()
	er := newMockEventRepo()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	svc := NewShipmentService(sr, er, &mockPublisher{}, logger, 5*time.Second)
	return svc, sr, er
}

func validCreateParams() CreateParams {
	return CreateParams{
		ReferenceNumber: "SH-001",
		Origin:          "Moscow",
		Destination:     "Saint Petersburg",
		DriverName:      "Ivan Ivanov",
		DriverPhone:     "+7-999-123-4567",
		DriverLicense:   "DL-12345",
		UnitNumber:      "UNIT-001",
		UnitType:        "truck",
		ShipmentAmount:  1000.0,
		DriverRevenue:   700.0,
	}
}

// --- Tests ---

func TestCreateShipment_Success(t *testing.T) {
	svc, sr, er := newTestService()
	ctx := context.Background()

	s, err := svc.CreateShipment(ctx, validCreateParams())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.ID == "" {
		t.Error("expected non-empty ID")
	}
	if s.CurrentStatus != shipment.StatusPending {
		t.Errorf("expected pending status, got %s", s.CurrentStatus)
	}

	// Verify persisted
	if sr.shipments[s.ID] == nil {
		t.Error("shipment not found in repository")
	}

	// Verify initial event created
	events := er.events[s.ID]
	if len(events) != 1 {
		t.Fatalf("expected 1 initial event, got %d", len(events))
	}
	if events[0].Status != shipment.StatusPending {
		t.Errorf("expected pending event, got %s", events[0].Status)
	}
}

func TestCreateShipment_DuplicateReference(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	_, err := svc.CreateShipment(ctx, validCreateParams())
	if err != nil {
		t.Fatalf("unexpected error on first create: %v", err)
	}

	_, err = svc.CreateShipment(ctx, validCreateParams())
	if err == nil {
		t.Fatal("expected error for duplicate reference")
	}
	if !errors.Is(err, shipment.ErrAlreadyExists) {
		t.Errorf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestCreateShipment_ValidationError(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	params := validCreateParams()
	params.ReferenceNumber = ""
	_, err := svc.CreateShipment(ctx, params)
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !errors.Is(err, shipment.ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestGetShipment_Success(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	created, _ := svc.CreateShipment(ctx, validCreateParams())
	got, err := svc.GetShipment(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("expected ID %s, got %s", created.ID, got.ID)
	}
}

func TestGetShipment_NotFound(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	_, err := svc.GetShipment(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent shipment")
	}
	if !errors.Is(err, shipment.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestAddShipmentEvent_ValidTransition(t *testing.T) {
	svc, _, er := newTestService()
	ctx := context.Background()

	created, _ := svc.CreateShipment(ctx, validCreateParams())
	evt, err := svc.AddShipmentEvent(ctx, created.ID, shipment.StatusPickedUp, "Driver picked up")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if evt.Status != shipment.StatusPickedUp {
		t.Errorf("expected picked_up, got %s", evt.Status)
	}

	// Verify 2 events total (initial + picked_up)
	events := er.events[created.ID]
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
}

func TestAddShipmentEvent_InvalidTransition(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	created, _ := svc.CreateShipment(ctx, validCreateParams())
	_, err := svc.AddShipmentEvent(ctx, created.ID, shipment.StatusDelivered, "Skip to delivered")
	if err == nil {
		t.Fatal("expected error for invalid transition")
	}
	if !errors.Is(err, shipment.ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestAddShipmentEvent_ShipmentNotFound(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	_, err := svc.AddShipmentEvent(ctx, "nonexistent", shipment.StatusPickedUp, "")
	if err == nil {
		t.Fatal("expected error for nonexistent shipment")
	}
	if !errors.Is(err, shipment.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestGetShipmentEvents_Success(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	created, _ := svc.CreateShipment(ctx, validCreateParams())
	_, _ = svc.AddShipmentEvent(ctx, created.ID, shipment.StatusPickedUp, "Picked up")

	events, err := svc.GetShipmentEvents(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 2 {
		t.Errorf("expected 2 events, got %d", len(events))
	}
}

func TestGetShipmentEvents_NotFound(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	_, err := svc.GetShipmentEvents(ctx, "nonexistent")
	if !errors.Is(err, shipment.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestCancelShipment_Success(t *testing.T) {
	svc, _, er := newTestService()
	ctx := context.Background()

	created, _ := svc.CreateShipment(ctx, validCreateParams())
	cancelled, err := svc.CancelShipment(ctx, created.ID, "Customer requested")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cancelled.CurrentStatus != shipment.StatusCancelled {
		t.Errorf("expected cancelled, got %s", cancelled.CurrentStatus)
	}

	// Verify cancel event with reason
	events := er.events[created.ID]
	lastEvent := events[len(events)-1]
	if lastEvent.Note != "Customer requested" {
		t.Errorf("expected reason 'Customer requested', got %s", lastEvent.Note)
	}
}

func TestCancelShipment_AlreadyDelivered(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	created, _ := svc.CreateShipment(ctx, validCreateParams())
	_, _ = svc.AddShipmentEvent(ctx, created.ID, shipment.StatusPickedUp, "")
	_, _ = svc.AddShipmentEvent(ctx, created.ID, shipment.StatusInTransit, "")
	_, _ = svc.AddShipmentEvent(ctx, created.ID, shipment.StatusDelivered, "")

	_, err := svc.CancelShipment(ctx, created.ID, "Too late")
	if err == nil {
		t.Fatal("expected error cancelling delivered shipment")
	}
	if !errors.Is(err, shipment.ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestCancelShipment_NotFound(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	_, err := svc.CancelShipment(ctx, "nonexistent", "reason")
	if !errors.Is(err, shipment.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestListShipments_DefaultPageSize(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	_, _ = svc.CreateShipment(ctx, validCreateParams())

	shipments, _, err := svc.ListShipments(ctx, 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(shipments) != 1 {
		t.Errorf("expected 1 shipment, got %d", len(shipments))
	}
}
