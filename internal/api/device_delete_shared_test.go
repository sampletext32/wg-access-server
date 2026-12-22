package api

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	logrustest "github.com/sirupsen/logrus/hooks/test"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/freifunkMUC/wg-access-server/internal/audit"
	"github.com/freifunkMUC/wg-access-server/internal/authnz/authsession"
	"github.com/freifunkMUC/wg-access-server/internal/storage"
	"github.com/freifunkMUC/wg-access-server/proto/proto"
)

// emailContext builds a request context for a non-admin signed in with that
// email address, as an OIDC provider reports it.
func emailContext(subject string, email string) context.Context {
	identity := &authsession.Identity{Provider: "oidc", Subject: subject, Name: subject, Email: email}
	return audit.WithRemoteAddr(authsession.SetIdentityCtx(context.Background(), &authsession.AuthSession{Identity: identity}), "198.51.100.7:51234")
}

func sharedAccountDevice() *storage.Device {
	return &storage.Device{
		Owner: "student-subject", Name: "classroom", PublicKey: "key", Address: "10.44.0.2/32", CreatedAt: time.Now(),
	}
}

// A user of the shared student account may not delete its devices themselves,
// and is told whom to ask instead of getting the device removed.
func TestSharedAccountCannotDeleteItsOwnDevice(t *testing.T) {
	hook := logrustest.NewGlobal()
	defer hook.Reset()

	service, s := deviceServiceWith(t, sharedAccountDevice())

	// the address as a provider may hand it out, in mixed case and padded
	ctx := emailContext("student-subject", " Student@ItPark32.ru ")
	_, err := service.DeleteDevice(ctx, connect.NewRequest(&proto.DeleteDeviceReq{Name: "classroom"}))
	if err == nil {
		t.Fatal("the shared account deleted its own device")
	}
	if code := connect.CodeOf(err); code != connect.CodePermissionDenied {
		t.Errorf("code = %s, want %s", code, connect.CodePermissionDenied)
	}
	if !strings.Contains(err.Error(), noSelfDeleteMessage) {
		t.Errorf("the user is not told what to do instead: %v", err)
	}
	if entries := auditEntries(hook, audit.DeviceDelete); len(entries) != 0 {
		t.Errorf("got %d audit records for a refused deletion, want none", len(entries))
	}
	if left, _ := s.List("student-subject"); len(left) != 1 {
		t.Error("the device was deleted although the request was refused")
	}
}

// An admin is the way such a device goes away: with an explicit owner the
// restriction of the owner's account does not apply.
func TestAdminDeletesSharedAccountDevice(t *testing.T) {
	service, s := deviceServiceWith(t, sharedAccountDevice())

	_, err := service.DeleteDevice(userContext("admin", true), connect.NewRequest(&proto.DeleteDeviceReq{
		Name:  "classroom",
		Owner: wrapperspb.String("student-subject"),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if left, _ := s.List("student-subject"); len(left) != 0 {
		t.Errorf("%d devices left, want none", len(left))
	}
}

// Everybody else keeps deleting their own devices as before.
func TestOtherAccountDeletesItsOwnDevice(t *testing.T) {
	service, s := deviceServiceWith(t, &storage.Device{
		Owner: "alice", Name: "laptop", PublicKey: "key", Address: "10.44.0.2/32", CreatedAt: time.Now(),
	})

	_, err := service.DeleteDevice(emailContext("alice", "alice@itpark32.ru"), connect.NewRequest(&proto.DeleteDeviceReq{Name: "laptop"}))
	if err != nil {
		t.Fatal(err)
	}
	if left, _ := s.List("alice"); len(left) != 0 {
		t.Errorf("%d devices left, want none", len(left))
	}
}

// The shared account may not reach another user's device through the owner
// field either; that stays an admin action.
func TestSharedAccountCannotDeleteForeignDevice(t *testing.T) {
	service, _ := deviceServiceWith(t, &storage.Device{
		Owner: "alice", Name: "laptop", PublicKey: "key", Address: "10.44.0.2/32", CreatedAt: time.Now(),
	})

	_, err := service.DeleteDevice(emailContext("student-subject", "student@itpark32.ru"), connect.NewRequest(&proto.DeleteDeviceReq{
		Name:  "laptop",
		Owner: wrapperspb.String("alice"),
	}))
	if err == nil || !errors.Is(err, errNotAdmin()) {
		t.Fatalf("a non-admin deleted somebody else's device: %v", err)
	}
}
