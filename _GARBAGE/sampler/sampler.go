package sampler

import (
	"context"
	"math/rand"
//	"time"

	"github.com/sisflow/learning-module/queryengine"
)

type Sampler struct {
	engine *queryengine.PostgreSQL
}

func New(engine *queryengine.PostgreSQL) *Sampler {
	return &Sampler{
		engine: engine,
	}
}


type Request struct {
	Payload []byte

	Count int

	Exclude []int64

	Seed int64
}


type Result struct {
	Photos []queryengine.PhotoCandidate
}


func (s *Sampler) Sample(
	ctx context.Context,
	req Request,
) (*Result, error) {

	photos, err := s.engine.FindPhotosByPayload(
		ctx,
		req.Payload,
		200,
	)

	if err != nil {
		return nil, err
	}


	excluded := map[int64]bool{}

	for _, id := range req.Exclude {
		excluded[id] = true
	}


	filtered := make(
		[]queryengine.PhotoCandidate,
		0,
		len(photos),
	)


	for _, photo := range photos {

		if excluded[photo.ID] {
			continue
		}

		filtered = append(
			filtered,
			photo,
		)
	}


	r := rand.New(
		rand.NewSource(req.Seed),
	)

	r.Shuffle(
		len(filtered),
		func(i, j int) {
			filtered[i], filtered[j] =
				filtered[j], filtered[i]
		},
	)


	if req.Count < len(filtered) {
		filtered = filtered[:req.Count]
	}


	return &Result{
		Photos: filtered,
	}, nil
}