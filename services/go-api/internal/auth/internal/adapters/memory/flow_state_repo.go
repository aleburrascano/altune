package memory

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"
)

type flowRepo struct{ d *data }

func (r flowRepo) Create(_ context.Context, flow domain.FlowState) error {
	r.d.flows[flow.ID] = flow
	r.d.flowOrder = append(r.d.flowOrder, flow.ID)
	return nil
}

func (r flowRepo) ByID(_ context.Context, id domain.FlowID) (domain.FlowState, error) {
	if f, ok := r.d.flows[id]; ok {
		return f, nil
	}
	return domain.FlowState{}, domain.ErrNotFound
}

func (r flowRepo) ByAuthCode(_ context.Context, code domain.AuthCode) (domain.FlowState, error) {
	for _, f := range r.d.flows {
		if f.AuthCode == code {
			return f, nil
		}
	}
	return domain.FlowState{}, domain.ErrNotFound
}

func (r flowRepo) LatestForUser(_ context.Context, user domain.UserID, kind domain.FlowKind) (domain.FlowState, error) {
	for i := len(r.d.flowOrder) - 1; i >= 0; i-- {
		f, ok := r.d.flows[r.d.flowOrder[i]]
		if ok && f.UserID == user && f.Kind == kind {
			return f, nil
		}
	}
	return domain.FlowState{}, domain.ErrNotFound
}

func (r flowRepo) Save(_ context.Context, flow domain.FlowState) error {
	if _, ok := r.d.flows[flow.ID]; !ok {
		return domain.ErrNotFound
	}
	r.d.flows[flow.ID] = flow
	return nil
}

func (r flowRepo) Delete(_ context.Context, id domain.FlowID) error {
	delete(r.d.flows, id)
	return nil
}
