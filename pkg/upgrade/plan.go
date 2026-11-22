// Package upgrade validates safe operator upgrade and rollback contracts.
package upgrade

import (
	"fmt"
	"strconv"
	"strings"
)

type Checkpoint string

const (
	CheckpointPrepared  Checkpoint = "prepared"
	CheckpointValidated Checkpoint = "validated"
	CheckpointActivated Checkpoint = "activated"
)

type Plan struct {
	FromBuild     int
	ToBuild       int
	Checkpoint    Checkpoint
	SourceRetired bool
}

func (p Plan) ValidateUpgrade() error {
	if p.FromBuild <= 0 || p.ToBuild <= 0 {
		return fmt.Errorf("build numbers must be positive")
	}
	if p.ToBuild != p.FromBuild+1 {
		return fmt.Errorf("upgrade must advance exactly one build: %d to %d", p.FromBuild, p.ToBuild)
	}
	if !validCheckpoint(p.Checkpoint) {
		return fmt.Errorf("unknown checkpoint %q", p.Checkpoint)
	}
	return nil
}

func (p Plan) ValidateRollback() error {
	if err := p.ValidateUpgrade(); err != nil {
		return err
	}
	if p.SourceRetired {
		return fmt.Errorf("rollback is blocked after source retirement")
	}
	if p.Checkpoint == CheckpointActivated {
		return fmt.Errorf("rollback requires an approved compensation plan after activation")
	}
	return nil
}

func ReleaseBuild(release string) (int, error) {
	const marker = "-build-"
	index := strings.LastIndex(release, marker)
	if index < 0 || index+len(marker) == len(release) {
		return 0, fmt.Errorf("release %q has no build marker", release)
	}
	buildText := release[index+len(marker):]
	if len(buildText) == 0 || len(buildText) > 5 {
		return 0, fmt.Errorf("release %q has invalid build", release)
	}
	for _, char := range buildText {
		if char < '0' || char > '9' {
			return 0, fmt.Errorf("release %q has invalid build", release)
		}
	}
	build, err := strconv.Atoi(buildText)
	if err != nil || build <= 0 {
		return 0, fmt.Errorf("release %q has invalid build", release)
	}
	return build, nil
}

func validCheckpoint(checkpoint Checkpoint) bool {
	return checkpoint == CheckpointPrepared || checkpoint == CheckpointValidated || checkpoint == CheckpointActivated
}
