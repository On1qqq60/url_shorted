package status

import (
	"context"
	"time"
	"url/URL/internal/models"
	"url/URL/internal/service"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type bucketKey struct {
	url  primitive.ObjectID
	hour int64
}

func Run(ctx context.Context, clicks <-chan models.ClickStat, srv service.URLService) {
	pending := make(map[bucketKey]int)
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()

	flush := func() {
		if len(pending) == 0 {
			return
		}
		batch := pending
		pending = make(map[bucketKey]int)
		writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		for key, count := range batch {
			_ = srv.IncSrv(writeCtx, key.url, time.Unix(key.hour, 0).UTC(), count)
		}
	}

	for {
		select {
		case <-ctx.Done():
			for event := range clicks {
				key := bucketKey{url: event.URLID, hour: event.Hour.Unix()}
				pending[key] += 1
			}
			flush()
			return
		case <-tick.C:
			flush()

		case event, ok := <-clicks:
			if !ok {
				flush()
				return
			}
			key := bucketKey{url: event.URLID, hour: event.Hour.Unix()}
			pending[key] += 1
			if pending[key] >= 1000 {
				flush()
			}
		}
	}
}
