package facade4rosyc

import (
	"context"
	"strings"
	"testing"
)

func TestServiceRequiresCompositionProvider(t *testing.T) {
	service := NewService(nil)
	_, err := service.GetUser(context.Background(), "user-1")
	if err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("GetUser() error = %v, want an unconfigured-provider error", err)
	}
}
