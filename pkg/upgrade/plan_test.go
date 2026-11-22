package upgrade

import "testing"

func TestValidSequentialUpgrade(t *testing.T) {
	plan := Plan{FromBuild: 63, ToBuild: 64, Checkpoint: CheckpointValidated}
	if err := plan.ValidateUpgrade(); err != nil {
		t.Fatal(err)
	}
	if err := plan.ValidateRollback(); err != nil {
		t.Fatal(err)
	}
}

func TestRollbackSafetyBoundaries(t *testing.T) {
	for _, plan := range []Plan{
		{FromBuild: 63, ToBuild: 64, Checkpoint: CheckpointActivated},
		{FromBuild: 63, ToBuild: 64, Checkpoint: CheckpointValidated, SourceRetired: true},
	} {
		if err := plan.ValidateRollback(); err == nil {
			t.Fatalf("expected rollback rejection for %#v", plan)
		}
	}
}

func TestReleaseBuild(t *testing.T) {
	build, err := ReleaseBuild("v1.0.0-build-0064")
	if err != nil || build != 64 {
		t.Fatalf("build=%d err=%v", build, err)
	}
}

func TestReleaseBuildRejectsMalformedSuffix(t *testing.T) {
	for _, release := range []string{
		"v1.0.0-build-0064-suffix",
		"v1.0.0-build-0064x",
		"v1.0.0-build-",
	} {
		if _, err := ReleaseBuild(release); err == nil {
			t.Fatalf("expected malformed release rejection for %q", release)
		}
	}
}
