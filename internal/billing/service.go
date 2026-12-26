package billing

import (
	"connectrpc.com/connect"

	"github.com/amarjeet-666/pulse/gen/pulse/billing/v1/billingv1connect"
	"github.com/amarjeet-666/pulse/internal/platform/server"
)

// Mount serves billing's whole contract on srv, behind opts.
func Mount(srv *server.Server, billing *Handler, opts connect.HandlerOption) {
	srv.Handle(billingv1connect.NewBillingServiceHandler(billing, opts))
}

// MountStaff serves the calls only Pulse's staff can make.
func MountStaff(srv *server.Server, staff *StaffHandler, opts connect.HandlerOption) {
	srv.Handle(billingv1connect.NewStaffServiceHandler(staff, opts))
}
