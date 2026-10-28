package app

import (
	"autogov1/v2/adapters/eventstream"
	"autogov1/v2/core/events"
	"context"
	"encoding/json"
	"net/http"
)

func handleRunStream(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	stream := eventstream.Stream{
		Authorize: func(ctx context.Context, tenant, id string) bool {
			current, err := currentPrincipal(ctx, actor.OperationPrincipal())
			if err != nil {
				return false
			}
			run, err := db.GetRun(ctx, tenant, id)
			return err == nil && visibleRun(current, run)
		},
		Read: func(ctx context.Context, tenant, id string, after int64) ([]events.Event, error) {
			page, err := db.RunEventsPage(ctx, tenant, id, after, 0, 100)
			if err != nil {
				return nil, err
			}
			items := make([]events.Event, 0, len(page.Items))
			for _, item := range page.Items {
				body, err := json.Marshal(item)
				if err != nil {
					return nil, err
				}
				items = append(items, events.Event{Sequence: item.Sequence, Kind: "run", Data: body})
			}
			return items, nil
		},
	}
	stream.Serve(w, r, actor.TenantID, r.URL.Query().Get("runId"))
}
