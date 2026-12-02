// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package types

import (
	"time"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

type (
	RiskChangeEvent struct {
		ID         gid.GID                 `json:"id"`
		ObservedAt time.Time               `json:"observedAt"`
		Actor      *Profile                `json:"actor,omitempty"`
		ChangeType coredata.RiskChangeType `json:"changeType"`
		Before     *string                 `json:"before,omitempty"`
		After      *string                 `json:"after,omitempty"`
	}

	RiskChangeEventOrderBy OrderBy[coredata.RiskChangeEventOrderField]

	RiskChangeEventConnection struct {
		TotalCount int
		Edges      []*RiskChangeEventEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
	}

	RiskChangeEventEdge struct {
		Cursor page.CursorKey   `json:"cursor"`
		Node   *RiskChangeEvent `json:"node"`
	}
)

func (RiskChangeEvent) IsNode()          {}
func (e RiskChangeEvent) GetID() gid.GID { return e.ID }

func NewRiskChangeEventConnection(
	p *page.Page[*coredata.RiskChangeEvent, coredata.RiskChangeEventOrderField],
	parentType any,
	parentID gid.GID,
) *RiskChangeEventConnection {
	edges := make([]*RiskChangeEventEdge, len(p.Data))

	for i := range edges {
		edges[i] = NewRiskChangeEventEdge(p.Data[i], p.Cursor.OrderBy.Field)
	}

	return &RiskChangeEventConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		Resolver: parentType,
		ParentID: parentID,
	}
}

func NewRiskChangeEventEdge(
	event *coredata.RiskChangeEvent,
	orderBy coredata.RiskChangeEventOrderField,
) *RiskChangeEventEdge {
	return &RiskChangeEventEdge{
		Cursor: event.CursorKey(orderBy),
		Node:   NewRiskChangeEvent(event),
	}
}

func NewRiskChangeEvent(event *coredata.RiskChangeEvent) *RiskChangeEvent {
	node := &RiskChangeEvent{
		ID:         event.ID,
		ObservedAt: event.ObservedAt,
		ChangeType: event.ChangeType,
		Before:     rawJSONText(event.Before),
		After:      rawJSONText(event.After),
	}

	if event.ActorID != nil {
		node.Actor = &Profile{ID: *event.ActorID}
	}

	return node
}
