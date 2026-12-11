package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

func setStar(current, starred bool) func(struct{}) ([]kernel.Event, error) {
	return func(struct{}) ([]kernel.Event, error) { return SetStar(dev, current, starred), nil }
}

func applyNothing(s struct{}, _ kernel.Event) struct{} { return s }

func TestStarringASpaceIsRecordedOnce(t *testing.T) {
	kerneltest.Given(t, struct{}{}, applyNothing).When(setStar(false, true)).Then(SpaceStarSet{SpaceID: dev, Starred: true})
	kerneltest.Given(t, struct{}{}, applyNothing).When(setStar(true, false)).Then(SpaceStarSet{SpaceID: dev, Starred: false})
	// Setting what is already set records nothing.
	kerneltest.Given(t, struct{}{}, applyNothing).When(setStar(true, true)).ThenNothing()
	kerneltest.Given(t, struct{}{}, applyNothing).When(setStar(false, false)).ThenNothing()
}
