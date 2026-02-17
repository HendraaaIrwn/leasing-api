package application

import (
	"context"
	"testing"

	"github.com/hendra/honda-api-v1/internal/master/infrastructure/memory"
	"github.com/hendra/honda-api-v1/internal/platform/clock"
)

func newTestService() *Service {
	return NewService(memory.NewStore(), clock.SystemClock{})
}

func TestService_ListProvinces(t *testing.T) {
	svc := newTestService()
	items, err := svc.ListProvinces(context.Background())
	if err != nil {
		t.Fatalf("list provinces: %v", err)
	}
	if len(items) == 0 {
		t.Fatalf("expected seeded province")
	}
}

func TestService_CreateTemplateTask_InvalidRole(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateTemplateTask(context.Background(), CreateTemplateTaskInput{
		TetaName:   "Task Test",
		TetaRoleID: 999,
		SequenceNo: 1,
	})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestService_CreateTemplateTaskAttribute_InvalidType(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateTemplateTaskAttribute(context.Background(), CreateTemplateTaskAttributeInput{
		TaskID:        1,
		TetatName:     "Foo",
		AttributeType: "invalid",
	})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}
