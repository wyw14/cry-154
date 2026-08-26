package api

import (
	"context"
	"time"

	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/quality"
	"github.com/wyw14/cry-154/internal/stenter"
	"github.com/wyw14/cry-154/internal/utility"
)

type Integration struct {
	quality        *quality.Coordinator
	stenter        *stenter.Coordinator
	utility        *utility.Integration
	tensionUpdates func() (<-chan model.TensionSample, func())
	qualityUpdates func() (<-chan model.QualitySegment, func())
}

func NewIntegration(qualityCoordinator *quality.Coordinator, stenterCoordinator *stenter.Coordinator, utilityIntegration *utility.Integration, tensionUpdates func() (<-chan model.TensionSample, func()), qualityUpdates func() (<-chan model.QualitySegment, func())) *Integration {
	return &Integration{quality: qualityCoordinator, stenter: stenterCoordinator, utility: utilityIntegration, tensionUpdates: tensionUpdates, qualityUpdates: qualityUpdates}
}

func (integration *Integration) QueryQuality(ctx context.Context, runID model.ID, delay time.Duration) ([]model.QualitySegment, error) {
	return integration.quality.Query(ctx, runID, delay)
}

func (integration *Integration) PreviewStenter(disabled int) (model.Recipe, error) {
	return integration.stenter.Preview(disabled)
}

func (integration *Integration) ApprovedStenter() model.Recipe {
	return integration.stenter.Approved()
}

func (integration *Integration) Interlocks(ctx context.Context, runID model.ID) (utility.Snapshot, []string, error) {
	err := integration.utility.Guard(ctx, runID)
	wrapped := WrapUtilityFailure("utility interlock", err)
	return integration.utility.Snapshot(), integration.utility.ActionsFor(wrapped), wrapped
}

func (integration *Integration) VisionStatus() (bool, uint64, time.Time) {
	return integration.quality.VisionStatus()
}

func (integration *Integration) Updates(ctx context.Context) (<-chan model.StatusUpdate, <-chan model.StatusUpdate, func()) {
	tensionSource, cancelTension := integration.tensionUpdates()
	qualitySource, cancelQuality := integration.qualityUpdates()
	tensionOutput := make(chan model.StatusUpdate, 16)
	qualityOutput := make(chan model.StatusUpdate, 16)
	go mapUpdates(ctx, "tension", tensionSource, tensionOutput)
	go mapUpdates(ctx, "quality", qualitySource, qualityOutput)
	return tensionOutput, qualityOutput, func() {
		cancelTension()
		cancelQuality()
	}
}

func mapUpdates[T any](ctx context.Context, kind string, source <-chan T, output chan<- model.StatusUpdate) {
	defer close(output)
	for {
		select {
		case <-ctx.Done():
			return
		case value, ok := <-source:
			if !ok {
				return
			}
			output <- model.StatusUpdate{Kind: kind, Payload: value, CreatedAt: time.Now().UTC()}
		}
	}
}
