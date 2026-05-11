package model

import (
	"github.com/example/distbench/shared/model"
	"time"
)

// Use shared model types for consistency across services
type (
	Submission       = model.Submission
	SubmissionStatus = model.SubmissionStatus
	ProtocolType     = model.ProtocolType
	TestRun          = model.TestRun
)

// Status constants
const (
	StatusUploaded  = model.StatusUploaded
	StatusBuilding  = model.StatusBuilding
	StatusBuilt     = model.StatusBuilt
	StatusDeployed  = model.StatusDeployed
	StatusTesting   = model.StatusTesting
	StatusFailed    = model.StatusFailed
	StatusCompleted = model.StatusCompleted
)

// Protocol constants
const (
	ProtocolREST      = model.ProtocolREST
	ProtocolWebSocket = model.ProtocolWebSocket
	ProtocolFIX       = model.ProtocolFIX
)

// SubmissionRequest represents the upload request payload
type SubmissionRequest struct {
	TeamName    string `json:"team_name" form:"team_name"`
	TeamMembers []string `json:"team_members" form:"team_members"`
	Name        string `json:"name" form:"name"`
	Description string `json:"description" form:"description"`
	Language    string `json:"language" form:"language"` // cpp, rust, go, python
	Protocol    string `json:"protocol" form:"protocol"` // rest, websocket, fix
	Endpoint    string `json:"endpoint" form:"endpoint"` // target port/path
	Image       string `json:"image" form:"image"`       // pre-built image (optional)
	CPU         string `json:"cpu" form:"cpu"`
	Memory      string `json:"memory" form:"memory"`
}
