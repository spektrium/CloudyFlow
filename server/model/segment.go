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

package model

// SegmentState is stored on a workflow segment. It is not a pipeline status:
// step and pipeline rows keep the existing status set.
type SegmentState string

const (
	SegmentStatePending  SegmentState = "pending"
	SegmentStateWaiting  SegmentState = "waiting"
	SegmentStateQueued   SegmentState = "queued"
	SegmentStateRunning  SegmentState = "running"
	SegmentStateSuccess  SegmentState = "success"
	SegmentStateFailure  SegmentState = "failure"
	SegmentStateError    SegmentState = "error"
	SegmentStateSkipped  SegmentState = "skipped"
	SegmentStateCanceled SegmentState = "canceled"
)

// SegmentKind says how the segment starts.
type SegmentKind string

const (
	SegmentKindAuto     SegmentKind = "auto"
	SegmentKindManual   SegmentKind = "manual"
	SegmentKindApproval SegmentKind = "approval"
)

// WorkflowSegment is one queue item, or one manual gate, inside a workflow file.
type WorkflowSegment struct {
	ID           int64          `xorm:"pk autoincr 'id'"                          json:"id"`
	PipelineID   int64          `xorm:"UNIQUE(seg) INDEX 'pipeline_id'"           json:"pipeline_id"`
	WorkflowID   int64          `xorm:"UNIQUE(seg) INDEX 'workflow_id'"           json:"workflow_id"`
	Position     int            `xorm:"UNIQUE(seg) 'position'"                    json:"position"`
	Kind         SegmentKind    `xorm:"kind"                                      json:"kind"`
	State        SegmentState   `xorm:"INDEX 'state'"                             json:"state"`
	Blocking     bool           `xorm:"blocking"                                  json:"blocking"`
	Optional     bool           `xorm:"optional"                                  json:"optional"`
	Protected    bool           `xorm:"protected"                                 json:"protected"`
	Reason       string         `xorm:"TEXT 'reason'"                             json:"reason,omitempty"`
	TimeoutAt    int64          `xorm:"timeout_at"                                json:"timeout_at,omitempty"`
	Timeout      string         `xorm:"'wait_timeout'"                            json:"-"`
	Message      string         `xorm:"TEXT 'message'"                            json:"message,omitempty"`
	Inputs       []SegmentInput `xorm:"json 'inputs'"                             json:"inputs,omitempty"`
	StepNames    []string       `xorm:"json 'step_names'"                         json:"step_names,omitempty"`
	DependsOn    []int          `xorm:"json 'depends_on'"                         json:"depends_on,omitempty"`
	Attempt      int            `xorm:"attempt"                                   json:"attempt"`
	WorkspaceKey string         `xorm:"workspace_key"                             json:"workspace_key,omitempty"`
	Started      int64          `xorm:"started"                                   json:"started,omitempty"`
	Finished     int64          `xorm:"finished"                                  json:"finished,omitempty"`
	Error        string         `xorm:"TEXT 'error'"                              json:"error,omitempty"`
}

// TableName returns the segment table.
func (WorkflowSegment) TableName() string {
	return "workflow_segments"
}

// SegmentAttempt is one execution of a segment. A repeated play uses a new number.
type SegmentAttempt struct {
	ID              int64        `xorm:"pk autoincr 'id'"                json:"id"`
	SegmentID       int64        `xorm:"UNIQUE(attempt) INDEX 'segment_id'" json:"segment_id"`
	Number          int          `xorm:"UNIQUE(attempt) 'number'"        json:"number"`
	AgentID         int64        `xorm:"agent_id"                        json:"agent_id,omitempty"`
	State           SegmentState `xorm:"state"                           json:"state"`
	IdempotencyKey  string       `xorm:"idempotency_key"                 json:"-"`
	RequestHash     string       `xorm:"request_hash"                    json:"-"`
	Started         int64        `xorm:"started"                         json:"started,omitempty"`
	Finished        int64        `xorm:"finished"                        json:"finished,omitempty"`
	StartedCommands bool         `xorm:"started_commands"                json:"started_commands"`
}

// TableName returns the attempt table.
func (SegmentAttempt) TableName() string {
	return "segment_attempts"
}

// SegmentInput is the play schema stored with the segment. It describes a
// value. A secret value is never written here or returned by the API.
type SegmentInput struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Required bool     `json:"required,omitempty"`
	Options  []string `json:"options,omitempty"`
	Default  string   `json:"default,omitempty"`
}

// ManualDecision records who played, skipped or canceled a waiting segment.
// InputValues must not contain secret input values.
type ManualDecision struct {
	ID          int64             `xorm:"pk autoincr 'id'"   json:"id"`
	SegmentID   int64             `xorm:"INDEX 'segment_id'" json:"segment_id"`
	AttemptID   int64             `xorm:"attempt_id"         json:"attempt_id,omitempty"`
	UserID      int64             `xorm:"user_id"            json:"user_id"`
	Action      string            `xorm:"action"             json:"action"`
	Comment     string            `xorm:"TEXT 'comment'"     json:"comment,omitempty"`
	InputValues map[string]string `xorm:"json 'input_values'" json:"input_values,omitempty"`
	Created     int64             `xorm:"created"            json:"created"`
}

// TableName returns the decision table.
func (ManualDecision) TableName() string {
	return "manual_decisions"
}

// WaitingSegments returns the segments a restart must leave untouched.
// Calling it does not create a queue task.
func WaitingSegments(segments []*WorkflowSegment) []*WorkflowSegment {
	kept := make([]*WorkflowSegment, 0)
	for _, segment := range segments {
		if segment != nil && segment.State == SegmentStateWaiting {
			kept = append(kept, segment)
		}
	}
	return kept
}
