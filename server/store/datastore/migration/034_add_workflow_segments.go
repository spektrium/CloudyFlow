// Copyright 2026 Woodpecker Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package migration

import (
	"fmt"

	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
)

// Frozen copies of the segment tables. Later model fields are added by syncAll,
// not by editing this migration.
type workflowSegment034 struct {
	ID           int64    `xorm:"pk autoincr 'id'"`
	PipelineID   int64    `xorm:"UNIQUE(seg) INDEX 'pipeline_id'"`
	WorkflowID   int64    `xorm:"UNIQUE(seg) INDEX 'workflow_id'"`
	Position     int      `xorm:"UNIQUE(seg) 'position'"`
	Kind         string   `xorm:"kind"`
	State        string   `xorm:"INDEX 'state'"`
	Blocking     bool     `xorm:"blocking"`
	Optional     bool     `xorm:"optional"`
	Protected    bool     `xorm:"protected"`
	Reason       string   `xorm:"TEXT 'reason'"`
	TimeoutAt    int64    `xorm:"timeout_at"`
	StepNames    []string `xorm:"json 'step_names'"`
	DependsOn    []int    `xorm:"json 'depends_on'"`
	Attempt      int      `xorm:"attempt"`
	WorkspaceKey string   `xorm:"workspace_key"`
	Started      int64    `xorm:"started"`
	Finished     int64    `xorm:"finished"`
	Error        string   `xorm:"TEXT 'error'"`
}

func (workflowSegment034) TableName() string { return "workflow_segments" }

type segmentAttempt034 struct {
	ID              int64  `xorm:"pk autoincr 'id'"`
	SegmentID       int64  `xorm:"UNIQUE(attempt) INDEX 'segment_id'"`
	Number          int    `xorm:"UNIQUE(attempt) 'number'"`
	AgentID         int64  `xorm:"agent_id"`
	State           string `xorm:"state"`
	IdempotencyKey  string `xorm:"idempotency_key"`
	Started         int64  `xorm:"started"`
	Finished        int64  `xorm:"finished"`
	StartedCommands bool   `xorm:"started_commands"`
}

func (segmentAttempt034) TableName() string { return "segment_attempts" }

type manualDecision034 struct {
	ID          int64             `xorm:"pk autoincr 'id'"`
	SegmentID   int64             `xorm:"INDEX 'segment_id'"`
	AttemptID   int64             `xorm:"attempt_id"`
	UserID      int64             `xorm:"user_id"`
	Action      string            `xorm:"action"`
	Comment     string            `xorm:"TEXT 'comment'"`
	InputValues map[string]string `xorm:"json 'input_values'"`
	Created     int64             `xorm:"created"`
}

func (manualDecision034) TableName() string { return "manual_decisions" }

var addWorkflowSegments = xormigrate.Migration{
	ID: "add-workflow-segments",
	MigrateSession: func(sess *xorm.Session) error {
		if err := sess.Sync(new(workflowSegment034), new(segmentAttempt034), new(manualDecision034)); err != nil {
			return fmt.Errorf("sync workflow segment tables: %w", err)
		}
		return nil
	},
}
